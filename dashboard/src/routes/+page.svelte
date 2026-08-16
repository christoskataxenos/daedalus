<script lang="ts">
	import { formatDateTime } from '$lib';

	// Target Mode Selection
	let targetType = $state<'local' | 'github' | 'live'>('local');

	// Target Inputs
	let localPath = $state('/home/christos/devops/daedalus');
	let githubUrl = $state('https://github.com/christoskataxenos/daedalus');
	let liveUrl = $state('https://christoskataxenos.com');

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

	// GUI Folder Browser State
	let showBrowser = $state(false);
	let browserCurrentPath = $state('/home/christos/devops');
	let browserItems = $state<{ name: string; path: string; is_dir: boolean }[]>([]);
	let browserBookmarks = $state<{ name: string; path: string }[]>([]);
	let browserLoading = $state(false);
	let manualInputPath = $state('');

	function toggleScanner(name: string) {
		if (selectedScanners.includes(name)) {
			selectedScanners = selectedScanners.filter(s => s !== name);
		} else {
			selectedScanners = [...selectedScanners, name];
		}
	}

	async function openFolderBrowser() {
		showBrowser = true;
		await navigateFolder(localPath || '/home/christos/devops');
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
				for (const r of scanResults) {
					totalFindings += (r.Findings ? r.Findings.length : 0);
				}
				successMsg = `Scan finished across ${selectedScanners.length} engines. Identified ${totalFindings} findings.`;
			} else if (targetType === 'live') {
				// Launch DAST & initiate SEO crawl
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
						// Poll until SEO scan completes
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

<div style="display: flex; flex-direction: column; gap: 2rem;">
	<!-- Vercel-style Hero Header -->
	<header style="display: flex; flex-direction: column; gap: 0.5rem;">
		<h1 style="font-size: 2.25rem; font-weight: 600; letter-spacing: -0.04em; color: var(--text-bright);">System Cockpit</h1>
		<p style="font-size: 0.95rem; color: var(--text-muted); max-width: 650px;">
			Unified code security, compliance gating, and dynamic web infrastructure auditing in a single control center.
		</p>
	</header>

	<!-- Main Workspace Panel -->
	<div class="glass-panel" style="display: flex; flex-direction: column; gap: 1.75rem;">
		<!-- Segmented Control for Target Selection -->
		<div style="display: flex; justify-content: space-between; align-items: center; flex-wrap: wrap; gap: 1rem;">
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

			<span style="font-size: 0.8rem; color: var(--text-muted);">
				Mode: <span style="color: var(--primary); font-weight: 500;">{targetType === 'local' ? 'Direct Disk Scan' : targetType === 'github' ? 'Git Clone & SAST' : 'Dynamic DAST & Crawl'}</span>
			</span>
		</div>

		<!-- Target Input Row -->
		<div>
			{#if targetType === 'local'}
				<div style="display: flex; gap: 0.75rem;">
					<input type="text" bind:value={localPath} placeholder="/home/user/project or D:\projects\app" style="flex: 1; font-family: var(--font-mono); font-size: 0.9rem;" />
					<button class="btn-secondary-glass" onclick={openFolderBrowser}>
						Browse Filesystem...
					</button>
				</div>
			{:else if targetType === 'github'}
				<input type="url" bind:value={githubUrl} placeholder="https://github.com/org/repo" style="width: 100%; font-family: var(--font-mono); font-size: 0.9rem;" />
			{:else if targetType === 'live'}
				<input type="url" bind:value={liveUrl} placeholder="https://example.com" style="width: 100%; font-family: var(--font-mono); font-size: 0.9rem;" />
			{/if}
		</div>

		<!-- Pill Toggles for Engines & Configuration -->
		<div style="display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 1rem; border-top: 1px solid var(--border-glass); padding-top: 1.25rem;">
			<div style="display: flex; align-items: center; gap: 0.75rem; flex-wrap: wrap;">
				{#if targetType === 'local' || targetType === 'github'}
					<span style="font-size: 0.8rem; font-weight: 500; color: var(--text-muted); margin-right: 0.25rem;">Active Engines:</span>
					{#each ['trivy', 'semgrep', 'gitleaks', 'checkov'] as sc}
						<button class="pill-toggle" class:active={selectedScanners.includes(sc)} onclick={() => toggleScanner(sc)}>
							<span style="display: inline-block; width: 6px; height: 6px; border-radius: 50%; background: currentColor;"></span>
							<span>{sc}</span>
						</button>
					{/each}
				{:else if targetType === 'live'}
					<div style="display: flex; align-items: center; gap: 1rem;">
						<div style="display: flex; align-items: center; gap: 0.5rem;">
							<span style="font-size: 0.8rem; color: var(--text-muted);">Max Crawl Pages:</span>
							<input type="number" bind:value={maxPages} min="1" max="500" style="width: 80px; padding: 0.4rem 0.6rem;" />
						</div>
						<button class="pill-toggle" class:active={renderJS} onclick={() => renderJS = !renderJS}>
							<span style="display: inline-block; width: 6px; height: 6px; border-radius: 50%; background: currentColor;"></span>
							<span>Headless JS Rendering</span>
						</button>
					</div>
				{/if}
			</div>

			<!-- Large Centered / Prominent CTA -->
			<button class="btn-primary-glow" onclick={launchTargetScan} disabled={executing}>
				{#if executing}
					<span class="spinner" style="margin-right: 0.6rem;"></span> Running Audit...
				{:else}
					Start {targetType === 'local' ? 'Codebase' : targetType === 'github' ? 'Repository' : 'Live'} Audit
				{/if}
			</button>
		</div>

		{#if errorMsg}
			<div style="background: rgba(244, 63, 94, 0.1); border: 1px solid rgba(244, 63, 94, 0.25); padding: 0.85rem 1.25rem; border-radius: var(--radius-sm); color: #FB7185; font-size: 0.875rem;">
				{errorMsg}
			</div>
		{/if}

		{#if successMsg}
			<div style="background: rgba(16, 185, 129, 0.1); border: 1px solid rgba(16, 185, 129, 0.25); padding: 0.85rem 1.25rem; border-radius: var(--radius-sm); color: #34D399; font-size: 0.875rem;">
				{successMsg}
			</div>
		{/if}
	</div>

	<!-- Linear Style Live Results (Horizontal Scorecard + Slide-over details) -->
	{#if liveAuditResult}
		<div class="glass-panel" style="display: flex; flex-direction: column; gap: 1.5rem;">
			<div style="display: flex; justify-content: space-between; align-items: center; border-bottom: 1px solid var(--border-glass); padding-bottom: 1rem;">
				<h2 style="font-size: 1.15rem; font-weight: 600; color: var(--text-bright);">Audit Overview</h2>
				<span style="font-size: 0.8rem; color: var(--text-muted);">{liveUrl}</span>
			</div>

			<!-- Linear Style Horizontal Scorecards -->
			<div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(320px, 1fr)); gap: 1.25rem;">
				<!-- DAST Security Scorecard -->
				{#if liveAuditResult.dast}
					<div class="glass-card" style="display: flex; align-items: center; justify-content: space-between;">
						<div style="display: flex; align-items: center; gap: 1.25rem;">
							<!-- Big Grade Display with Ring Progress -->
							<div style="width: 58px; height: 58px; border-radius: 50%; display: flex; align-items: center; justify-content: center; font-size: 1.4rem; font-weight: 700; color: {getScoreColor(liveAuditResult.dast.score)}; background: rgba(255, 255, 255, 0.03); border: 2px solid {getScoreColor(liveAuditResult.dast.score)}; box-shadow: 0 0 16px -4px {getScoreColor(liveAuditResult.dast.score)};">
								{liveAuditResult.dast.grade || 'C'}
							</div>
							<div>
								<div style="font-size: 0.95rem; font-weight: 600; color: var(--text-bright);">Security & Headers</div>
								<div style="font-size: 0.8rem; color: var(--text-muted); margin-top: 2px;">Score: {liveAuditResult.dast.score}/100</div>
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
					<div class="glass-card" style="display: flex; align-items: center; justify-content: space-between;">
						<div style="display: flex; align-items: center; gap: 1.25rem;">
							<div style="width: 58px; height: 58px; border-radius: 50%; display: flex; align-items: center; justify-content: center; font-size: 1.4rem; font-weight: 700; color: {getScoreColor(liveAuditResult.seo.score || 0)}; background: rgba(255, 255, 255, 0.03); border: 2px solid {getScoreColor(liveAuditResult.seo.score || 0)}; box-shadow: 0 0 16px -4px {getScoreColor(liveAuditResult.seo.score || 0)};">
								{liveAuditResult.seo.grade || (liveAuditResult.seo.score >= 90 ? 'A' : liveAuditResult.seo.score >= 75 ? 'B' : 'C')}
							</div>
							<div>
								<div style="font-size: 0.95rem; font-weight: 600; color: var(--text-bright);">Web Architecture & SEO</div>
								<div style="font-size: 0.8rem; color: var(--text-muted); margin-top: 2px;">Score: {Math.round(liveAuditResult.seo.score || 0)}/100</div>
							</div>
						</div>
						<div style="display: flex; gap: 6px;">
							<span class="status-badge warn">{liveAuditResult.seo.findings_count || 0} issues</span>
						</div>
					</div>
				{/if}
			</div>
		</div>
	{/if}

	<!-- Codebase Scan Findings List (Linear Style Rows) -->
	{#if scanResults && scanResults.length > 0}
		<div class="glass-panel" style="display: flex; flex-direction: column; gap: 1.5rem;">
			<div style="display: flex; justify-content: space-between; align-items: center; border-bottom: 1px solid var(--border-glass); padding-bottom: 1rem;">
				<div>
					<h2 style="font-size: 1.15rem; font-weight: 600; color: var(--text-bright);">Security Findings</h2>
					<span style="font-size: 0.8rem; color: var(--text-muted);">Results across {scanResults.length} active engines</span>
				</div>
			</div>

			<div style="display: flex; flex-direction: column; gap: 0.75rem;">
				{#each scanResults as engineResult}
					{#if engineResult.Findings && engineResult.Findings.length > 0}
						{#each engineResult.Findings as finding}
							<div 
								class="glass-card" 
								style="display: flex; justify-content: space-between; align-items: center; cursor: pointer; padding: 0.9rem 1.25rem;"
								onclick={() => activeDetailFinding = { finding, engine: engineResult.Scan.ScannerName }}
							>
								<div style="display: flex; align-items: center; gap: 1rem;">
									<span class="status-badge {finding.Severity === 'critical' || finding.Severity === 'high' ? 'fail' : finding.Severity === 'medium' ? 'warn' : 'pass'}">
										{finding.Severity}
									</span>
									<div>
										<div style="font-size: 0.875rem; font-weight: 500; color: var(--text-bright);">{finding.RuleID || finding.RuleId || 'Vulnerability'}</div>
										<div style="font-size: 0.75rem; color: var(--text-muted); font-family: var(--font-mono); margin-top: 2px;">
											{finding.FilePath || finding.File}:{finding.LineStart || 1}
										</div>
									</div>
								</div>
								<div style="display: flex; align-items: center; gap: 1rem;">
									<span style="font-size: 0.75rem; color: var(--text-faint); font-family: var(--font-mono);">{engineResult.Scan.ScannerName}</span>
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

<!-- Linear Style Slide-over Drawer for Finding Details -->
{#if activeDetailFinding}
	<div class="slideover-overlay" onclick={() => activeDetailFinding = null}>
		<div class="slideover-panel" onclick={(e) => e.stopPropagation()}>
			<div style="display: flex; justify-content: space-between; align-items: center; border-bottom: 1px solid var(--border-glass); padding-bottom: 1.25rem; margin-bottom: 1.5rem;">
				<div>
					<span class="status-badge {activeDetailFinding.finding.Severity === 'critical' || activeDetailFinding.finding.Severity === 'high' ? 'fail' : 'warn'}">
						{activeDetailFinding.finding.Severity}
					</span>
					<h3 style="font-size: 1.15rem; font-weight: 600; color: var(--text-bright); margin-top: 0.5rem;">
						{activeDetailFinding.finding.RuleID || activeDetailFinding.finding.RuleId}
					</h3>
				</div>
				<button class="btn-secondary-glass" onclick={() => activeDetailFinding = null}>✕</button>
			</div>

			<div style="display: flex; flex-direction: column; gap: 1.25rem;">
				<div>
					<div style="font-size: 0.75rem; font-weight: 600; color: var(--text-muted); text-transform: uppercase; margin-bottom: 0.35rem;">Location</div>
					<div style="font-family: var(--font-mono); font-size: 0.85rem; color: var(--text-bright); background: var(--bg-surface-elevated); padding: 0.6rem 0.85rem; border-radius: var(--radius-sm); border: 1px solid var(--border-glass);">
						{activeDetailFinding.finding.FilePath || activeDetailFinding.finding.File}:{activeDetailFinding.finding.LineStart || 1}
					</div>
				</div>

				<div>
					<div style="font-size: 0.75rem; font-weight: 600; color: var(--text-muted); text-transform: uppercase; margin-bottom: 0.35rem;">Description</div>
					<p style="font-size: 0.875rem; color: var(--text-main); line-height: 1.6;">
						{activeDetailFinding.finding.Message || 'No description provided.'}
					</p>
				</div>

				{#if activeDetailFinding.finding.CodeSnippet}
					<div>
						<div style="font-size: 0.75rem; font-weight: 600; color: var(--text-muted); text-transform: uppercase; margin-bottom: 0.35rem;">Code Snippet</div>
						<pre style="font-family: var(--font-mono); font-size: 0.8rem; background: var(--bg-surface-elevated); padding: 1rem; border-radius: var(--radius-sm); border: 1px solid var(--border-glass); overflow-x: auto; color: var(--text-bright);"><code>{activeDetailFinding.finding.CodeSnippet}</code></pre>
					</div>
				{/if}
			</div>
		</div>
	</div>
{/if}

<!-- Filesystem Navigation Modal -->
{#if showBrowser}
	<div class="slideover-overlay" onclick={() => showBrowser = false}>
		<div class="slideover-panel" style="max-width: 650px;" onclick={(e) => e.stopPropagation()}>
			<div style="display: flex; justify-content: space-between; align-items: center; border-bottom: 1px solid var(--border-glass); padding-bottom: 1rem; margin-bottom: 1.25rem;">
				<h3 style="font-size: 1.1rem; font-weight: 600; color: var(--text-bright);">Browse Directory</h3>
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
					<div style="padding: 2rem; text-align: center; color: var(--text-muted); font-size: 0.85rem;">
						<span class="spinner" style="margin-right: 0.5rem;"></span> Loading folders...
					</div>
				{:else}
					{#each browserItems as item}
						<div 
							class="glass-card" 
							style="display: flex; justify-content: space-between; align-items: center; padding: 0.65rem 0.85rem; cursor: pointer;"
							onclick={() => item.is_dir ? navigateFolder(item.path) : null}
						>
							<div style="display: flex; align-items: center; gap: 0.5rem; font-size: 0.85rem; color: var(--text-bright);">
								<span>{item.is_dir ? '📁' : '📄'}</span>
								<span style="font-family: var(--font-mono);">{item.name}</span>
							</div>
							{#if item.is_dir}
								<button class="btn-secondary-glass" style="padding: 0.3rem 0.6rem; font-size: 0.75rem;" onclick={(e) => { e.stopPropagation(); selectFolder(item.path); }}>
									Select
								</button>
							{/if}
						</div>
					{/each}
				{/if}
			</div>

			<div style="border-top: 1px solid var(--border-glass); padding-top: 1rem; margin-top: 1rem; display: flex; justify-content: flex-end; gap: 0.75rem;">
				<button class="btn-secondary-glass" onclick={() => showBrowser = false}>Cancel</button>
				<button class="btn-primary-glow" style="padding: 0.5rem 1.5rem; font-size: 0.85rem;" onclick={() => selectFolder(browserCurrentPath)}>
					Select Current Folder
				</button>
			</div>
		</div>
	</div>
{/if}
