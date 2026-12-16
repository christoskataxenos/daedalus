<script lang="ts">
	import { activate, dismiss } from '$lib/interaction';
	import { formatDateTime } from '$lib';

	// Target Mode Selection
	let targetType = $state<'local' | 'github' | 'live'>('local');

	// Target Inputs - use sensible defaults that work for any user
	let localPath = $state(import.meta.env.VITE_DEFAULT_LOCAL_PATH || '');
	let githubUrl = $state(import.meta.env.VITE_DEFAULT_GITHUB_URL || '');
	let liveUrl = $state(import.meta.env.VITE_DEFAULT_LIVE_URL || '');

	// Scan options
	let selectedScanners = $state<string[]>(['trivy', 'semgrep', 'gitleaks', 'checkov']);
	let maxPages = $state(50);
	let renderJS = $state(false);

	// Execution & Results State
	let executing = $state(false);
	let scanResults = $state<any | null>(null);
	let liveAuditResult = $state<any | null>(null);
	let errorMsg = $state('');
	let successMsg = $state('');

	// Slide-over drawer state for detailed findings
	let activeDetailFinding = $state<any | null>(null);

	// GUI Folder Browser State - use current working directory as default
	let showBrowser = $state(false);
	let browserCurrentPath = $state('');
	let browserItems = $state<{ name: string; path: string; is_dir: boolean }[]>([]);
	let browserBookmarks = $state<{ name: string; path: string }[]>([]);
	let browserLoading = $state(false);
	let manualInputPath = $state('');

	// Initialize browser path to current working directory
	$effect(() => {
		if (!browserCurrentPath) {
			// Default to a reasonable starting point - try to use project root
			browserCurrentPath = '/';
		}
	});

	function toggleScanner(name: string) {
		if (selectedScanners.includes(name)) {
			selectedScanners = selectedScanners.filter(s => s !== name);
		} else {
			selectedScanners = [...selectedScanners, name];
		}
	}

	async function openFolderBrowser() {
		showBrowser = true;
		await navigateFolder(localPath || '/');
	}

	async function navigateFolder(path: string) {
		browserLoading = true;
		try {
			const res = await fetch(`/api/v1/fs/browse?path=${encodeURIComponent(path)}`);
			if (res.ok) {
				const data = await res.json();
				browserCurrentPath = data.current_path;
				manualInputPath = data.current_path;
				browserItems = data.items || [];
				browserBookmarks = data.bookmarks || [];
			}
		} catch (e) {
			console.error(e);
		} finally {
			browserLoading = false;
		}
	}

	function selectFolder(path: string) {
		localPath = path;
		showBrowser = false;
	}

	async function launchTargetScan() {
		executing = true;
		errorMsg = '';
		successMsg = '';
		scanResults = null;
		liveAuditResult = null;

		try {
			if (targetType === 'local' || targetType === 'github') {
				const target = targetType === 'local' ? localPath : githubUrl;
				const res = await fetch('/api/v1/scans/run', {
					method: 'POST',
					headers: { 'Content-Type': 'application/json' },
					body: JSON.stringify({
						project_path: target,
						scanners: selectedScanners
					})
				});
				if (!res.ok) throw new Error('Codebase security scan failed');
				const data = await res.json();
				scanResults = data.results || [];
				
				let totalFindings = 0;
				if (data.status !== 'completed' || !scanResults.length || scanResults.length !== selectedScanners.length) throw new Error('Incomplete audit');
			for (const r of scanResults) {
					const list = r.findings || r.Findings || [];
					totalFindings += list.length;
				}
				successMsg = `Scan finished across ${selectedScanners.length} engines. Identified ${totalFindings} findings.`;
			} else if (targetType === 'live') {
				const [seoStartRes, dastRes] = await Promise.all([
					fetch('/api/v1/scan', {
						method: 'POST',
						headers: { 'Content-Type': 'application/json' },
						body: JSON.stringify({ url: liveUrl, max_pages: maxPages, render_js: renderJS })
					}),
					fetch('/api/v1/webaudit/scan', {
						method: 'POST',
						headers: { 'Content-Type': 'application/json' },
						body: JSON.stringify({ target_url: liveUrl })
					})
				]);

				const dastData = dastRes.ok ? await dastRes.json() : null;
				let seoData = null;

				if (seoStartRes.ok) {
					const startJson = await seoStartRes.json();
					const scanId = startJson.id;
					if (scanId) {
						for (let i = 0; i < 30; i++) {
							await new Promise(r => setTimeout(r, 1000));
							const pollRes = await fetch(`/api/v1/scan/${scanId}`);
							if (pollRes.ok) {
								const detail = await pollRes.json();
								if (detail.scan && detail.scan.status !== 'running') {
									seoData = detail.scan;
									break;
								}
							}
						}
					}
				}

				if (!dastData || seoData?.status !== 'completed') {
				throw new Error('Live analysis incomplete. Check the scan history.');
			}
			liveAuditResult = {
					seo: seoData,
					dast: dastData
				};
				successMsg = `Live analysis completed for ${liveUrl}.`;
			}
		} catch (err: any) {
			errorMsg = err.message || 'Inspection failed';
		} finally {
			executing = false;
		}
	}

	function getScoreColor(score: number): string {
		if (score >= 90) return 'var(--accent-emerald)';
		if (score >= 75) return 'var(--accent-sky)';
		if (score >= 60) return 'var(--accent-amber)';
		return 'var(--accent-rose)';
	}
