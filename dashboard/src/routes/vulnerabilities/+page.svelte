<script lang="ts">
	import { activate, dismiss } from '$lib/interaction';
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
		tool_name?: string;
		scan_type?: string;
		project_path?: string;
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
	let filterTool = $state<string>('all');
	let searchQuery = $state('');
	let viewMode = $state<'grouped' | 'list'>('grouped');
	let scans = $state<Scan[]>([]);

	// Active Finding for Single-finding Slide-over
	let activeFinding = $state<Finding | null>(null);

	// Remediation Guide Modal State (Single Finding)
	let showRemediationModal = $state(false);
	let aiLoading = $state(false);
	let aiExplanation = $state<string | null>(null);
	let aiError = $state<string | null>(null);

	// Batch AI Scan Session Report State
	let showBatchReportModal = $state(false);
	let batchScan = $state<Scan | null>(null);
	let batchLoading = $state(false);
	let batchReportContent = $state('');
	let batchError = $state<string | null>(null);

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
						tool_name: s.tool_name,
						scan_type: s.scan_type,
						project_path: s.project_path,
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

	function getRepoName(path: string): string {
		const clean = path.replace('https://github.com/', '').replace('git@github.com:', '');
		return clean.replace(/\.git$/, '') || path;
	}

	let filteredFindings = $derived(
		findings.filter(f => {
			if (filterSeverity !== 'all' && f.severity !== filterSeverity) return false;
			if (filterTool !== 'all' && f.tool_name !== filterTool) return false;
			if (searchQuery) {
				const q = searchQuery.toLowerCase();
				return f.rule_id.toLowerCase().includes(q) || 
					f.message.toLowerCase().includes(q) || 
					f.file_path.toLowerCase().includes(q) ||
					(f.tool_name || '').toLowerCase().includes(q);
			}
			return true;
		})
	);

	// Group findings by Scan Test Session
	let groupedByScan = $derived(() => {
		const map = new Map<number, { scan: Scan | undefined; items: Finding[] }>();
		for (const f of filteredFindings) {
			if (!map.has(f.scan_id)) {
				const sc = scans.find(s => s.id === f.scan_id);
				map.set(f.scan_id, { scan: sc, items: [] });
			}
			map.get(f.scan_id)!.items.push(f);
		}
		return Array.from(map.entries()).map(([scanId, data]) => ({
			scanId,
			scan: data.scan,
			findings: data.items
		}));
	});

	let stats = $derived({
		total: findings.length,
		critical: findings.filter(f => f.severity === 'critical').length,
		high: findings.filter(f => f.severity === 'high').length,
		medium: findings.filter(f => f.severity === 'medium').length,
		low: findings.filter(f => f.severity === 'low').length,
		tools: Array.from(new Set(findings.map(f => f.tool_name).filter(Boolean)))
	});

	// Single Finding Remediation Guide Generation
	async function openRemediationGuide(finding: Finding) {
		activeFinding = finding;
		showRemediationModal = true;
		aiLoading = true;
		aiExplanation = null;
		aiError = null;

		const apiKey = localStorage.getItem('dikastis_nvidia_key') || '';
		let model = localStorage.getItem('dikastis_model') || 'meta/llama-3.3-70b-instruct';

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
				throw new Error(errData || 'Remediation request failed');
			}

			const data = await res.json();
			if (data.choices && data.choices[0] && data.choices[0].message) {
				aiExplanation = data.choices[0].message.content;
			} else {
				aiExplanation = 'No remediation advice generated.';
			}
		} catch (err) {
			aiError = err instanceof Error ? err.message : 'Failed to query remediation engine';
		} finally {
			aiLoading = false;
		}
	}

	// Comprehensive AI Scan Session Remediation Report (Whole Test)
	async function generateBatchScanReport(scan: Scan | undefined, scanId: number) {
		if (!scan) {
			scan = scans.find(s => s.id === scanId) || {
				id: scanId,
				scan_type: 'sast',
				tool_name: 'scanner',
				project_path: 'Current Project',
				started_at: new Date().toISOString(),
				findings_count: 0,
				critical_count: 0,
				high_count: 0,
				medium_count: 0,
				low_count: 0
			};
		}
		batchScan = scan;
		showBatchReportModal = true;
		batchLoading = true;
		batchReportContent = '';
		batchError = null;

		const apiKey = localStorage.getItem('dikastis_nvidia_key') || '';
		let model = localStorage.getItem('dikastis_model') || 'meta/llama-3.3-70b-instruct';

		try {
			const res = await fetch('/api/v1/ai/scan-report', {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json',
					'Authorization': apiKey
				},
				body: JSON.stringify({
					scan_id: scanId,
					model: model
				})
			});

			if (!res.ok) {
				throw new Error('Failed to start report stream');
			}

			const reader = res.body?.getReader();
			const decoder = new TextDecoder();
			if (!reader) throw new Error('Streaming not supported');

			while (true) {
				const { done, value } = await reader.read();
				if (done) break;
				const text = decoder.decode(value, { stream: true });
				const lines = text.split('\n');
				for (const line of lines) {
					if (line.startsWith('data: ')) {
						const chunk = line.slice(6);
						if (chunk === '[DONE]') {
							batchLoading = false;
							break;
						}
						batchReportContent += chunk + '\n';
					}
				}
			}
		} catch (err) {
			batchError = err instanceof Error ? err.message : 'Report generation error';
		} finally {
			batchLoading = false;
		}
	}

	function exportFindingJSON(finding: Finding) {
		const blob = new Blob([JSON.stringify(finding, null, 2)], { type: 'application/json' });
		const url = URL.createObjectURL(blob);
		const a = document.createElement('a');
		a.href = url;
		a.download = `finding-${finding.rule_id}-${Date.now()}.json`;
		a.click();
		URL.revokeObjectURL(url);
	}

	function downloadBatchReport() {
		if (!batchReportContent) return;
		const blob = new Blob([batchReportContent], { type: 'text/markdown' });
		const url = URL.createObjectURL(blob);
		const a = document.createElement('a');
		a.href = url;
		a.download = `security-remediation-report-test-${batchScan?.id || 'all'}-${Date.now()}.md`;
		a.click();
		URL.revokeObjectURL(url);
	}

	onMount(() => {
		fetchData();
	});
