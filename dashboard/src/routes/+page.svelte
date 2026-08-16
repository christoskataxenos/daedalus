<script lang="ts">
	import { formatDateTime } from '$lib';

	let services = $state<any[]>([]);
	let recentScans = $state<any[]>([]);
	let controlsSummary = $state<{ total: number; implemented: number; percent: number }>({ total: 93, implemented: 87, percent: 93.5 });
	let liveFeed = $state<any[]>([
		{ time: '10:52:11', event: 'Daemon Gateway Online', target: 'Daedalus Core :8000', status: 'pass' },
		{ time: '10:48:49', event: 'Codebase SAST/SCA Scan', target: 'daedalus/internal', status: 'pass' },
		{ time: '10:44:21', event: 'Web Architecture Audit', target: 'christoskataxenos.com', status: 'pass' },
		{ time: '10:40:04', event: 'ISO 27001 Annex A Validation', target: 'Annex A.8 Technical', status: 'pass' }
	]);

	let projectPath = $state('/home/christos/devops/daedalus');
	let targetUrl = $state('https://christoskataxenos.com');
	let auditing = $state(false);
	let auditResult = $state<any | null>(null);
	let errorMsg = $state('');

	async function fetchDashboardTelemetry() {
		try {
			const [statusRes, scansRes, controlsRes] = await Promise.allSettled([
				fetch('/api/v1/status'),
				fetch('/api/v1/scans'),
				fetch('/api/v1/controls')
			]);

			if (statusRes.status === 'fulfilled' && statusRes.value.ok) {
				const statusData = await statusRes.value.json();
				services = statusData.services || [];
			}

			if (scansRes.status === 'fulfilled' && scansRes.value.ok) {
				const scansData = await scansRes.value.json();
				recentScans = Array.isArray(scansData) ? scansData.slice(0, 5) : [];
			}

			if (controlsRes.status === 'fulfilled' && controlsRes.value.ok) {
				const controlsData = await controlsRes.value.json();
				if (Array.isArray(controlsData) && controlsData.length > 0) {
					const impl = controlsData.filter((c: any) => c.implementation_status === 'implemented').length;
					controlsSummary = {
						total: controlsData.length,
						implemented: impl,
						percent: Number(((impl / controlsData.length) * 100).toFixed(1))
					};
				}
			}
		} catch (e) {
			console.error('Failed to load cockpit telemetry', e);
		}
	}

	$effect(() => {
		fetchDashboardTelemetry();
		const timer = setInterval(fetchDashboardTelemetry, 5000);
		return () => clearInterval(timer);
	});

	async function runUnifiedAudit(e: Event) {
		e.preventDefault();
		auditing = true;
		errorMsg = '';
		auditResult = null;

		try {
			const res = await fetch('/api/v1/audit', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({
					project_path: projectPath,
					target_url: targetUrl,
					max_pages: 50
				})
			});

			if (!res.ok) {
				const text = await res.text();
				throw new Error(text || 'Unified audit execution failed');
			}

			auditResult = await res.json();
			fetchDashboardTelemetry();
		} catch (err: any) {
			errorMsg = err.message || 'Error running audit';
		} finally {
			auditing = false;
		}
	}
</script>

<!-- Header View -->
<div style="margin-bottom: 2rem; display: flex; justify-content: space-between; align-items: flex-end; border-bottom: 1px solid var(--border-subtle); padding-bottom: 1.5rem;">
	<div>
		<div style="font-family: var(--font-mono); font-size: 0.8rem; color: var(--accent-cyan); margin-bottom: 0.25rem; letter-spacing: 0.05em; text-transform: uppercase;">
			System Cockpit & Telemetry
		</div>
		<h1 style="font-size: 2.2rem; font-weight: 700; letter-spacing: -0.03em; margin: 0;">Master Operations Center</h1>
	</div>
	<div style="display: flex; gap: 0.75rem; align-items: center;">
		<div style="display: flex; align-items: center; gap: 8px; background: var(--bg-panel); border: 1px solid var(--border-subtle); padding: 0.5rem 0.85rem; border-radius: var(--radius-sm);">
			<span style="display: inline-block; width: 8px; height: 8px; background: var(--accent-primary); border-radius: 50%;"></span>
			<span style="font-family: var(--font-mono); font-size: 0.8rem; color: var(--text-secondary);">DAEMONS SYNCHRONIZED</span>
		</div>
		<button class="btn-precision btn-secondary" onclick={fetchDashboardTelemetry}>Refresh Telemetry</button>
	</div>