</script>

<div style="display: flex; flex-direction: column; gap: 3rem;">
	<!-- Product Storytelling Header -->
	<header style="display: flex; flex-direction: column; gap: 0.4rem;">
		<div style="font-size: 0.8rem; color: #60A5FA; font-weight: 400; letter-spacing: 0.05em;">UNIFIED AUDITING SUITE</div>
		<h1 style="font-size: 2.5rem; font-weight: 450; letter-spacing: -0.04em; color: var(--text-bright); margin: 0;">System Cockpit</h1>
		<p style="font-size: 1rem; color: var(--text-muted); font-weight: 300; margin: 0; max-width: 580px;">
			Target codebase security, regulatory ISO controls, and live web telemetry in one continuous workspace.
		</p>
	</header>

	<!-- Borderless Ambient Glass Panel -->
	<div class="glass-ambient-card" style="display: flex; flex-direction: column; gap: 2.25rem;">
		<!-- Segmented Control Bar -->
		<div style="display: flex; justify-content: space-between; align-items: center; flex-wrap: wrap; gap: 1.5rem;">
			<div class="segmented-control">
				<button class="segment-btn" class:active={targetType === 'local'} onclick={() => targetType = 'local'}>
					Local Workspace
				</button>
				<button class="segment-btn" class:active={targetType === 'github'} onclick={() => targetType = 'github'}>
					GitHub Repository
				</button>
				<button class="segment-btn" class:active={targetType === 'live'} onclick={() => targetType = 'live'}>
					Live Endpoint
				</button>
			</div>

			<span style="font-size: 0.82rem; color: var(--text-muted); font-weight: 300;">
				Engine pipeline: <span style="color: #93C5FD; font-weight: 400;">{targetType === 'local' ? 'Direct Filesystem' : targetType === 'github' ? 'Remote Git SAST' : 'Dynamic Crawl & DAST'}</span>
			</span>
		</div>

		<!-- Target Input Row -->
		<div>
			{#if targetType === 'local'}
				<div style="display: flex; gap: 0.85rem;">
					<input type="text" bind:value={localPath} placeholder="/home/user/project or D:\projects\app" style="flex: 1; font-family: var(--font-mono); font-size: 0.9rem;" />
					<button class="btn-secondary-glass" onclick={openFolderBrowser}>
						Browse Filesystem
					</button>
				</div>
			{:else if targetType === 'github'}
				<input type="url" bind:value={githubUrl} placeholder="https://github.com/org/repo" style="width: 100%; font-family: var(--font-mono); font-size: 0.9rem;" />
			{:else if targetType === 'live'}
				<input type="url" bind:value={liveUrl} placeholder="https://example.com" style="width: 100%; font-family: var(--font-mono); font-size: 0.9rem;" />
			{/if}
		</div>

		<!-- Pill Toggles with Personality & Centered Primary Glow CTA -->
		<div style="display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 1.5rem; padding-top: 1rem;">
			<div style="display: flex; align-items: center; gap: 0.65rem; flex-wrap: wrap;">
				{#if targetType === 'local' || targetType === 'github'}
					<span style="font-size: 0.82rem; color: var(--text-muted); margin-right: 0.25rem; font-weight: 350;">Active Scanners:</span>
					{#each ['trivy', 'semgrep', 'gitleaks', 'checkov'] as sc}
						<button class="pill-toggle" class:active={selectedScanners.includes(sc)} onclick={() => toggleScanner(sc)}>
							<span class="pill-dot"></span>
							<span>{sc}</span>
						</button>
					{/each}
				{:else if targetType === 'live'}
					<div style="display: flex; align-items: center; gap: 1.25rem; flex-wrap: wrap;">
						<div style="display: flex; align-items: center; gap: 0.6rem;">
							<span style="font-size: 0.82rem; color: var(--text-muted); font-weight: 300;">Max Crawl:</span>
							<input type="number" bind:value={maxPages} min="1" max="500" style="width: 75px; padding: 0.45rem 0.75rem;" />
						</div>
						<button class="pill-toggle" class:active={renderJS} onclick={() => renderJS = !renderJS}>
							<span class="pill-dot"></span>
							<span>Headless JS Rendering</span>
						</button>
					</div>
				{/if}
			</div>

			<!-- Signature Glow CTA -->
			<button class="btn-primary-glow" onclick={launchTargetScan} disabled={executing}>
				{#if executing}
					<span class="spinner" style="margin-right: 0.6rem;"></span> Executing Inspection...
				{:else}
					Start {targetType === 'local' ? 'Codebase' : targetType === 'github' ? 'Repository' : 'Live'} Audit
				{/if}
			</button>
		</div>

		{#if errorMsg}
			<div style="background: rgba(244, 63, 94, 0.08); border: 1px solid rgba(244, 63, 94, 0.2); padding: 0.9rem 1.35rem; border-radius: var(--radius-md); color: #FB7185; font-size: 0.86rem; font-weight: 350;">
				{errorMsg}
			</div>
		{/if}

		{#if successMsg}
			<div style="background: rgba(16, 185, 129, 0.08); border: 1px solid rgba(16, 185, 129, 0.2); padding: 0.9rem 1.35rem; border-radius: var(--radius-md); color: #34D399; font-size: 0.86rem; font-weight: 400;">
				{successMsg}
			</div>
		{/if}
	</div>

	<!-- Linear Style Horizontal Scorecards -->
	{#if liveAuditResult}
		<div style="display: flex; flex-direction: column; gap: 1.25rem;">
			<div style="display: flex; justify-content: space-between; align-items: center; padding: 0 0.5rem;">
				<h2 style="font-size: 1.15rem; font-weight: 450; color: var(--text-bright); margin: 0;">Audit Intelligence</h2>
				<span style="font-size: 0.82rem; color: var(--text-muted); font-family: var(--font-mono); font-weight: 300;">{liveUrl}</span>
			</div>

			<div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(320px, 1fr)); gap: 1.25rem;">
				<!-- DAST Security Scorecard -->
				{#if liveAuditResult.dast}
					<div class="score-card-horizontal">
						<div style="display: flex; align-items: center; gap: 1.25rem;">
							<div style="width: 56px; height: 56px; border-radius: 50%; display: flex; align-items: center; justify-content: center; font-size: 1.35rem; font-weight: 500; color: {getScoreColor(liveAuditResult.dast.score)}; background: rgba(255, 255, 255, 0.02); border: 2px solid {getScoreColor(liveAuditResult.dast.score)}; box-shadow: 0 0 24px -4px {getScoreColor(liveAuditResult.dast.score)};">
								{liveAuditResult.dast.grade || 'C'}
							</div>
							<div>
								<div style="font-size: 0.95rem; font-weight: 450; color: var(--text-bright);">Security & Headers</div>
								<div style="font-size: 0.82rem; color: var(--text-muted); margin-top: 2px; font-weight: 300;">Score: {liveAuditResult.dast.score}/100</div>
							</div>
						</div>
						<div style="display: flex; gap: 6px;">
							<span class="status-badge pass">{liveAuditResult.dast.passed_count ?? liveAuditResult.dast.summary?.passed ?? 0} pass</span>
							<span class="status-badge fail">{liveAuditResult.dast.failed_count ?? liveAuditResult.dast.summary?.failed ?? 0} fail</span>
						</div>
					</div>
				{/if}

				<!-- SEO Scorecard -->
				{#if liveAuditResult.seo}
					<a href="/audit?id={liveAuditResult.seo.id}" class="score-card-horizontal" style="text-decoration: none; cursor: pointer; transition: transform 0.15s ease;" onmouseenter={(e) => e.currentTarget.style.transform = 'translateY(-2px)'} onmouseleave={(e) => e.currentTarget.style.transform = 'none'}>
						<div style="display: flex; align-items: center; gap: 1.25rem;">
							<div style="width: 56px; height: 56px; border-radius: 50%; display: flex; align-items: center; justify-content: center; font-size: 1.35rem; font-weight: 500; color: {getScoreColor(liveAuditResult.seo.score || 0)}; background: rgba(255, 255, 255, 0.02); border: 2px solid {getScoreColor(liveAuditResult.seo.score || 0)}; box-shadow: 0 0 24px -4px {getScoreColor(liveAuditResult.seo.score || 0)};">
								{liveAuditResult.seo.grade || (liveAuditResult.seo.score >= 90 ? 'A' : liveAuditResult.seo.score >= 75 ? 'B' : 'C')}
							</div>
							<div>
								<div style="font-size: 0.95rem; font-weight: 450; color: var(--text-bright);">Web Architecture & SEO</div>
								<div style="font-size: 0.82rem; color: var(--text-muted); margin-top: 2px; font-weight: 300;">Score: {Math.round(liveAuditResult.seo.score || 0)}/100 • <span style="color: #60A5FA;">View Full Audit &rarr;</span></div>
							</div>
						</div>
						<div style="display: flex; gap: 6px;">
							<span class="status-badge warn">{liveAuditResult.seo.findings_count || 0} issues</span>
						</div>
					</a>
				{/if}
			</div>
		</div>
	{/if}

	<!-- Codebase Scan Findings List (Linear Style Rows) -->
	{#if scanResults && scanResults.length > 0}
		<div style="display: flex; flex-direction: column; gap: 1.25rem;">
			<div style="display: flex; justify-content: space-between; align-items: center; padding: 0 0.5rem;">
				<h2 style="font-size: 1.15rem; font-weight: 450; color: var(--text-bright); margin: 0;">Code Security Findings</h2>
				<span style="font-size: 0.82rem; color: var(--text-muted); font-weight: 300;">Discovered across {scanResults.length} engines</span>
			</div>

			<div style="display: flex; flex-direction: column; gap: 0.65rem;">
				{#each scanResults as engineResult}
					{@const findingsList = engineResult.findings || engineResult.Findings || []}
					{#if findingsList && findingsList.length > 0}
						{#each findingsList as finding}
							{@const sev = (finding.severity || finding.Severity || 'low').toLowerCase()}
							{@const rule = finding.rule_id || finding.RuleID || finding.RuleId || 'Vulnerability'}
							{@const file = finding.file_path || finding.FilePath || finding.File || 'Repository root'}
							{@const line = finding.line_start || finding.LineStart}
							{@const engineName = engineResult.scan?.tool_name || engineResult.scan?.ScannerName || engineResult.Scan?.ScannerName || engineResult.Scan?.ToolName || 'Scanner'}
							<div role="button" tabindex="0" onkeydown={activate} 
								class="finding-row"
								onclick={() => activeDetailFinding = { finding, engine: engineName }}
							>
								<div style="display: flex; align-items: center; gap: 1rem;">
									<span class="status-badge {sev === 'critical' || sev === 'high' ? 'fail' : sev === 'medium' ? 'warn' : 'pass'}">
										{sev}
									</span>
									<div>
										<div style="font-size: 0.88rem; font-weight: 450; color: var(--text-bright);">{rule}</div>
										<div style="font-size: 0.75rem; color: var(--text-muted); font-family: var(--font-mono); margin-top: 2px;">
											{file}{line ? `:${line}` : ''}
										</div>
									</div>
								</div>
								<div style="display: flex; align-items: center; gap: 1rem;">
									<span style="font-size: 0.75rem; color: var(--text-faint); font-family: var(--font-mono);">{engineName}</span>
									<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="color: var(--text-muted);"><polyline points="9 18 15 12 9 6"></polyline></svg>
								</div>
							</div>
						{/each}
					{/if}
				{/each}
			</div>
		</div>
	{/if}
</div>

<!-- Slide-over Drawer for Finding Details -->
{#if activeDetailFinding}
	{@const f = activeDetailFinding.finding}
	{@const fSev = (f.severity || f.Severity || 'low').toLowerCase()}
	{@const fRule = f.rule_id || f.RuleID || f.RuleId || 'Vulnerability'}
	{@const fFile = f.file_path || f.FilePath || f.File || ''}
	{@const fLine = f.line_start ?? f.LineStart ?? 1}
	{@const fMsg = f.message || f.Message || 'No description provided.'}
	{@const fCode = f.code_snippet || f.CodeSnippet}
	<div class="slideover-overlay" use:dismiss={() => activeDetailFinding = null}>
		<div class="slideover-panel">
			<div style="display: flex; justify-content: space-between; align-items: center; border-bottom: 1px solid var(--border-glass); padding-bottom: 1.5rem; margin-bottom: 1.75rem;">
				<div>
					<span class="status-badge {fSev === 'critical' || fSev === 'high' ? 'fail' : 'warn'}">
						{fSev}
					</span>
					<h3 style="font-size: 1.2rem; font-weight: 450; color: var(--text-bright); margin-top: 0.6rem;">
						{fRule}
					</h3>
				</div>
				<button class="btn-secondary-glass" onclick={() => activeDetailFinding = null}>✕</button>
			</div>

			<div style="display: flex; flex-direction: column; gap: 1.5rem;">
				<div>
					<div style="font-size: 0.72rem; font-weight: 500; color: var(--text-muted); text-transform: uppercase; margin-bottom: 0.4rem; letter-spacing: 0.06em;">Location</div>
					<div style="font-family: var(--font-mono); font-size: 0.84rem; color: var(--text-bright); background: rgba(15, 23, 42, 0.5); padding: 0.75rem 1rem; border-radius: var(--radius-sm);">
						{fFile}:{fLine}
					</div>
				</div>

				<div>
					<div style="font-size: 0.72rem; font-weight: 500; color: var(--text-muted); text-transform: uppercase; margin-bottom: 0.4rem; letter-spacing: 0.06em;">Description</div>
					<p style="font-size: 0.9rem; color: var(--text-main); line-height: 1.65; font-weight: 300;">
						{fMsg}
					</p>
				</div>

				{#if fCode}
					<div>
						<div style="font-size: 0.72rem; font-weight: 500; color: var(--text-muted); text-transform: uppercase; margin-bottom: 0.4rem; letter-spacing: 0.06em;">Code Snippet</div>
						<pre style="font-family: var(--font-mono); font-size: 0.8rem; background: rgba(15, 23, 42, 0.5); padding: 1rem; border-radius: var(--radius-sm); overflow-x: auto; color: var(--text-bright);"><code>{fCode}</code></pre>
					</div>
				{/if}
			</div>
		</div>
	</div>
{/if}

<!-- Filesystem Navigation Modal -->
{#if showBrowser}
	<div class="slideover-overlay" use:dismiss={() => showBrowser = false}>
		<div class="slideover-panel" style="max-width: 620px;">
			<div style="display: flex; justify-content: space-between; align-items: center; border-bottom: 1px solid var(--border-glass); padding-bottom: 1rem; margin-bottom: 1.25rem;">
				<h3 style="font-size: 1.1rem; font-weight: 450; color: var(--text-bright); margin: 0;">Browse Directory</h3>
				<button class="btn-secondary-glass" onclick={() => showBrowser = false}>✕</button>
			</div>

			<!-- Path Bar -->
			<div style="display: flex; gap: 0.5rem; margin-bottom: 1rem;">
				<input type="text" bind:value={manualInputPath} onkeydown={(e) => e.key === 'Enter' && navigateFolder(manualInputPath)} style="flex: 1; font-family: var(--font-mono); font-size: 0.85rem;" />
				<button class="btn-secondary-glass" onclick={() => navigateFolder(manualInputPath)}>Go</button>
			</div>

			<!-- Items List -->
			<div style="flex: 1; overflow-y: auto; display: flex; flex-direction: column; gap: 4px;">
				{#if browserLoading}
					<div style="padding: 2rem; text-align: center; color: var(--text-muted); font-size: 0.85rem; font-weight: 300;">
						<span class="spinner" style="margin-right: 0.5rem;"></span> Loading folders...
					</div>
				{:else}
					{#each browserItems as item}
						<div role="button" tabindex="0" onkeydown={activate} 
							class="finding-row"
							style="padding: 0.75rem 1rem;"
							onclick={() => item.is_dir ? navigateFolder(item.path) : null}
						>
							<div style="display: flex; align-items: center; gap: 0.6rem; font-size: 0.85rem; color: var(--text-bright);">
								<span style="font-size: 0.9rem;">{item.is_dir ? '📁' : '📄'}</span>
								<span style="font-family: var(--font-mono);">{item.name}</span>
							</div>
							{#if item.is_dir}
								<button class="btn-secondary-glass" style="padding: 0.35rem 0.7rem; font-size: 0.75rem;" onclick={(e) => { e.stopPropagation(); selectFolder(item.path); }}>
									Select
								</button>
							{/if}
						</div>
					{/each}
				{/if}
			</div>

			<div style="border-top: 1px solid var(--border-glass); padding-top: 1.25rem; margin-top: 1rem; display: flex; justify-content: flex-end; gap: 0.75rem;">
				<button class="btn-secondary-glass" onclick={() => showBrowser = false}>Cancel</button>
				<button class="btn-primary-glow" style="padding: 0.55rem 1.6rem; font-size: 0.82rem;" onclick={() => selectFolder(browserCurrentPath)}>
					Select Current Folder
				</button>
			</div>
		</div>
	</div>
{/if}
