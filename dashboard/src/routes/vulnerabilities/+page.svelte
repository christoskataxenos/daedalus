<script lang="ts">
	import { onMount } from 'svelte';
	import { formatDateTime } from '$lib';

	interface Finding {
		id: number;
		scan_id: number;
		rule_id: string;
		severity: string;
		file_path: string;
		line_start: number;
		line_end: number;
		message: string;
		created_at: string;
	}

	interface Scan {
		id: number;
		scan_type: string;
		tool_name: string;
		project_path: string;
		started_at: string;
		findings_count: number;
		critical_count: number;
		high_count: number;
		medium_count: number;
		low_count: number;
	}

	let findings = $state<Finding[]>([]);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let filterSeverity = $state('all');
	let searchQuery = $state('');
	let selectedRepo = $state<string>('all');
	let scans = $state<Scan[]>([]);

	// Tree Expanded State
	let expandedScans = $state<Record<number, boolean>>({});
	let expandedSeverities = $state<Record<string, boolean>>({}); // key: `${scanId}__${severity}`

	// AI Remediation Drawer / Modal State
	let activeFinding = $state<Finding | null>(null);
	let activeAuditReport = $state<{ title: string; content: string; testNode?: TestNode } | null>(null);
	let aiLoading = $state(false);
	let aiReportLoadingId = $state<number | null>(null);
	let aiExplanation = $state<string | null>(null);
	let aiError = $state<string | null>(null);

	async function fetchData() {
		try {
			loading = true;
			const scansRes = await fetch('/api/v1/scans');
			if (!scansRes.ok) throw new Error('Failed to fetch scans');
			const loadedScans = await scansRes.json();
			scans = loadedScans;

			// Fetch findings across all scans with findings
			const scanWithFindings = (loadedScans || []).filter((s: Scan) => s.findings_count > 0);
			const detailPromises = scanWithFindings.map((s: Scan) => 
				fetch(`/api/v1/scans/details?id=${s.id}`)
					.then(r => r.ok ? r.json() : { findings: [] })
					.then(d => (d.findings || []).map((f: any) => ({
						id: f.id || Math.random(),
						scan_id: s.id,
						rule_id: f.rule_id || 'Unknown',
						severity: (f.severity || 'medium').toLowerCase(),
						file_path: f.file_path || '',
						line_start: f.line_start || 1,
						line_end: f.line_end || 1,
						message: f.message || '',
						created_at: f.created_at || s.started_at || new Date().toISOString()
					})))
			);
			const nested = await Promise.all(detailPromises);
			findings = nested.flat();
		} catch (err) {
			error = err instanceof Error ? err.message : 'Unknown error';
		} finally {
			loading = false;
		}
	}

	function getRepoName(scan: Scan): string {
		const clean = scan.project_path.replace('https://github.com/', '').replace('git@github.com:', '');
		return clean.replace(/\.git$/, '') || scan.project_path;
	}

	// Structured Tree Model:
	// Audit Run / Test ➔ Alert Levels (CRITICAL, HIGH, MEDIUM, LOW) ➔ Findings
	interface SeverityGroup {
		severity: 'critical' | 'high' | 'medium' | 'low';
		icon: string;
		label: string;
		findings: Finding[];
	}

	interface TestNode {
		scan: Scan;
		repoName: string;
		totalFindings: number;
		criticalCount: number;
		highCount: number;
		mediumCount: number;
		lowCount: number;
		severityGroups: SeverityGroup[];
		allFindings: Finding[];
	}

	let testTree = $derived.by(() => {
		const filtered = findings.filter(f => {
			if (filterSeverity !== 'all' && f.severity !== filterSeverity) return false;
			if (searchQuery) {
				const q = searchQuery.toLowerCase();
				return f.rule_id.toLowerCase().includes(q) ||
					f.message.toLowerCase().includes(q) ||
					f.file_path.toLowerCase().includes(q);
			}
			return true;
		});

		const validScans = scans.filter(s => s.findings_count > 0);
		const nodes: TestNode[] = [];

		for (const s of validScans) {
			const repoName = getRepoName(s);
			if (selectedRepo !== 'all' && repoName !== selectedRepo) continue;

			const scanFindings = filtered.filter(f => f.scan_id === s.id);
			if (scanFindings.length === 0) continue;

			const crit = scanFindings.filter(f => f.severity === 'critical');
			const high = scanFindings.filter(f => f.severity === 'high');
			const med = scanFindings.filter(f => f.severity === 'medium');
			const low = scanFindings.filter(f => f.severity === 'low');

			const severityGroups: SeverityGroup[] = [];
			if (crit.length > 0) severityGroups.push({ severity: 'critical', icon: '🚨', label: 'CRITICAL SEVERITY', findings: crit });
			if (high.length > 0) severityGroups.push({ severity: 'high', icon: '⚠️', label: 'HIGH SEVERITY', findings: high });
			if (med.length > 0) severityGroups.push({ severity: 'medium', icon: '⚡', label: 'MEDIUM SEVERITY', findings: med });
			if (low.length > 0) severityGroups.push({ severity: 'low', icon: 'ℹ️', label: 'LOW / INFO', findings: low });

			nodes.push({
				scan: s,
				repoName,
				totalFindings: scanFindings.length,
				criticalCount: crit.length,
				highCount: high.length,
				mediumCount: med.length,
				lowCount: low.length,
				severityGroups,
				allFindings: scanFindings
			});
		}

		return nodes;
	});

	let stats = $derived({
		total: findings.length,
		critical: findings.filter(f => f.severity === 'critical').length,
		high: findings.filter(f => f.severity === 'high').length,
		medium: findings.filter(f => f.severity === 'medium').length,
		low: findings.filter(f => f.severity === 'low').length,
		repos: Array.from(new Set(scans.map(s => getRepoName(s))))
	});

	function toggleScan(scanId: number) {
		expandedScans[scanId] = expandedScans[scanId] === undefined ? false : !expandedScans[scanId];
	}

	function toggleSeverity(key: string) {
		expandedSeverities[key] = expandedSeverities[key] === undefined ? true : !expandedSeverities[key];
	}

	function isScanOpen(scanId: number) {
		return expandedScans[scanId] !== false; // default open
	}

	function isSeverityOpen(key: string) {
		return expandedSeverities[key] !== false; // default open
	}

	function expandAll() {
		for (const node of testTree) {
			expandedScans[node.scan.id] = true;
			for (const sg of node.severityGroups) {
				expandedSeverities[`${node.scan.id}__${sg.severity}`] = true;
			}
		}
	}

	function collapseAll() {
		for (const node of testTree) {
			expandedScans[node.scan.id] = false;
			for (const sg of node.severityGroups) {
				expandedSeverities[`${node.scan.id}__${sg.severity}`] = false;
			}
		}
	}

	// 1-Click AI Single Finding Analysis
	async function analyzeWithAI(finding: Finding) {
		activeFinding = finding;
		activeAuditReport = null;
		aiLoading = true;
		aiExplanation = null;
		aiError = null;

		const apiKey = localStorage.getItem('dikastis_nvidia_key') || '';
		let model = localStorage.getItem('dikastis_model') || 'meta/llama-3.3-70b-instruct';
		if (model === 'nvidia/llama-3.1-nemotron-70b-instruct') {
			model = 'meta/llama-3.3-70b-instruct';
		}

		if (!apiKey) {
			aiLoading = false;
			aiError = 'NVIDIA API key missing. Please configure your key in Settings to get 1-Click AI explanations.';
			return;
		}

		try {
			const res = await fetch('/api/v1/ai/analyze', {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json',
					'Authorization': apiKey
				},
				body: JSON.stringify({
					model: model,
					rule_id: finding.rule_id,
					severity: finding.severity,
					file_path: finding.file_path,
					line_start: finding.line_start,
					message: finding.message,
					code_snippet: finding.message
				})
			});

			if (!res.ok) {
				const errData = await res.text();
				throw new Error(errData || 'AI analysis request failed');
			}

			const data = await res.json();
			if (data.choices && data.choices[0] && data.choices[0].message) {
				aiExplanation = data.choices[0].message.content;
			} else {
				aiExplanation = 'AI generated response was empty.';
			}
		} catch (err) {
			aiError = err instanceof Error ? err.message : 'Failed to query NVIDIA AI';
		} finally {
			aiLoading = false;
		}
	}

	// 1-Click Comprehensive AI Test Audit Report Generator & Exporter
	async function generateAITestReport(node: TestNode) {
		activeFinding = null;
		aiReportLoadingId = node.scan.id;
		aiError = null;

		const apiKey = localStorage.getItem('dikastis_nvidia_key') || '';
		let model = localStorage.getItem('dikastis_model') || 'meta/llama-3.3-70b-instruct';
		if (model === 'nvidia/llama-3.1-nemotron-70b-instruct') {
			model = 'meta/llama-3.3-70b-instruct';
		}

		if (!apiKey) {
			aiReportLoadingId = null;
			alert('Please configure your NVIDIA API key in Settings first to generate AI Audit Reports.');
			return;
		}

		// Prepare summary of top findings for LLM prompt
		const sampleFindings = node.allFindings.slice(0, 15).map(f => `- [${f.severity.toUpperCase()}] ${f.rule_id} at ${f.file_path}: ${f.message}`).join('\n');

		const prompt = `YOU ARE: "Dikastis" (Supreme Cyber Security Judge & DevOps Architect).
MISSION: Generate an authoritative, comprehensive Security Audit & Actionable Remediation Plan for Test #${node.scan.id} (${node.scan.tool_name.toUpperCase()}).

TARGET: ${node.repoName}
SCAN TYPE: ${node.scan.scan_type.toUpperCase()}
TOTAL FINDINGS: ${node.totalFindings} (Critical: ${node.criticalCount}, High: ${node.highCount}, Medium: ${node.mediumCount}, Low: ${node.lowCount})

KEY DISCOVERED FINDINGS:
${sampleFindings}

REQUIRED OUTPUT FORMAT (Markdown in Greek / English):
# ⚖️ DIKASTIS AI EXECUTIVE AUDIT REPORT: ${node.repoName}
## 1. 🛡️ Executive Threat Assessment
(High-level summary of the overall security posture, risk level, and potential business/operational impact)

## 2. 🚨 Critical Vulnerability Breakdown & Attack Vectors
(Explain why these specific CVEs/bugs are dangerous and how an attacker could exploit them)

## 3. 🛠️ Step-by-Step Remediation Action Plan (Prioritized)
- **Immediate Action 1:** Exact CLI command or code change (e.g. \`npm update next@16.2.11\`, \`npm install DOMPurify\`)
- **Immediate Action 2:** Action details and configuration fixes
- **Immediate Action 3:** CI/CD & Pipeline hardening steps

## 4. 📝 Certified Final Verdict & Sign-Off
(Final judicial ruling: GUILTY / REQUIRES IMMEDIATE PATCHING with production readiness grade)`;

		try {
			const res = await fetch('/api/v1/ai/analyze', {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json',
					'Authorization': apiKey
				},
				body: JSON.stringify({
					model: model,
					rule_id: `AUDIT-REPORT-TEST-#${node.scan.id}`,
					severity: node.criticalCount > 0 ? 'CRITICAL' : 'HIGH',
					file_path: node.repoName,
					line_start: 1,
					message: prompt,
					code_snippet: sampleFindings
				})
			});

			if (!res.ok) {
				const errData = await res.text();
				throw new Error(errData || 'Failed to generate AI Audit Report');
			}

			const data = await res.json();
			const reportContent = data.choices?.[0]?.message?.content || 'Empty report generated.';
			activeAuditReport = {
				title: `AI Audit Report: Test #${node.scan.id} (${node.scan.tool_name.toUpperCase()})`,
				content: reportContent,
				testNode: node
			};
		} catch (err) {
			alert(err instanceof Error ? err.message : 'Error generating AI report');
		} finally {
			aiReportLoadingId = null;
		}
	}

	function downloadActiveAIReport() {
		if (!activeAuditReport) return;
		const blob = new Blob([activeAuditReport.content], { type: 'text/markdown' });
		const url = URL.createObjectURL(blob);
		const a = document.createElement('a');
		a.href = url;
		a.download = `dikastis-ai-audit-report-test-${activeAuditReport.testNode?.scan.id || 'export'}.md`;
		a.click();
		URL.revokeObjectURL(url);
	}

	// 1-Click Individual Test JSON Exporter
	function exportTestJSON(tn: TestNode) {
		const exportData = {
			scan_metadata: tn.scan,
			target_repository: tn.repoName,
			total_findings: tn.totalFindings,
			severity_breakdown: {
				critical: tn.criticalCount,
				high: tn.highCount,
				medium: tn.mediumCount,
				low: tn.lowCount
			},
			findings: tn.allFindings
		};
		const blob = new Blob([JSON.stringify(exportData, null, 2)], { type: 'application/json' });
		const url = URL.createObjectURL(blob);
		const a = document.createElement('a');
		a.href = url;
		a.download = `dikastis-test-${tn.scan.id}-${tn.scan.tool_name.toLowerCase()}.json`;
		a.click();
		URL.revokeObjectURL(url);
	}

	// 1-Click Delete Test & Findings
	async function deleteTest(scanId: number) {
		if (!confirm(`Are you sure you want to delete Test #${scanId} and remove all its findings?`)) return;
		try {
			const res = await fetch(`/api/v1/scans?id=${scanId}`, { method: 'DELETE' });
			if (!res.ok) throw new Error('Failed to delete test');
			fetchData();
		} catch (err) {
			alert(err instanceof Error ? err.message : 'Error deleting test');
		}
	}

	// 1-Click Clear All Tests & Findings
	async function clearAllTests() {
		if (!confirm('⚠️ WARNING: Are you sure you want to PURGE ALL test runs and clear all vulnerability findings?')) return;
		try {
			const res = await fetch('/api/v1/scans?id=all', { method: 'DELETE' });
			if (!res.ok) throw new Error('Failed to purge test vault');
			fetchData();
		} catch (err) {
			alert(err instanceof Error ? err.message : 'Error clearing tests');
		}
	}

	onMount(() => {
		fetchData();
	});