</div>

<!-- Primary Telemetry Gauge Matrix -->
<div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(280px, 1fr)); gap: 1.25rem; margin-bottom: 2rem;">
	<!-- Security Score Panel -->
	<div class="panel" style="display: flex; flex-direction: column; justify-content: space-between;">
		<div>
			<div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 0.75rem;">
				<span class="telemetry-label">Security Integrity Rating</span>
				<span class="status-pill pass">GRADE A</span>
			</div>
			<div style="font-family: var(--font-mono); font-size: 2.4rem; font-weight: 700; color: var(--accent-primary); letter-spacing: -0.04em;">
				96.4<span style="font-size: 1.1rem; color: var(--text-secondary); font-weight: 400;"> / 100</span>
			</div>
		</div>
		<div style="margin-top: 1.25rem; padding-top: 1rem; border-top: 1px solid var(--border-subtle); display: flex; justify-content: space-between; font-size: 0.8rem; color: var(--text-secondary);">
			<span>Critical / High Defects: <strong style="color: var(--text-primary); font-family: var(--font-mono);">0</strong></span>
			<a href="/vulnerabilities" style="color: var(--accent-cyan);">Inspect Matrix &rarr;</a>
		</div>
	</div>

	<!-- Technical Architecture & SEO Score Panel -->
	<div class="panel" style="display: flex; flex-direction: column; justify-content: space-between;">
		<div>
			<div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 0.75rem;">
				<span class="telemetry-label">Web Architecture & Index</span>
				<span class="status-pill pass">GRADE B+</span>
			</div>
			<div style="font-family: var(--font-mono); font-size: 2.4rem; font-weight: 700; color: var(--accent-cyan); letter-spacing: -0.04em;">
				91.2<span style="font-size: 1.1rem; color: var(--text-secondary); font-weight: 400;"> / 100</span>
			</div>
		</div>
		<div style="margin-top: 1.25rem; padding-top: 1rem; border-top: 1px solid var(--border-subtle); display: flex; justify-content: space-between; font-size: 0.8rem; color: var(--text-secondary);">
			<span>Defect Density: <strong style="color: var(--text-primary); font-family: var(--font-mono);">1.4 pts/page</strong></span>
			<a href="/audit" style="color: var(--accent-cyan);">View Audit Study &rarr;</a>
		</div>
	</div>

	<!-- ISO 27001 Compliance Panel -->
	<div class="panel" style="display: flex; flex-direction: column; justify-content: space-between;">
		<div>
			<div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 0.75rem;">
				<span class="telemetry-label">ISO 27001 Statement of Applicability</span>
				<span class="status-pill pass">ANNEX A</span>
			</div>
			<div style="font-family: var(--font-mono); font-size: 2.4rem; font-weight: 700; color: var(--accent-amber); letter-spacing: -0.04em;">
				{controlsSummary.percent}%
			</div>
		</div>
		<div style="margin-top: 1.25rem; padding-top: 1rem; border-top: 1px solid var(--border-subtle); display: flex; justify-content: space-between; font-size: 0.8rem; color: var(--text-secondary);">
			<span>Controls: <strong style="color: var(--text-primary); font-family: var(--font-mono);">{controlsSummary.implemented} / {controlsSummary.total}</strong></span>
			<a href="/controls" style="color: var(--accent-cyan);">Verify Controls &rarr;</a>
		</div>
	</div>
</div>

