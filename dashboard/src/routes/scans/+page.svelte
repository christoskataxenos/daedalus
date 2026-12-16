<script lang="ts">
	import { dismiss } from '$lib/interaction';
	import { onMount } from 'svelte';
	import { formatDateTime } from '$lib';

	interface Scan {
		id: number;
		project_path: string;
		scan_type: string;
		tool_name: string;
		status: string;
		findings_count: number;
		critical_count: number;
		high_count: number;
		medium_count: number;
		low_count: number;
		started_at: string;
		completed_at?: string;
		raw_output_path?: string;
	}

	interface Finding {
		id: number;
		rule_id: string;
		severity: string;
		file_path: string;
		line_start: number;
		line_end: number;
		message: string;
	}

	let scans = $state<Scan[]>([]);
	let loading = $state(true);
	let error = $state<string | null>(null);

	// Detailed Modal / Drawer State
	let selectedScan = $state<Scan | null>(null);
	let scanFindings = $state<Finding[]>([]);
	let rawOutput = $state<string | null>(null);
	let detailsLoading = $state(false);
	let activeTab = $state<'findings' | 'raw'>('findings');

	async function fetchScans() {
		try {
			loading = true;
			const res = await fetch('/api/v1/scans');
			if (!res.ok) throw new Error('Failed to fetch scan history');
			scans = await res.json();
		} catch (err) {
			error = err instanceof Error ? err.message : 'Unknown error';
		} finally {
			loading = false;
		}
	}

	async function viewScanDetails(scan: Scan) {
		selectedScan = scan;
		detailsLoading = true;
		scanFindings = [];
		rawOutput = null;
		activeTab = 'findings';

		try {
			const res = await fetch(`/api/v1/scans/details?id=${scan.id}`);
			if (!res.ok) throw new Error('Failed to load scan details');
			const data = await res.json();
			scanFindings = data.findings || [];
			rawOutput = data.raw_output || '';
		} catch (err) {
			console.error(err);
		} finally {
			detailsLoading = false;
		}
	}

	function closeDetails() {
		selectedScan = null;
	}

	// 1-Click Export Functions
	function exportJSON() {
		if (!selectedScan) return;
		const exportData = {
			scan_metadata: selectedScan,
			findings_count: scanFindings.length,
			findings: scanFindings,
			raw_tool_output: rawOutput
		};
		const blob = new Blob([JSON.stringify(exportData, null, 2)], { type: 'application/json' });
		const url = URL.createObjectURL(blob);
		const a = document.createElement('a');
		a.href = url;
		a.download = `dikastis-scan-${selectedScan.id}-${selectedScan.tool_name}.json`;
		a.click();
		URL.revokeObjectURL(url);
	}

	function exportMarkdown() {
		if (!selectedScan) return;
		let md = `# ⚖️ Dikastis Security Audit Report\n\n`;
		md += `**Scan ID:** #${selectedScan.id}\n`;
		md += `**Tool:** ${selectedScan.tool_name.toUpperCase()} (${selectedScan.scan_type.toUpperCase()})\n`;
		md += `**Target:** \`${selectedScan.project_path}\`\n`;
		md += `**Status:** ${selectedScan.status.toUpperCase()}\n`;
		md += `**Executed At:** ${formatDateTime(selectedScan.started_at)}\n\n`;
		md += `## Severity Breakdown\n`;
		md += `- **Critical:** ${selectedScan.critical_count}\n`;
		md += `- **High:** ${selectedScan.high_count}\n`;
		md += `- **Medium:** ${selectedScan.medium_count}\n`;
		md += `- **Low:** ${selectedScan.low_count}\n`;
		md += `- **Total Findings:** ${scanFindings.length}\n\n`;
		
		md += `## Discovered Violations & Findings\n\n`;
		if (scanFindings.length === 0) {
			md += `*No vulnerabilities or security violations detected. Clean exit code.*\n\n`;
		} else {
			scanFindings.forEach((f, idx) => {
				md += `### ${idx + 1}. [${f.severity.toUpperCase()}] \`${f.rule_id}\`\n`;
				if (f.file_path) {
					md += `- **Location:** \`${f.file_path}:${f.line_start || 1}\`\n`;
				}
				md += `- **Details:** ${f.message}\n\n`;
			});
		}

		const blob = new Blob([md], { type: 'text/markdown' });
		const url = URL.createObjectURL(blob);
		const a = document.createElement('a');
		a.href = url;
		a.download = `dikastis-audit-${selectedScan.id}-${selectedScan.tool_name}.md`;
		a.click();
		URL.revokeObjectURL(url);
	}

	onMount(() => {
		fetchScans();
	});