</script>

<div class="vuln-radar-page">
	<div class="page-header">
		<div>
			<h1>🚨 Tactical Vulnerability Radar</h1>
			<p class="subtitle">Structured Tree View: <b>Audit Run / Test ➔ Alert Severity Level ➔ Findings, AI Reports & JSON Exports</b></p>
		</div>
		<div class="header-actions">
			<button class="btn btn-danger" onclick={clearAllTests} title="Purge all audit runs and clear all findings">
				🗑️ Purge All Tests
			</button>
			<button class="btn btn-secondary" onclick={expandAll}>➕ Expand All</button>
			<button class="btn btn-secondary" onclick={collapseAll}>➖ Collapse All</button>
			<button class="btn btn-primary" onclick={fetchData}>⚡ Refresh</button>
		</div>
	</div>

	<!-- Severity Telemetry Cards Row -->
	<div class="stats-row">
		<div class="stat-card" onclick={() => filterSeverity = 'all'} class:active={filterSeverity === 'all'}>
			<span class="stat-label">TOTAL FINDINGS</span>
			<span class="stat-val">{stats.total}</span>
		</div>
		<div class="stat-card crit" onclick={() => filterSeverity = 'critical'} class:active={filterSeverity === 'critical'}>
			<span class="stat-label">CRITICAL</span>
			<span class="stat-val">{stats.critical}</span>
		</div>
		<div class="stat-card high" onclick={() => filterSeverity = 'high'} class:active={filterSeverity === 'high'}>
			<span class="stat-label">HIGH</span>
			<span class="stat-val">{stats.high}</span>
		</div>
		<div class="stat-card med" onclick={() => filterSeverity = 'medium'} class:active={filterSeverity === 'medium'}>
			<span class="stat-label">MEDIUM</span>
			<span class="stat-val">{stats.medium}</span>
		</div>
		<div class="stat-card low" onclick={() => filterSeverity = 'low'} class:active={filterSeverity === 'low'}>
			<span class="stat-label">LOW / INFO</span>
			<span class="stat-val">{stats.low}</span>
		</div>
	</div>

	<!-- Filter Controls Bar -->
	<div class="filter-toolbar">
		<div class="search-box">
			<span class="search-icon">🔍</span>
			<input type="text" bind:value={searchQuery} placeholder="Filter CVEs, rules, files, packages (e.g. nanoid, nextjs, XSS, CVE-2026)..." />
		</div>

		<div class="filter-selects">
			<select bind:value={selectedRepo}>
				<option value="all">All Targets ({stats.repos.length})</option>
				{#each stats.repos as r}
					<option value={r}>📁 {r}</option>
				{/each}
			</select>

			<select bind:value={filterSeverity}>
				<option value="all">All Alert Levels</option>
				<option value="critical">🚨 Critical Only</option>
				<option value="high">⚠️ High Only</option>
				<option value="medium">⚡ Medium Only</option>
				<option value="low">ℹ️ Low Only</option>
			</select>
		</div>
	</div>

	{#if loading}
		<div class="loading-state">
			<div class="spinner"></div>
			<p>Organizing vulnerability treeview across all audit runs...</p>
		</div>
	{:else if error}
		<div class="error-state">
			<p>{error}</p>
			<button class="btn btn-sm" onclick={fetchData}>Retry</button>
		</div>
	{:else if testTree.length === 0}
		<div class="empty-state">
			<div class="empty-icon">🛡️</div>
			<h3>No Security Findings Matching Filter</h3>
			<p>Run a security scan from the Overview page or CLI to populate results.</p>
		</div>
	{:else}
		<!-- HIERARCHICAL TREE VIEW: TEST ➔ SEVERITY LEVEL ➔ FINDINGS -->
		<div class="treeview-container">
			{#each testTree as node}
				<div class="test-tree-card">
					<!-- LEVEL 1: TEST / AUDIT RUN HEADER -->
					<div class="test-header" onclick={() => toggleScan(node.scan.id)}>
						<div class="test-header-left">
							<span class="tree-toggle">{isScanOpen(node.scan.id) ? '▼' : '▶'}</span>
							<span class="tool-badge">{node.scan.tool_name.toUpperCase()}</span>
							<span class="test-type-tag">{node.scan.scan_type.toUpperCase()}</span>
							<span class="test-target">🎯 <code>{node.repoName}</code></span>
							<span class="test-date">🗓️ {formatDateTime(node.scan.started_at)}</span>
						</div>

						<div class="test-header-right" onclick={(e) => e.stopPropagation()}>
							<div class="sev-summary-cluster">
								{#if node.criticalCount > 0}
									<span class="pill-crit">{node.criticalCount} Critical</span>
								{/if}
								{#if node.highCount > 0}
									<span class="pill-high">{node.highCount} High</span>
								{/if}
								{#if node.mediumCount > 0}
									<span class="pill-med">{node.mediumCount} Med</span>
								{/if}
								{#if node.lowCount > 0}
									<span class="pill-low">{node.lowCount} Low</span>
								{/if}
								<span class="pill-total">{node.totalFindings} Total</span>
							</div>

							<!-- 1-CLICK AI AUDIT REPORT EXPORTER BUTTON -->
							<button class="btn-xs btn-ai-report" onclick={() => generateAITestReport(node)} disabled={aiReportLoadingId === node.scan.id}>
								{aiReportLoadingId === node.scan.id ? '⏳ AI Generating...' : '🤖 AI Audit Report'}
							</button>

							<!-- 1-CLICK INDIVIDUAL TEST JSON EXPORTER BUTTON -->
							<button class="btn-xs btn-export-test" onclick={() => exportTestJSON(node)} title="Download isolated JSON for this test">
								💾 Export JSON
							</button>

							<!-- 1-CLICK DELETE INDIVIDUAL TEST BUTTON -->
							<button class="btn-xs btn-delete-test" onclick={() => deleteTest(node.scan.id)} title="Delete this test run and remove its findings">
								🗑️ Delete
							</button>
						</div>
					</div>

					<!-- LEVEL 2: ALERT SEVERITY LEVEL FOLDERS -->
					{#if isScanOpen(node.scan.id)}
						<div class="severity-folders-container">
							{#each node.severityGroups as sg}
								{@const sevKey = `${node.scan.id}__${sg.severity}`}
								<div class="severity-folder-card sev-border-{sg.severity}">
									<!-- LEVEL 2 HEADER: ALERT LEVEL -->
									<div class="severity-header sev-bg-{sg.severity}" onclick={() => toggleSeverity(sevKey)}>
										<div class="sev-header-title">
											<span class="tree-sub-toggle">{isSeverityOpen(sevKey) ? '▼' : '▶'}</span>
											<span class="sev-icon">{sg.icon}</span>
											<span class="sev-name font-mono">{sg.label}</span>
											<span class="sev-count-badge font-mono">({sg.findings.length} findings)</span>
										</div>
									</div>

									<!-- LEVEL 3: INDIVIDUAL FINDINGS LEAVES -->
									{#if isSeverityOpen(sevKey)}
										<div class="findings-leaves-list">
											{#each sg.findings as f, index}
												<div class="finding-leaf-card">
													<div class="leaf-top-row">
														<div class="leaf-id-group">
															<span class="index-num">#{index + 1}</span>
															<code class="rule-title">{f.rule_id}</code>
															{#if f.file_path}
																<span class="file-path-tag">📍 {f.file_path}:{f.line_start || 1}</span>
															{/if}
														</div>

														<button class="btn-ai-fix" onclick={() => analyzeWithAI(f)}>
															🤖 AI Fix & Code Diff
														</button>
													</div>

													<p class="leaf-message">{f.message}</p>
												</div>
											{/each}
										</div>
									{/if}
								</div>
							{/each}
						</div>
					{/if}
				</div>
			{/each}
		</div>
	{/if}

	<!-- MODAL: AI COMPREHENSIVE TEST AUDIT REPORT VIEWER & EXPORTER -->
	{#if activeAuditReport}
		<div class="ai-drawer-overlay" onclick={() => activeAuditReport = null}>
			<div class="ai-drawer-card audit-report-modal" onclick={(e) => e.stopPropagation()}>
				<div class="ai-drawer-header">
					<div>
						<h2>{activeAuditReport.title}</h2>
						<p class="sub">Target: <code>{activeAuditReport.testNode?.repoName}</code> • Generated by Supreme Court LLM</p>
					</div>
					<div class="modal-head-actions">
						<button class="btn btn-export-md" onclick={downloadActiveAIReport}>
							📄 Download MD Report
						</button>
						<button class="btn-close" onclick={() => activeAuditReport = null}>✕</button>
					</div>
				</div>
				<div class="ai-drawer-body">
					<pre class="ai-code-view"><code>{activeAuditReport.content}</code></pre>
				</div>
			</div>
		</div>
	{/if}

	<!-- MODAL: SINGLE FINDING AI EXPLANATION DRAWER -->
	{#if activeFinding}
		<div class="ai-drawer-overlay" onclick={() => activeFinding = null}>
			<div class="ai-drawer-card" onclick={(e) => e.stopPropagation()}>
				<div class="ai-drawer-header">
					<div>
						<h2>🤖 AI Remediation: {activeFinding.rule_id}</h2>
						<p class="sub">Severity: <b>{activeFinding.severity.toUpperCase()}</b> • Target: <code>{activeFinding.file_path}</code></p>
					</div>
					<button class="btn-close" onclick={() => activeFinding = null}>✕</button>
				</div>
				<div class="ai-drawer-body">
					{#if aiLoading}
						<div class="loading-state">
							<div class="spinner"></div>
							<p>Consulting Supreme Court LLM for code diff and remediation advice...</p>
						</div>
					{:else if aiError}
						<div class="error-box">{aiError}</div>
					{:else if aiExplanation}
						<pre class="ai-code-view"><code>{aiExplanation}</code></pre>
					{/if}
				</div>
			</div>
		</div>
	{/if}
</div>

<style>
	.vuln-radar-page { padding: 24px; max-width: 1600px; margin: 0 auto; display: flex; flex-direction: column; gap: 20px; }
	.page-header { display: flex; justify-content: space-between; align-items: center; }
	.page-header h1 { margin: 0 0 4px; font-size: 20px; font-weight: 800; color: #ffffff; letter-spacing: 0.5px; }
	.subtitle { margin: 0; color: #8b9bb4; font-size: 13px; }
	
	.header-actions { display: flex; gap: 10px; }
	.btn { display: inline-flex; align-items: center; gap: 8px; padding: 8px 14px; border-radius: 6px; font-weight: 600; font-size: 12px; cursor: pointer; border: none; transition: all 0.15s ease; }
	.btn-primary { background: #00e5ff; color: #090d16; font-weight: 700; }
	.btn-primary:hover { background: #33ebff; }
	.btn-secondary { background: #141c2e; border: 1px solid #1c2638; color: #8b9bb4; }
	.btn-secondary:hover { background: #1c2638; color: #ffffff; }
	.btn-danger { background: rgba(255, 0, 85, 0.15); border: 1px solid #ff0055; color: #ff0055; font-weight: 700; }
	.btn-danger:hover { background: #ff0055; color: #ffffff; }

	.btn-delete-test { background: rgba(255, 0, 85, 0.15); border: 1px solid #ff0055; color: #ff0055; font-weight: 700; }
	.btn-delete-test:hover { background: #ff0055; color: #ffffff; }

	.btn-export-test { background: rgba(0, 255, 157, 0.15); border: 1px solid #00ff9d; color: #00ff9d; }
	.btn-export-test:hover { background: #00ff9d; color: #090d16; }

	.btn-ai-report { background: rgba(189, 0, 255, 0.2); border: 1px solid #bd00ff; color: #e07aff; }
	.btn-ai-report:hover { background: #bd00ff; color: #ffffff; }

	.btn-export-md { background: rgba(0, 229, 255, 0.2); border: 1px solid #00e5ff; color: #00e5ff; font-weight: 700; font-size: 12px; padding: 6px 14px; border-radius: 4px; }
	.btn-export-md:hover { background: #00e5ff; color: #090d16; }

	.btn-ai-fix { background: rgba(0, 229, 255, 0.15); border: 1px solid #00e5ff; color: #00e5ff; font-weight: 700; font-size: 11px; padding: 5px 12px; border-radius: 4px; cursor: pointer; }
	.btn-ai-fix:hover { background: #00e5ff; color: #090d16; }

	/* Telemetry Stat Cards */
	.stats-row { display: grid; grid-template-columns: repeat(5, 1fr); gap: 12px; }
	@media (max-width: 900px) { .stats-row { grid-template-columns: repeat(2, 1fr); } }
	.stat-card { background: #0d121f; border: 1px solid #1c2638; border-radius: 8px; padding: 14px 16px; cursor: pointer; transition: all 0.15s ease; }
	.stat-card:hover, .stat-card.active { border-color: #00e5ff; background: #141c2e; }
	.stat-label { display: block; font-size: 10px; font-weight: 800; color: #62728d; letter-spacing: 0.5px; margin-bottom: 4px; }
	.stat-val { font-size: 20px; font-weight: 800; font-family: monospace; color: #ffffff; }
	.stat-card.crit .stat-val { color: #ff0055; }
	.stat-card.high .stat-val { color: #fab387; }
	.stat-card.med .stat-val { color: #ffb800; }
	.stat-card.low .stat-val { color: #00ff9d; }

	/* Filter Toolbar */
	.filter-toolbar { display: flex; gap: 12px; align-items: center; background: #0d121f; border: 1px solid #1c2638; border-radius: 8px; padding: 12px 16px; }
	@media (max-width: 800px) { .filter-toolbar { flex-direction: column; align-items: stretch; } }
	.search-box { flex: 1; display: flex; align-items: center; gap: 8px; background: #090d16; border: 1px solid #1f293d; border-radius: 6px; padding: 8px 12px; }
	.search-box input { background: none; border: none; color: #ffffff; width: 100%; font-size: 13px; outline: none; }
	.filter-selects { display: flex; gap: 10px; }
	.filter-selects select { background: #090d16; border: 1px solid #1f293d; color: #d1d7e0; padding: 8px 12px; border-radius: 6px; font-size: 12px; outline: none; }

	/* HIERARCHICAL TREE VIEW */
	.treeview-container { display: flex; flex-direction: column; gap: 18px; }
	
	.test-tree-card {
		background: #0d121f;
		border: 1px solid #1c2638;
		border-radius: 8px;
		overflow: hidden;
		box-shadow: 0 4px 16px rgba(0, 0, 0, 0.4);
	}

	/* LEVEL 1: TEST HEADER */
	.test-header {
		padding: 14px 20px;
		background: #111827;
		display: flex;
		justify-content: space-between;
		align-items: center;
		cursor: pointer;
		user-select: none;
		border-bottom: 1px solid #1c2638;
		transition: background 0.15s ease;
	}
	.test-header:hover { background: #141c2e; }

	.test-header-left { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
	.tree-toggle { font-size: 11px; color: #00e5ff; width: 14px; }
	.tool-badge { background: #141c2e; color: #00e5ff; border: 1px solid #1c2638; padding: 3px 8px; border-radius: 4px; font-size: 11px; font-weight: 800; font-family: monospace; }
	.test-type-tag { font-size: 10px; color: #62728d; font-family: monospace; font-weight: 700; }
	.test-target { font-size: 13px; color: #ffffff; }
	.test-target code { color: #00e5ff; }
	.test-date { font-size: 11px; color: #8b9bb4; font-family: monospace; }

	.test-header-right { display: flex; align-items: center; gap: 10px; }
	.sev-summary-cluster { display: flex; gap: 6px; align-items: center; }
	.pill-crit { background: rgba(255, 0, 85, 0.2); color: #ff0055; border: 1px solid #ff0055; font-size: 11px; font-weight: 800; padding: 2px 7px; border-radius: 4px; font-family: monospace; }
	.pill-high { background: rgba(250, 179, 135, 0.2); color: #fab387; border: 1px solid #fab387; font-size: 11px; font-weight: 800; padding: 2px 7px; border-radius: 4px; font-family: monospace; }
	.pill-med { background: rgba(255, 184, 0, 0.2); color: #ffb800; border: 1px solid #ffb800; font-size: 11px; font-weight: 800; padding: 2px 7px; border-radius: 4px; font-family: monospace; }
	.pill-low { background: rgba(0, 255, 157, 0.2); color: #00ff9d; border: 1px solid #00ff9d; font-size: 11px; font-weight: 800; padding: 2px 7px; border-radius: 4px; font-family: monospace; }
	.pill-total { background: #1f293d; color: #d1d7e0; font-size: 11px; font-weight: 700; padding: 3px 8px; border-radius: 4px; font-family: monospace; }

	/* LEVEL 2: SEVERITY LEVEL FOLDERS */
	.severity-folders-container { padding: 14px 18px; display: flex; flex-direction: column; gap: 14px; background: #090d16; }
	.severity-folder-card { background: #0d121f; border-radius: 6px; overflow: hidden; border: 1px solid #1c2638; }
	
	.sev-border-critical { border-left: 4px solid #ff0055; }
	.sev-border-high { border-left: 4px solid #fab387; }
	.sev-border-medium { border-left: 4px solid #ffb800; }
	.sev-border-low { border-left: 4px solid #00ff9d; }

	.severity-header {
		padding: 10px 16px;
		display: flex;
		justify-content: space-between;
		align-items: center;
		cursor: pointer;
		user-select: none;
		border-bottom: 1px solid #1c2638;
	}
	.sev-bg-critical { background: rgba(255, 0, 85, 0.08); }
	.sev-bg-high { background: rgba(250, 179, 135, 0.08); }
	.sev-bg-medium { background: rgba(255, 184, 0, 0.08); }
	.sev-bg-low { background: rgba(0, 255, 157, 0.08); }

	.sev-header-title { display: flex; align-items: center; gap: 8px; }
	.tree-sub-toggle { font-size: 10px; color: #8b9bb4; }
	.sev-icon { font-size: 14px; }
	.sev-name { font-size: 12px; font-weight: 800; letter-spacing: 0.5px; color: #ffffff; }
	.sev-count-badge { font-size: 11px; color: #8b9bb4; }

	/* LEVEL 3: INDIVIDUAL FINDINGS LEAVES */
	.findings-leaves-list { padding: 10px 14px; display: flex; flex-direction: column; gap: 8px; background: #090d16; }
	
	.finding-leaf-card {
		background: #111827;
		border: 1px solid #1c2638;
		border-radius: 6px;
		padding: 12px 16px;
		transition: border-color 0.15s ease;
	}
	.finding-leaf-card:hover { border-color: #00e5ff; }

	.leaf-top-row { display: flex; justify-content: space-between; align-items: center; margin-bottom: 6px; }
	.leaf-id-group { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
	.index-num { font-family: monospace; font-size: 11px; color: #62728d; font-weight: bold; }
	.rule-title { font-family: monospace; color: #00e5ff; font-size: 13px; font-weight: 800; }
	.file-path-tag { font-size: 11px; color: #8b9bb4; font-family: monospace; background: #090d16; padding: 2px 6px; border-radius: 4px; border: 1px solid #1c2638; }
	.leaf-message { margin: 0; font-size: 12px; color: #d1d7e0; line-height: 1.4; }

	.empty-state { text-align: center; padding: 60px 20px; background: #0d121f; border-radius: 8px; border: 1px dashed #1c2638; }
	.empty-icon { font-size: 48px; margin-bottom: 16px; }

	/* AI Drawer & Modal */
	.ai-drawer-overlay { position: fixed; inset: 0; background: rgba(0, 0, 0, 0.85); backdrop-filter: blur(4px); display: flex; align-items: center; justify-content: center; z-index: 1000; padding: 20px; }
	.ai-drawer-card { background: #0d121f; border: 1px solid #00e5ff; border-radius: 10px; width: 100%; max-width: 900px; max-height: 85vh; display: flex; flex-direction: column; box-shadow: 0 0 32px rgba(0, 229, 255, 0.25); }
	.audit-report-modal { max-width: 1000px; border-color: #bd00ff; box-shadow: 0 0 36px rgba(189, 0, 255, 0.25); }
	
	.ai-drawer-header { padding: 18px 24px; border-bottom: 1px solid #1c2638; display: flex; justify-content: space-between; align-items: center; }
	.ai-drawer-header h2 { margin: 0 0 4px; font-size: 16px; font-weight: 800; color: #ffffff; }
	.audit-report-modal .ai-drawer-header h2 { color: #e07aff; }
	.ai-drawer-header .sub { margin: 0; font-size: 12px; color: #8b9bb4; }
	
	.modal-head-actions { display: flex; align-items: center; gap: 12px; }
	.btn-close { background: none; border: none; color: #8b9bb4; font-size: 20px; cursor: pointer; }
	.btn-close:hover { color: #ff0055; }
	
	.ai-drawer-body { padding: 20px 24px; overflow-y: auto; flex: 1; }
	.ai-code-view { background: #090d16; border: 1px solid #1c2638; border-radius: 6px; padding: 18px; font-family: "JetBrains Mono", monospace; font-size: 12px; color: #d1d7e0; white-space: pre-wrap; line-height: 1.6; }
	.error-box { background: rgba(255, 0, 85, 0.15); border: 1px solid #ff0055; color: #ff0055; padding: 12px; border-radius: 6px; font-size: 13px; }
</style>