</script>

<div class="vuln-matrix-container">
	<!-- Page Header -->
	<header class="matrix-header">
		<div>
			<div class="meta-label">SECURITY & HARDENING</div>
			<h1 class="page-title">Vulnerability Matrix</h1>
			<p class="page-subtitle">Security findings mapped directly to each test session and scanning engine.</p>
		</div>
		<div class="header-actions">
			<!-- View Mode Toggle -->
			<div class="segmented-control" style="margin-right: 0.75rem;">
				<button class="segment-btn" class:active={viewMode === 'grouped'} onclick={() => viewMode = 'grouped'}>
					By Test Session
				</button>
				<button class="segment-btn" class:active={viewMode === 'list'} onclick={() => viewMode = 'list'}>
					All Findings
				</button>
			</div>

			<button class="btn-secondary-glass" onclick={fetchData}>
				<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><path d="M21.5 2v6h-6M21.34 15.57a10 10 0 1 1-.57-8.38l5.67-5.67"/></svg>
				Refresh
			</button>
		</div>
	</header>

	<!-- Severity Filter Cards -->
	<div class="severity-cards-grid">
		<button class="sev-card all" class:active={filterSeverity === 'all'} onclick={() => filterSeverity = 'all'}>
			<div class="sev-top">
				<span class="sev-name">All Findings</span>
				<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><rect width="18" height="18" x="3" y="3" rx="2"/><path d="M3 9h18"/><path d="M9 21V9"/></svg>
			</div>
			<div class="sev-count">{stats.total}</div>
		</button>

		<button class="sev-card crit" class:active={filterSeverity === 'critical'} onclick={() => filterSeverity = 'critical'}>
			<div class="sev-top">
				<span class="sev-name">Critical</span>
				<span class="sev-dot crit"></span>
			</div>
			<div class="sev-count">{stats.critical}</div>
		</button>

		<button class="sev-card high" class:active={filterSeverity === 'high'} onclick={() => filterSeverity = 'high'}>
			<div class="sev-top">
				<span class="sev-name">High</span>
				<span class="sev-dot high"></span>
			</div>
			<div class="sev-count">{stats.high}</div>
		</button>

		<button class="sev-card med" class:active={filterSeverity === 'medium'} onclick={() => filterSeverity = 'medium'}>
			<div class="sev-top">
				<span class="sev-name">Medium</span>
				<span class="sev-dot med"></span>
			</div>
			<div class="sev-count">{stats.medium}</div>
		</button>

		<button class="sev-card low" class:active={filterSeverity === 'low'} onclick={() => filterSeverity = 'low'}>
			<div class="sev-top">
				<span class="sev-name">Low</span>
				<span class="sev-dot low"></span>
			</div>
			<div class="sev-count">{stats.low}</div>
		</button>
	</div>

	<!-- Filter Controls & Engine Pill Selector -->
	<div class="filters-toolbar">
		<div class="search-bar-wrap">
			<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" class="search-icon"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>
			<input type="text" bind:value={searchQuery} placeholder="Filter by rule, package, CVE, or file (e.g. semgrep, trivy, CVE-2026)..." />
		</div>

		<!-- Engine Quick Filter Pills -->
		<div class="engine-pills">
			<button class="pill-toggle" class:active={filterTool === 'all'} onclick={() => filterTool = 'all'}>
				<span class="pill-dot"></span>
				All Engines
			</button>
			{#each stats.tools as tool}
				<button class="pill-toggle" class:active={filterTool === tool} onclick={() => filterTool = tool || 'all'}>
					<span class="pill-dot"></span>
					{tool?.toUpperCase()}
				</button>
			{/each}
		</div>
	</div>

	<!-- Content Area -->
	{#if loading}
		<div class="empty-state-box">
			<span class="spinner"></span>
			<p>Loading security findings...</p>
		</div>
	{:else if filteredFindings.length === 0}
		<div class="empty-state-box">
			<svg width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" style="color: var(--text-muted);"><circle cx="12" cy="12" r="10"/><path d="m9 12 2 2 4-4"/></svg>
			<p>No security findings matching the selected filter.</p>
		</div>
	{:else if viewMode === 'grouped'}
		<!-- Grouped View: Grouped by Scan Session -->
		<div class="scan-groups-container">
			{#each groupedByScan() as group}
				<div class="scan-group-card">
					<!-- Scan Session Meta Header -->
					<div class="scan-group-header">
						<div class="scan-group-left">
							<div class="tool-engine-badge {group.scan?.tool_name}">
								<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/></svg>
								<span>{group.scan?.tool_name?.toUpperCase() || 'SCANNER'}</span>
							</div>
							<div class="scan-meta-info">
								<span class="scan-target">{getRepoName(group.scan?.project_path || '')}</span>
								<span class="scan-type-tag">Type: {group.scan?.scan_type?.toUpperCase()}</span>
								<span class="scan-time">Test #{group.scanId} • {formatDateTime(group.scan?.started_at)}</span>
							</div>
						</div>
						<div class="scan-group-right">
							<!-- Master Session Remediation Report Button -->
							<button class="btn-primary-glow-sm" onclick={() => generateBatchScanReport(group.scan, group.scanId)}>
								<svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polygon points="13 2 3 14 12 14 11 22 21 10 12 10 13 2"/></svg>
								Generate Full Remediation Plan
							</button>
							<span class="finding-badge-count">{group.findings.length} finding(s)</span>
						</div>
					</div>

					<!-- Findings inside this Scan -->
					<div class="scan-group-findings">
						{#each group.findings as finding}
							<div role="button" tabindex="0" onkeydown={activate} class="finding-card sev-{finding.severity}" onclick={() => activeFinding = finding}>
								<div class="stripe sev-bg-{finding.severity}"></div>
								<div class="finding-content">
									<div class="finding-top">
										<div class="title-group">
											<span class="sev-pill {finding.severity}">{finding.severity.toUpperCase()}</span>
											<h3 class="finding-rule">{finding.rule_id}</h3>
										</div>
										<div class="action-buttons">
											<button class="btn-micro" onclick={(e) => { e.stopPropagation(); openRemediationGuide(finding); }} title="Generate Remediation Code Diff">
												<svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><polygon points="13 2 3 14 12 14 11 22 21 10 12 10 13 2"/></svg>
												Fix Diff
											</button>
											<button class="btn-micro-icon" onclick={(e) => { e.stopPropagation(); exportFindingJSON(finding); }} title="Export Finding JSON">
												<svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="7 10 12 15 17 10"/><line x1="12" y1="15" x2="12" y2="3"/></svg>
											</button>
										</div>
									</div>

									<p class="finding-msg">{finding.message}</p>

									<div class="finding-bottom">
										<div class="file-tag">
											<svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><path d="M14.5 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7.5L14.5 2z"/><polyline points="14 2 14 8 20 8"/></svg>
											<span>{finding.file_path || 'Repository root'}:{finding.line_start || 1}</span>
										</div>
									</div>
								</div>
							</div>
						{/each}
					</div>
				</div>
			{/each}
		</div>
	{:else}
		<!-- Flat List View -->
		<div class="findings-list">
			{#each filteredFindings as finding}
				<div role="button" tabindex="0" onkeydown={activate} class="finding-card sev-{finding.severity}" onclick={() => activeFinding = finding}>
					<div class="stripe sev-bg-{finding.severity}"></div>

					<div class="finding-content">
						<div class="finding-top">
							<div class="title-group">
								<span class="sev-pill {finding.severity}">{finding.severity.toUpperCase()}</span>
								<span class="engine-tag">{finding.tool_name?.toUpperCase()}</span>
								<h3 class="finding-rule">{finding.rule_id}</h3>
							</div>
							<div class="action-buttons">
								<button class="btn-micro" onclick={(e) => { e.stopPropagation(); openRemediationGuide(finding); }} title="Generate Remediation Code Diff">
									<svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><polygon points="13 2 3 14 12 14 11 22 21 10 12 10 13 2"/></svg>
									Fix Diff
								</button>
								<button class="btn-micro-icon" onclick={(e) => { e.stopPropagation(); exportFindingJSON(finding); }} title="Export Finding JSON">
									<svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="7 10 12 15 17 10"/><line x1="12" y1="15" x2="12" y2="3"/></svg>
								</button>
							</div>
						</div>

						<p class="finding-msg">{finding.message}</p>

						<div class="finding-bottom">
							<div class="file-tag">
								<svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><path d="M14.5 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7.5L14.5 2z"/><polyline points="14 2 14 8 20 8"/></svg>
								<span>{finding.file_path || 'Repository root'}:{finding.line_start || 1}</span>
							</div>
							<span class="finding-date">Test #{finding.scan_id} • {formatDateTime(finding.created_at)}</span>
						</div>
					</div>
				</div>
			{/each}
		</div>
	{/if}
</div>

<!-- Slide-over Drawer for Full Finding Details -->
{#if activeFinding && !showRemediationModal && !showBatchReportModal}
	<div class="slideover-overlay" use:dismiss={() => activeFinding = null}>
		<div class="slideover-panel">
			<div class="drawer-header">
				<div>
					<div style="display: flex; gap: 0.5rem; align-items: center; margin-bottom: 0.5rem;">
						<span class="sev-pill {activeFinding.severity}">{activeFinding.severity.toUpperCase()}</span>
						<span class="engine-tag">{activeFinding.tool_name?.toUpperCase()} • Test #{activeFinding.scan_id}</span>
					</div>
					<h2 class="drawer-title">{activeFinding.rule_id}</h2>
				</div>
				<button class="btn-secondary-glass" onclick={() => activeFinding = null}>✕</button>
			</div>

			<div class="drawer-body">
				<div class="detail-section">
					<div class="section-lbl">TEST SESSION DETAILS</div>
					<div class="code-box font-mono">
						Engine: {activeFinding.tool_name?.toUpperCase()} ({activeFinding.scan_type})<br/>
						Target: {activeFinding.project_path}<br/>
						Test ID: #{activeFinding.scan_id}
					</div>
				</div>

				<div class="detail-section">
					<div class="section-lbl">FILE LOCATION</div>
					<div class="code-box font-mono">{activeFinding.file_path}:{activeFinding.line_start || 1}</div>
				</div>

				<div class="detail-section">
					<div class="section-lbl">SECURITY EXPLANATION</div>
					<p class="detail-desc">{activeFinding.message}</p>
				</div>

				<div class="drawer-actions">
					<button class="btn-primary-glow" onclick={() => { if (activeFinding) openRemediationGuide(activeFinding); }}>
						<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polygon points="13 2 3 14 12 14 11 22 21 10 12 10 13 2"/></svg>
						Generate Code Diff & Remediation
					</button>
					<button class="btn-secondary-glass" onclick={() => { if (activeFinding) exportFindingJSON(activeFinding); }}>
						Export JSON
					</button>
				</div>
			</div>
		</div>
	</div>
{/if}

<!-- Single Finding Remediation Guide Modal -->
{#if showRemediationModal && activeFinding}
	<div class="slideover-overlay" use:dismiss={() => showRemediationModal = false}>
		<div class="slideover-panel" style="max-width: 680px;">
			<div class="drawer-header">
				<div>
					<span class="sev-pill {activeFinding.severity}">{activeFinding.severity.toUpperCase()}</span>
					<h2 class="drawer-title">Remediation Guide: {activeFinding.rule_id}</h2>
				</div>
				<button class="btn-secondary-glass" onclick={() => showRemediationModal = false}>✕</button>
			</div>

			<div class="drawer-body">
				{#if aiLoading}
					<div class="empty-state-box">
						<span class="spinner"></span>
						<p>Generating code diff and remediation guide...</p>
					</div>
				{:else if aiError}
					<div class="error-banner">{aiError}</div>
				{:else if aiExplanation}
					<pre class="code-box-full"><code>{aiExplanation}</code></pre>
				{/if}
			</div>
		</div>
	</div>
{/if}

<!-- Full Test Session Batch AI Report Modal -->
{#if showBatchReportModal}
	<div class="slideover-overlay" use:dismiss={() => showBatchReportModal = false}>
		<div class="slideover-panel" style="max-width: 750px;">
			<div class="drawer-header">
				<div>
					<div style="display: flex; gap: 0.5rem; align-items: center; margin-bottom: 0.5rem;">
						<span class="tool-engine-badge {batchScan?.tool_name}">{batchScan?.tool_name?.toUpperCase() || 'SCANNER'}</span>
						<span class="engine-tag">Test #{batchScan?.id}</span>
					</div>
					<h2 class="drawer-title">Remediation Master Plan: {getRepoName(batchScan?.project_path || '')}</h2>
				</div>
				<div style="display: flex; gap: 0.5rem; align-items: center;">
					{#if batchReportContent}
						<button class="btn-secondary-glass" onclick={downloadBatchReport}>
							Download .MD
						</button>
					{/if}
					<button class="btn-secondary-glass" onclick={() => showBatchReportModal = false}>✕</button>
				</div>
			</div>

			<div class="drawer-body">
				{#if batchLoading && !batchReportContent}
					<div class="empty-state-box">
						<span class="spinner"></span>
						<p>Synthesizing remediation strategy across all findings in Test #{batchScan?.id}...</p>
					</div>
				{:else if batchError}
					<div class="error-banner">{batchError}</div>
				{:else if batchReportContent}
					<div class="markdown-report-stream">
						<pre class="code-box-full"><code>{batchReportContent}</code></pre>
						{#if batchLoading}
							<span class="spinner" style="margin-top: 0.5rem;"></span>
						{/if}
					</div>
				{/if}
			</div>
		</div>
	</div>
{/if}

<style>
	.vuln-matrix-container {
		display: flex;
		flex-direction: column;
		gap: 2rem;
		max-width: 1200px;
	}

	.matrix-header {
		display: flex;
		justify-content: space-between;
		align-items: flex-end;
	}

	.header-actions {
		display: flex;
		align-items: center;
	}

	.meta-label {
		font-size: 0.75rem;
		color: #60A5FA;
		font-weight: 500;
		letter-spacing: 0.06em;
		margin-bottom: 0.25rem;
	}

	.page-title {
		font-size: 2.25rem;
		font-weight: 550;
		color: #F1F5F9;
		letter-spacing: -0.035em;
		margin: 0 0 0.4rem;
	}

	.page-subtitle {
		font-size: 0.95rem;
		color: #94A3B8;
		font-weight: 350;
		margin: 0;
	}

	/* Severity Filter Cards */
	.severity-cards-grid {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(170px, 1fr));
		gap: 1rem;
	}

	.sev-card {
		background: rgba(17, 24, 39, 0.4);
		backdrop-filter: blur(16px);
		border: 1px solid rgba(255, 255, 255, 0.06);
		border-radius: 12px;
		padding: 1.15rem 1.35rem;
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
		cursor: pointer;
		text-align: left;
		transition: all 0.2s cubic-bezier(0.16, 1, 0.3, 1);
	}

	.sev-card:hover {
		background: rgba(30, 41, 59, 0.5);
		border-color: rgba(255, 255, 255, 0.12);
		transform: translateY(-2px);
	}

	.sev-card.active {
		background: rgba(30, 41, 59, 0.7);
		border-color: rgba(59, 130, 246, 0.5);
		box-shadow: 0 0 20px -4px rgba(59, 130, 246, 0.25);
	}

	.sev-top {
		display: flex;
		align-items: center;
		justify-content: space-between;
		color: #94A3B8;
		font-size: 0.82rem;
		font-weight: 450;
	}

	.sev-card.active .sev-top {
		color: #F1F5F9;
	}

	.sev-count {
		font-size: 1.75rem;
		font-weight: 550;
		color: #F1F5F9;
		line-height: 1;
	}

	.sev-dot {
		width: 8px;
		height: 8px;
		border-radius: 50%;
	}

	.sev-dot.crit { background: #EF4444; box-shadow: 0 0 8px #EF4444; }
	.sev-dot.high { background: #F97316; box-shadow: 0 0 8px #F97316; }
	.sev-dot.med { background: #FACC15; box-shadow: 0 0 8px #FACC15; }
	.sev-dot.low { background: #3B82F6; box-shadow: 0 0 8px #3B82F6; }

	/* Filter Toolbar */
	.filters-toolbar {
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
	}

	.engine-pills {
		display: flex;
		gap: 0.5rem;
		flex-wrap: wrap;
	}

	.search-bar-wrap {
		position: relative;
		display: flex;
		align-items: center;
	}

	.search-icon {
		position: absolute;
		left: 1.25rem;
		color: #64748B;
		pointer-events: none;
	}

	.search-bar-wrap input {
		width: 100%;
		padding-left: 3rem;
		font-size: 0.88rem;
		font-weight: 350;
	}

	/* Grouped View Style */
	.scan-groups-container {
		display: flex;
		flex-direction: column;
		gap: 1.75rem;
	}

	.scan-group-card {
		background: rgba(17, 24, 39, 0.25);
		border: 1px solid rgba(255, 255, 255, 0.06);
		border-radius: 14px;
		padding: 1.5rem;
		display: flex;
		flex-direction: column;
		gap: 1rem;
	}

	.scan-group-header {
		display: flex;
		justify-content: space-between;
		align-items: center;
		border-bottom: 1px solid rgba(255, 255, 255, 0.05);
		padding-bottom: 1rem;
		flex-wrap: wrap;
		gap: 0.75rem;
	}

	.scan-group-left {
		display: flex;
		align-items: center;
		gap: 1rem;
	}

	.scan-group-right {
		display: flex;
		align-items: center;
		gap: 0.75rem;
	}

	.btn-primary-glow-sm {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		background: linear-gradient(180deg, #3B82F6 0%, #2563EB 100%);
		color: #ffffff;
		font-weight: 500;
		font-size: 0.78rem;
		padding: 0.45rem 1rem;
		border-radius: 999px;
		border: none;
		cursor: pointer;
		box-shadow: 0 0 16px -2px rgba(59, 130, 246, 0.35);
		transition: all 0.2s cubic-bezier(0.16, 1, 0.3, 1);
	}

	.btn-primary-glow-sm:hover {
		transform: translateY(-1px);
		box-shadow: 0 0 24px rgba(59, 130, 246, 0.5);
	}

	.tool-engine-badge {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		background: rgba(59, 130, 246, 0.15);
		color: #60A5FA;
		border: 1px solid rgba(59, 130, 246, 0.3);
		padding: 0.35rem 0.75rem;
		border-radius: 8px;
		font-size: 0.8rem;
		font-weight: 600;
		letter-spacing: 0.04em;
	}

	.tool-engine-badge.semgrep {
		background: rgba(16, 185, 129, 0.15);
		color: #34D399;
		border-color: rgba(16, 185, 129, 0.3);
	}

	.tool-engine-badge.trivy {
		background: rgba(249, 115, 22, 0.15);
		color: #FB923C;
		border-color: rgba(249, 115, 22, 0.3);
	}

	.scan-meta-info {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		font-size: 0.82rem;
	}

	.scan-target {
		color: #F1F5F9;
		font-weight: 500;
	}

	.scan-type-tag {
		background: rgba(255, 255, 255, 0.05);
		color: #94A3B8;
		padding: 2px 8px;
		border-radius: 4px;
		font-size: 0.72rem;
	}

	.scan-time {
		color: #64748B;
	}

	.finding-badge-count {
		background: rgba(255, 255, 255, 0.06);
		color: #CBD5E1;
		font-size: 0.75rem;
		font-weight: 500;
		padding: 4px 12px;
		border-radius: 999px;
	}

	.scan-group-findings {
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
	}

	/* Finding Modular Cards */
	.findings-list {
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
	}

	.finding-card {
		position: relative;
		background: rgba(17, 24, 39, 0.4);
		backdrop-filter: blur(16px);
		border: 1px solid rgba(255, 255, 255, 0.05);
		border-radius: 12px;
		padding: 1.25rem 1.5rem;
		display: flex;
		gap: 1.25rem;
		cursor: pointer;
		overflow: hidden;
		transition: all 0.2s cubic-bezier(0.16, 1, 0.3, 1);
	}

	.finding-card:hover {
		background: rgba(30, 41, 59, 0.5);
		border-color: rgba(255, 255, 255, 0.12);
		transform: translateX(2px);
		box-shadow: 0 8px 24px -4px rgba(0, 0, 0, 0.4);
	}

	.stripe {
		position: absolute;
		left: 0;
		top: 0;
		bottom: 0;
		width: 4px;
	}

	.sev-bg-critical { background: #EF4444; box-shadow: 0 0 10px #EF4444; }
	.sev-bg-high { background: #F97316; box-shadow: 0 0 10px #F97316; }
	.sev-bg-medium { background: #FACC15; box-shadow: 0 0 10px #FACC15; }
	.sev-bg-low { background: #3B82F6; box-shadow: 0 0 10px #3B82F6; }

	.finding-content {
		display: flex;
		flex-direction: column;
		gap: 0.65rem;
		flex: 1;
	}

	.finding-top {
		display: flex;
		align-items: center;
		justify-content: space-between;
	}

	.title-group {
		display: flex;
		align-items: center;
		gap: 0.65rem;
	}

	.sev-pill {
		font-size: 0.7rem;
		font-weight: 500;
		padding: 2px 8px;
		border-radius: 6px;
		letter-spacing: 0.04em;
	}

	.sev-pill.critical { background: rgba(239, 68, 68, 0.15); color: #FCA5A5; border: 1px solid rgba(239, 68, 68, 0.3); }
	.sev-pill.high { background: rgba(249, 115, 22, 0.15); color: #FDBA74; border: 1px solid rgba(249, 115, 22, 0.3); }
	.sev-pill.medium { background: rgba(250, 204, 21, 0.15); color: #FDE047; border: 1px solid rgba(250, 204, 21, 0.3); }
	.sev-pill.low { background: rgba(59, 130, 246, 0.15); color: #93C5FD; border: 1px solid rgba(59, 130, 246, 0.3); }

	.engine-tag {
		background: rgba(255, 255, 255, 0.06);
		color: #94A3B8;
		font-size: 0.7rem;
		padding: 2px 6px;
		border-radius: 4px;
		font-weight: 500;
	}

	.finding-rule {
		font-size: 0.95rem;
		font-weight: 500;
		color: #F1F5F9;
		margin: 0;
	}

	.action-buttons {
		display: flex;
		align-items: center;
		gap: 0.5rem;
	}

	.btn-micro {
		display: inline-flex;
		align-items: center;
		gap: 5px;
		background: rgba(59, 130, 246, 0.12);
		border: 1px solid rgba(59, 130, 246, 0.3);
		color: #93C5FD;
		font-size: 0.75rem;
		font-weight: 450;
		padding: 0.3rem 0.65rem;
		border-radius: 6px;
		cursor: pointer;
		transition: all 0.15s ease;
	}

	.btn-micro:hover {
		background: rgba(59, 130, 246, 0.25);
		color: #ffffff;
	}

	.btn-micro-icon {
		background: rgba(255, 255, 255, 0.04);
		border: 1px solid rgba(255, 255, 255, 0.08);
		color: #94A3B8;
		padding: 0.35rem;
		border-radius: 6px;
		display: flex;
		align-items: center;
		justify-content: center;
		cursor: pointer;
		transition: all 0.15s ease;
	}

	.btn-micro-icon:hover {
		color: #F1F5F9;
		background: rgba(255, 255, 255, 0.08);
	}

	.finding-msg {
		font-size: 0.875rem;
		color: #CBD5E1;
		line-height: 1.45;
		margin: 0;
		display: -webkit-box;
		-webkit-line-clamp: 2;
		line-clamp: 2;
		-webkit-box-orient: vertical;
		overflow: hidden;
	}

	.finding-bottom {
		display: flex;
		align-items: center;
		justify-content: space-between;
		padding-top: 0.25rem;
	}

	.file-tag {
		display: flex;
		align-items: center;
		gap: 6px;
		font-family: var(--font-mono);
		font-size: 0.75rem;
		color: #94A3B8;
	}

	.finding-date {
		font-size: 0.72rem;
		color: #64748B;
	}

	/* Drawer Details */
	.drawer-header {
		display: flex;
		justify-content: space-between;
		align-items: flex-start;
		border-bottom: 1px solid rgba(255, 255, 255, 0.08);
		padding-bottom: 1.5rem;
		margin-bottom: 1.75rem;
	}

	.drawer-title {
		font-size: 1.25rem;
		font-weight: 550;
		color: #F1F5F9;
		margin: 0.5rem 0 0;
		letter-spacing: -0.02em;
	}

	.drawer-body {
		display: flex;
		flex-direction: column;
		gap: 1.5rem;
	}

	.detail-section {
		display: flex;
		flex-direction: column;
		gap: 0.4rem;
	}

	.section-lbl {
		font-size: 0.72rem;
		font-weight: 500;
		color: #64748B;
		letter-spacing: 0.06em;
	}

	.code-box {
		background: rgba(15, 23, 42, 0.7);
		border: 1px solid rgba(255, 255, 255, 0.06);
		padding: 0.75rem 1rem;
		border-radius: 8px;
		font-size: 0.85rem;
		color: #F1F5F9;
	}

	.detail-desc {
		font-size: 0.9rem;
		color: #CBD5E1;
		line-height: 1.6;
		font-weight: 350;
		margin: 0;
	}

	.drawer-actions {
		display: flex;
		gap: 0.75rem;
		margin-top: 1rem;
	}

	.code-box-full {
		background: rgba(15, 23, 42, 0.8);
		border: 1px solid rgba(255, 255, 255, 0.08);
		border-radius: 10px;
		padding: 1.25rem;
		font-family: var(--font-mono);
		font-size: 0.82rem;
		color: #F1F5F9;
		line-height: 1.6;
		overflow-x: auto;
		white-space: pre-wrap;
	}

	.empty-state-box {
		padding: 4rem 2rem;
		text-align: center;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 1rem;
		color: #94A3B8;
		font-size: 0.9rem;
	}

	.error-banner {
		background: rgba(239, 68, 68, 0.1);
		border: 1px solid #EF4444;
		border-radius: 8px;
		padding: 1rem;
		color: #FCA5A5;
		font-size: 0.85rem;
	}
</style>