</script>

<div class="scans-page">
	<div class="page-header">
		<div>
			<h1>Audit Log & Scan History</h1>
			<p class="subtitle">Complete technical telemetry logs with full 1-Click JSON and Markdown audit exports</p>
		</div>
		<div class="header-actions">
			<button class="btn btn-secondary" onclick={fetchScans}>
				<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
					<path d="M23 4v6h-6"></path>
					<path d="M1 20v-6h6"></path>
					<path d="M3.51 9a9 9 0 0 1 14.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0 0 20.49 15"></path>
				</svg>
				Refresh History
			</button>
		</div>
	</div>

	{#if loading}
		<div class="loading-state">
			<div class="spinner"></div>
			<p>Retrieving audit history from SQLite vault...</p>
		</div>
	{:else if error}
		<div class="error-state">
			<p>{error}</p>
			<button class="btn btn-sm" onclick={fetchScans}>Retry</button>
		</div>
	{:else if !scans || scans.length === 0}
		<div class="empty-state">
			<div class="empty-icon">🛡️</div>
			<h3>No Audit History Recorded Yet</h3>
			<p>Run your first scan via the Overview page or CLI (<code>./dikastis scan</code>) to view results here.</p>
		</div>
	{:else}
		<div class="table-container">
			<table class="data-table">
				<thead>
					<tr>
						<th>ID</th>
						<th>Tool / Type</th>
						<th>Target Path</th>
						<th>Verdict</th>
						<th>Total Findings</th>
						<th>Critical</th>
						<th>High</th>
						<th>Med / Low</th>
						<th>Executed At</th>
						<th>Action</th>
					</tr>
				</thead>
				<tbody>
					{#each scans as s}
						<tr class="clickable-row" onclick={() => viewScanDetails(s)}>
							<td class="mono">#{s.id}</td>
							<td>
								<span class="badge tool-badge">{s.tool_name}</span>
								<span class="type-text">{s.scan_type.toUpperCase()}</span>
							</td>
							<td class="mono target-path">{s.project_path}</td>
							<td>
								<span class="status-badge {s.status === 'passed' ? 'pass' : 'fail'}">
									{s.status.toUpperCase()}
								</span>
							</td>
							<td>
								<b class="total-findings {s.findings_count > 0 ? 'threat' : 'clean'}">
									{s.findings_count}
								</b>
							</td>
							<td><span class="sev-count crit">{s.critical_count}</span></td>
							<td><span class="sev-count high">{s.high_count}</span></td>
							<td><span class="sev-count med">{s.medium_count}</span> / <span class="sev-count low">{s.low_count}</span></td>
							<td class="time-cell">{formatDateTime(s.started_at)}</td>
							<td>
								<button class="btn btn-xs btn-inspect" onclick={(e) => { e.stopPropagation(); viewScanDetails(s); }}>
									🔍 Inspect & Export
								</button>
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{/if}

	<!-- DETAILED AUDIT INSPECTOR MODAL / DRAWER -->
	{#if selectedScan}
		<div class="modal-overlay" use:dismiss={closeDetails}>
			<div class="modal-card">
				<div class="modal-header">
					<div>
						<h2>🔍 Scan Audit Report: #{selectedScan.id} ({selectedScan.tool_name.toUpperCase()})</h2>
						<p class="modal-sub">Target: <code>{selectedScan.project_path}</code> • Executed: {formatDateTime(selectedScan.started_at)}</p>
					</div>
					<div class="header-right-btns">
						<!-- EXPORT BUTTONS -->
						<button class="btn btn-export json" onclick={exportJSON} title="Download pure JSON Report">
							💾 Export JSON
						</button>
						<button class="btn btn-export md" onclick={exportMarkdown} title="Download Markdown Audit Report">
							📄 Export MD Report
						</button>
						<button class="btn-close" onclick={closeDetails}>✕</button>
					</div>
				</div>

				<div class="modal-tabs">
					<button class="tab-btn {activeTab === 'findings' ? 'active' : ''}" onclick={() => activeTab = 'findings'}>
						Violations & Findings ({scanFindings.length})
					</button>
					<button class="tab-btn {activeTab === 'raw' ? 'active' : ''}" onclick={() => activeTab = 'raw'}>
						Raw Tool Output & Logs
					</button>
				</div>

				<div class="modal-body">
					{#if detailsLoading}
						<div class="loading-state">
							<div class="spinner"></div>
							<p>Loading full report details and raw payloads...</p>
						</div>
					{:else if activeTab === 'findings'}
						{#if scanFindings.length === 0}
							<div class="clean-box">
								<span class="clean-icon">🎉</span>
								<div>
									<strong>Clean Audit — No Vulnerabilities Found</strong>
									<p>The scanner completed with exit code 0 and detected zero rule violations or security threats.</p>
								</div>
							</div>
						{:else}
							<div class="findings-list">
								{#each scanFindings as f}
									<div class="finding-item">
										<div class="finding-top">
											<span class="badge sev-{f.severity.toLowerCase()}">{f.severity.toUpperCase()}</span>
											<code class="rule-name">{f.rule_id}</code>
											{#if f.file_path}
												<span class="loc">📍 {f.file_path}:{f.line_start || 1}</span>
											{/if}
										</div>
										<p class="finding-msg">{f.message}</p>
									</div>
								{/each}
							</div>
						{/if}
					{:else}
						<div class="raw-output-box">
							<pre><code>{rawOutput || 'No raw output file saved for this scan.'}</code></pre>
						</div>
					{/if}
				</div>
			</div>
		</div>
	{/if}
</div>

<style>
	.scans-page { padding: 24px; max-width: 1600px; margin: 0 auto; }
	.page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 24px; }
	.page-header h1 { margin: 0 0 4px; font-size: 20px; font-weight: 800; color: #ffffff; letter-spacing: 0.5px; }
	.subtitle { margin: 0; color: #8b9bb4; font-size: 13px; }
	
	.btn { display: inline-flex; align-items: center; gap: 8px; padding: 8px 14px; border-radius: 6px; font-weight: 600; font-size: 12px; cursor: pointer; border: none; transition: all 0.15s ease; }
	.btn-secondary { background: #141c2e; border: 1px solid #1c2638; color: #00e5ff; }
	.btn-secondary:hover { background: #1c2638; border-color: #00e5ff; }
	.btn-xs { padding: 4px 10px; font-size: 11px; border-radius: 4px; }
	.btn-inspect { background: rgba(0, 229, 255, 0.12); border: 1px solid #00e5ff; color: #00e5ff; font-weight: 700; }
	.btn-inspect:hover { background: #00e5ff; color: #090d16; }

	.btn-export { font-size: 11px; font-weight: 700; padding: 6px 12px; border-radius: 4px; }
	.btn-export.json { background: rgba(0, 255, 157, 0.15); border: 1px solid #00ff9d; color: #00ff9d; }
	.btn-export.json:hover { background: #00ff9d; color: #090d16; }
	.btn-export.md { background: rgba(0, 229, 255, 0.15); border: 1px solid #00e5ff; color: #00e5ff; }
	.btn-export.md:hover { background: #00e5ff; color: #090d16; }

	.table-container { background: #0d121f; border: 1px solid #1c2638; border-radius: 8px; overflow: hidden; }
	.data-table { width: 100%; border-collapse: collapse; text-align: left; }
	.data-table th, .data-table td { padding: 12px 16px; border-bottom: 1px solid #1c2638; font-size: 13px; }
	.data-table th { background: #090d16; font-size: 11px; text-transform: uppercase; color: #62728d; letter-spacing: 0.5px; font-weight: 800; }
	.clickable-row { cursor: pointer; transition: background 0.15s ease; }
	.clickable-row:hover { background: #141c2e; }
	.mono { font-family: monospace; font-size: 13px; color: #8b9bb4; }
	.target-path { color: #d1d7e0; max-width: 280px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
	.tool-badge { background: #141c2e; color: #00e5ff; border: 1px solid #1c2638; padding: 3px 8px; border-radius: 4px; font-size: 11px; font-weight: 700; margin-right: 6px; }
	.type-text { font-size: 10px; color: #62728d; font-family: monospace; }
	
	.status-badge { padding: 3px 8px; border-radius: 4px; font-size: 10px; font-weight: 800; font-family: monospace; }
	.status-badge.pass { background: rgba(0, 255, 157, 0.15); color: #00ff9d; }
	.status-badge.fail { background: rgba(255, 0, 85, 0.15); color: #ff0055; }
	
	.total-findings { font-family: monospace; font-size: 13px; }
	.total-findings.threat { color: #ff0055; }
	.total-findings.clean { color: #00ff9d; }

	.sev-count { font-weight: 700; padding: 2px 6px; border-radius: 4px; font-family: monospace; font-size: 12px; }
	.sev-count.crit { color: #ff0055; background: rgba(255, 0, 85, 0.1); }
	.sev-count.high { color: #fab387; background: rgba(250, 179, 135, 0.1); }
	.sev-count.med { color: #ffb800; }
	.sev-count.low { color: #8b9bb4; }
	
	.empty-state { text-align: center; padding: 60px 20px; background: #0d121f; border-radius: 8px; border: 1px dashed #1c2638; }
	.empty-icon { font-size: 48px; margin-bottom: 16px; }

	/* MODAL / DRAWER */
	.modal-overlay { position: fixed; inset: 0; background: rgba(0, 0, 0, 0.8); backdrop-filter: blur(4px); display: flex; align-items: center; justify-content: center; z-index: 1000; padding: 20px; }
	.modal-card { background: #0d121f; border: 1px solid #00e5ff; border-radius: 10px; width: 100%; max-width: 1000px; max-height: 88vh; display: flex; flex-direction: column; box-shadow: 0 0 32px rgba(0, 229, 255, 0.2); }
	.modal-header { padding: 18px 24px; border-bottom: 1px solid #1c2638; display: flex; justify-content: space-between; align-items: center; }
	.modal-header h2 { margin: 0 0 4px; font-size: 16px; font-weight: 800; color: #ffffff; }
	.modal-sub { margin: 0; font-size: 12px; color: #8b9bb4; }
	.header-right-btns { display: flex; align-items: center; gap: 10px; }
	.btn-close { background: none; border: none; color: #8b9bb4; font-size: 20px; cursor: pointer; padding: 4px 8px; }
	.btn-close:hover { color: #ff0055; }
	
	.modal-tabs { display: flex; gap: 10px; padding: 10px 24px; background: #090d16; border-bottom: 1px solid #1c2638; }
	.tab-btn { background: none; border: none; padding: 6px 12px; border-radius: 4px; font-size: 12px; color: #8b9bb4; font-weight: 700; cursor: pointer; }
	.tab-btn.active { background: #141c2e; color: #00e5ff; border: 1px solid #1c2638; }
	.modal-body { padding: 20px 24px; overflow-y: auto; flex: 1; }
	
	.clean-box { display: flex; gap: 16px; align-items: center; background: rgba(0, 255, 157, 0.08); border: 1px solid #00ff9d; border-radius: 6px; padding: 16px; }
	.clean-icon { font-size: 28px; }
	.clean-box strong { color: #00ff9d; font-size: 14px; display: block; margin-bottom: 4px; }
	.clean-box p { margin: 0; font-size: 12px; color: #d1d7e0; }
	
	.findings-list { display: flex; flex-direction: column; gap: 10px; }
	.finding-item { background: #141c2e; border: 1px solid #1c2638; border-radius: 6px; padding: 12px 16px; }
	.finding-top { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; margin-bottom: 6px; }
	.rule-name { font-family: monospace; color: #00e5ff; font-size: 12px; }
	.loc { font-size: 11px; color: #62728d; font-family: monospace; }
	.finding-msg { margin: 0; color: #d1d7e0; font-size: 12px; line-height: 1.4; }
	
	.raw-output-box pre { background: #090d16; padding: 16px; border-radius: 6px; overflow-x: auto; font-family: "JetBrains Mono", monospace; font-size: 12px; color: #8b9bb4; margin: 0; border: 1px solid #1c2638; max-height: 50vh; }
	
	.badge { padding: 2px 6px; border-radius: 4px; font-size: 10px; font-weight: 800; font-family: monospace; }
	.badge.sev-critical { background: #ff0055; color: #ffffff; }
	.badge.sev-high { background: #fab387; color: #090d16; }
	.badge.sev-medium { background: #ffb800; color: #090d16; }
	.badge.sev-low { background: #00ff9d; color: #090d16; }
</style>