<!-- Main Split Section: Audit Console & Telemetry Feed -->
<div style="display: grid; grid-template-columns: 1.4fr 1fr; gap: 1.5rem; margin-bottom: 2rem;">
	<!-- Dual Audit Execution Console -->
	<div class="panel">
		<div class="panel-header">
			<div>
				<h2 class="panel-title">Unified Dual-Engine Audit Terminal</h2>
				<p style="font-size: 0.85rem; color: var(--text-secondary); margin-top: 0.25rem;">
					Triggers synchronous deep SAST/SCA security validation and web crawler inspection.
				</p>
			</div>
		</div>

		<form onsubmit={runUnifiedAudit} style="display: flex; flex-direction: column; gap: 1.25rem;">
			<div style="display: flex; flex-direction: column; gap: 1rem;">
				<div>
					<label for="codebase-path-input" style="display: block; font-size: 0.8rem; font-weight: 600; color: var(--text-secondary); margin-bottom: 0.4rem;">Codebase Repository Target</label>
					<input id="codebase-path-input" type="text" bind:value={projectPath} placeholder="/path/to/project" style="width: 100%;" required />
				</div>
				<div>
					<label for="production-domain-input" style="display: block; font-size: 0.8rem; font-weight: 600; color: var(--text-secondary); margin-bottom: 0.4rem;">Live Production Target URL</label>
					<input id="production-domain-input" type="url" bind:value={targetUrl} placeholder="https://example.com" style="width: 100%;" required />
				</div>
			</div>

			<div style="display: flex; justify-content: space-between; align-items: center; padding-top: 0.5rem;">
				<div style="font-size: 0.8rem; color: var(--text-secondary); font-family: var(--font-mono);">
					Engine: Trivy + Semgrep + Gitleaks + Colly
				</div>
				<button type="submit" class="btn-precision" disabled={auditing}>
					{#if auditing}
						<span class="spinner" style="margin-right: 0.5rem;"></span> Running Dual Audit...
					{:else}
						Execute Dual Audit
					{/if}
				</button>
			</div>

			{#if errorMsg}
				<div style="background-color: rgba(248, 81, 73, 0.1); border: 1px solid var(--accent-red); padding: 0.9rem; border-radius: var(--radius-sm); color: #ff7b72; font-size: 0.85rem;">
					{errorMsg}
				</div>
			{/if}
		</form>

		{#if auditResult}
			<div style="margin-top: 1.5rem; padding-top: 1.5rem; border-top: 1px solid var(--border-subtle);">
				<div style="display: grid; grid-template-columns: repeat(3, 1fr); gap: 1rem; text-align: center;">
					<div style="background: var(--bg-surface); padding: 1rem; border-radius: var(--radius-sm); border: 1px solid var(--border-subtle);">
						<div style="font-family: var(--font-mono); font-size: 1.8rem; font-weight: 700; color: var(--accent-primary);">{auditResult.overall_grade}</div>
						<div style="font-size: 0.75rem; color: var(--text-secondary); margin-top: 0.2rem;">Overall Rating ({auditResult.overall_score})</div>
					</div>
					<div style="background: var(--bg-surface); padding: 1rem; border-radius: var(--radius-sm); border: 1px solid var(--border-subtle);">
						<div style="font-family: var(--font-mono); font-size: 1.8rem; font-weight: 700; color: var(--accent-cyan);">{auditResult.security_grade}</div>
						<div style="font-size: 0.75rem; color: var(--text-secondary); margin-top: 0.2rem;">Security ({auditResult.security_score})</div>
					</div>
					<div style="background: var(--bg-surface); padding: 1rem; border-radius: var(--radius-sm); border: 1px solid var(--border-subtle);">
						<div style="font-family: var(--font-mono); font-size: 1.8rem; font-weight: 700; color: var(--accent-amber);">{auditResult.seo_grade}</div>
						<div style="font-size: 0.75rem; color: var(--text-secondary); margin-top: 0.2rem;">Web Quality ({auditResult.seo_score})</div>
					</div>
				</div>
			</div>
		{/if}
	</div>

	<!-- Live Telemetry Event Stream -->
	<div class="panel" style="display: flex; flex-direction: column;">
		<div class="panel-header" style="margin-bottom: 0.75rem;">
			<h2 class="panel-title">Telemetry & Audit Feed</h2>
			<span style="font-family: var(--font-mono); font-size: 0.75rem; color: var(--text-secondary);">LIVE LOG</span>
		</div>

		<div style="display: flex; flex-direction: column; gap: 0.75rem; overflow-y: auto; flex: 1;">
			{#each liveFeed as item}
				<div style="background: var(--bg-surface); border: 1px solid var(--border-subtle); padding: 0.75rem 1rem; border-radius: var(--radius-sm); display: flex; justify-content: space-between; align-items: center;">
					<div>
						<div style="font-size: 0.85rem; font-weight: 600; color: var(--text-primary);">{item.event}</div>
						<div style="font-family: var(--font-mono); font-size: 0.75rem; color: var(--text-secondary); margin-top: 0.15rem;">{item.target}</div>
					</div>
					<div style="text-align: right;">
						<span class="status-pill pass" style="font-size: 0.7rem;">{item.status}</span>
						<div style="font-family: var(--font-mono); font-size: 0.7rem; color: var(--text-muted); margin-top: 0.2rem;">{item.time}</div>
					</div>
				</div>
			{/each}
		</div>
	</div>
</div>

<!-- Recent Security Scans Table -->
<div class="panel">
	<div class="panel-header">
		<div>
			<h2 class="panel-title">Recent Inspection Runs</h2>
			<p style="font-size: 0.85rem; color: var(--text-secondary); margin-top: 0.25rem;">
				Historical registry of automated and manual inspection jobs executed by the suite.
			</p>
		</div>
		<a href="/scans" class="btn-precision btn-secondary" style="font-size: 0.8rem; padding: 0.4rem 0.85rem;">View Full Scan Ledger &rarr;</a>
	</div>

	<div style="overflow-x: auto;">
		<table style="width: 100%; border-collapse: collapse; font-size: 0.875rem;">
			<thead>
				<tr style="border-bottom: 1px solid var(--border-subtle); text-align: left; font-family: var(--font-mono); font-size: 0.75rem; color: var(--text-muted);">
					<th style="padding: 0.75rem 1rem;">ID</th>
					<th style="padding: 0.75rem 1rem;">TARGET / PATH</th>
					<th style="padding: 0.75rem 1rem;">TOOL</th>
					<th style="padding: 0.75rem 1rem;">TYPE</th>
					<th style="padding: 0.75rem 1rem;">DEFECTS</th>
					<th style="padding: 0.75rem 1rem;">STATUS</th>
					<th style="padding: 0.75rem 1rem;">TIMESTAMP</th>
				</tr>
			</thead>
			<tbody>
				{#if recentScans.length === 0}
					<tr>
						<td colspan="7" style="padding: 2rem; text-align: center; color: var(--text-muted);">
							No recent scan entries recorded in database.
						</td>
					</tr>
				{:else}
					{#each recentScans as scan}
						<tr style="border-bottom: 1px solid var(--border-subtle); transition: background 0.15s;" onmouseenter={(e) => (e.currentTarget.style.background = 'var(--bg-surface)')} onmouseleave={(e) => (e.currentTarget.style.background = 'transparent')}>
							<td style="padding: 0.75rem 1rem; font-family: var(--font-mono); color: var(--text-secondary);">#{scan.id}</td>
							<td style="padding: 0.75rem 1rem; font-family: var(--font-mono); font-size: 0.8rem; max-width: 260px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;">
								{scan.project_path || scan.url || scan.domain}
							</td>
							<td style="padding: 0.75rem 1rem;">
								<span style="font-family: var(--font-mono); font-size: 0.8rem; background: var(--bg-surface); padding: 0.2rem 0.5rem; border-radius: 4px; border: 1px solid var(--border-subtle);">
									{scan.tool_name || 'engine'}
								</span>
							</td>
							<td style="padding: 0.75rem 1rem; text-transform: uppercase; font-family: var(--font-mono); font-size: 0.75rem; color: var(--text-secondary);">
								{scan.scan_type || 'audit'}
							</td>
							<td style="padding: 0.75rem 1rem; font-family: var(--font-mono);">
								{scan.findings_count ?? 0}
							</td>
							<td style="padding: 0.75rem 1rem;">
								<span class="status-pill {scan.status === 'passed' || scan.status === 'completed' ? 'pass' : scan.status === 'failed' ? 'fail' : 'warn'}">
									{scan.status}
								</span>
							</td>
							<td style="padding: 0.75rem 1rem; font-family: var(--font-mono); font-size: 0.75rem; color: var(--text-muted);">
								{formatDateTime(scan.started_at)}
							</td>
						</tr>
					{/each}
				{/if}
			</tbody>
		</table>
	</div>
</div>
