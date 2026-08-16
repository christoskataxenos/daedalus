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
				// Launch Technical SEO & Live Web DAST
				const [seoRes, dastRes] = await Promise.all([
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

				const seoData = seoRes.ok ? await seoRes.json() : null;
				const dastData = dastRes.ok ? await dastRes.json() : null;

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
</script>

<!-- Header View -->
<div style="margin-bottom: 2rem; display: flex; justify-content: space-between; align-items: flex-end; border-bottom: 1px solid var(--border-subtle); padding-bottom: 1.5rem;">
	<div>
		<div style="font-family: var(--font-mono); font-size: 0.8rem; color: var(--accent-cyan); margin-bottom: 0.25rem; letter-spacing: 0.05em; text-transform: uppercase;">
			Operations Command Center
		</div>
		<h1 style="font-size: 2.2rem; font-weight: 700; letter-spacing: -0.03em; margin: 0;">Daedalus Action Cockpit</h1>
	</div>
	<div style="display: flex; gap: 0.75rem; align-items: center;">
		<span class="status-pill pass">STANDALONE ENGINE (:8000)</span>
	</div>
</div>

<!-- Clear 3-Way Target Separation -->
<div class="panel" style="margin-bottom: 2rem;">
	<!-- Target Type Tabs -->
	<div style="display: flex; gap: 0.75rem; border-bottom: 1px solid var(--border-subtle); padding-bottom: 1rem; margin-bottom: 1.5rem;">
		<button class="btn-precision {targetType === 'local' ? '' : 'btn-secondary'}" onclick={() => targetType = 'local'}>
			Local Repository / Disk
		</button>
		<button class="btn-precision {targetType === 'github' ? '' : 'btn-secondary'}" onclick={() => targetType = 'github'}>
			GitHub Remote Repo
		</button>
		<button class="btn-precision {targetType === 'live' ? '' : 'btn-secondary'}" onclick={() => targetType = 'live'}>
			Live Web Target (URL)
		</button>
	</div>

	<!-- Target Inputs & Configuration -->
	<div style="display: flex; flex-direction: column; gap: 1.25rem;">
		{#if targetType === 'local'}
			<div>
				<label for="local-path-in" style="display: block; font-size: 0.8rem; font-weight: 600; color: var(--text-secondary); margin-bottom: 0.4rem;">
					Local Project Directory (Filesystem, USB, NAS)
				</label>
				<div style="display: flex; gap: 0.5rem;">
					<input id="local-path-in" type="text" bind:value={localPath} placeholder="/home/user/project or D:\projects\app" style="flex: 1; font-family: var(--font-mono);" />
					<button type="button" class="btn-precision btn-secondary" onclick={openFolderBrowser} style="padding: 0.6rem 1.2rem;">
						Browse Disk...
					</button>
				</div>
			</div>
		{:else if targetType === 'github'}
			<div>
				<label for="github-url-in" style="display: block; font-size: 0.8rem; font-weight: 600; color: var(--text-secondary); margin-bottom: 0.4rem;">
					Remote GitHub Repository URL
				</label>
				<input id="github-url-in" type="url" bind:value={githubUrl} placeholder="https://github.com/organization/repo" style="width: 100%; font-family: var(--font-mono);" />
			</div>
		{:else if targetType === 'live'}
			<div>
				<label for="live-url-in" style="display: block; font-size: 0.8rem; font-weight: 600; color: var(--text-secondary); margin-bottom: 0.4rem;">
					Live Web Application Endpoint
				</label>
				<input id="live-url-in" type="url" bind:value={liveUrl} placeholder="https://mywebsite.com" style="width: 100%; font-family: var(--font-mono);" />
			</div>
		{/if}

		<!-- Fine Grained Engine Options -->
		{#if targetType === 'local' || targetType === 'github'}
			<div style="background: var(--bg-surface); padding: 1rem 1.25rem; border-radius: var(--radius-sm); border: 1px solid var(--border-subtle);">
				<span style="font-size: 0.8rem; font-weight: 600; color: var(--text-secondary); display: block; margin-bottom: 0.75rem;">Active Security Inspection Engines:</span>
				<div style="display: flex; gap: 1.5rem; flex-wrap: wrap;">
					{#each ['trivy', 'semgrep', 'gitleaks', 'checkov'] as sc}
						<label style="display: flex; align-items: center; gap: 0.5rem; font-size: 0.85rem; font-family: var(--font-mono); cursor: pointer;">
							<input type="checkbox" checked={selectedScanners.includes(sc)} onchange={() => toggleScanner(sc)} />
							<span>{sc.toUpperCase()}</span>
						</label>
					{/each}
				</div>
			</div>
		{:else if targetType === 'live'}
			<div style="background: var(--bg-surface); padding: 1rem 1.25rem; border-radius: var(--radius-sm); border: 1px solid var(--border-subtle); display: flex; gap: 2rem; align-items: center; flex-wrap: wrap;">
				<div>
					<label for="pages-cnt" style="font-size: 0.8rem; font-weight: 600; color: var(--text-secondary); margin-right: 0.5rem;">Crawl Depth (Max Pages):</label>
					<input id="pages-cnt" type="number" bind:value={maxPages} min="1" max="500" style="width: 90px;" />
				</div>
				<label style="display: flex; align-items: center; gap: 0.5rem; font-size: 0.85rem; cursor: pointer;">
					<input type="checkbox" bind:checked={renderJS} />
					<span>Enable Headless Chrome JS Rendering</span>
				</label>
			</div>
		{/if}

		<!-- Launch Button & Messages -->
		<div style="display: flex; justify-content: flex-end; align-items: center; gap: 1rem; margin-top: 0.5rem;">
			<button class="btn-precision" style="padding: 0.75rem 2.2rem; font-size: 0.95rem;" onclick={launchTargetScan} disabled={executing}>
				{#if executing}
					<span class="spinner" style="margin-right: 0.5rem;"></span> Running Analysis...
				{:else}
					Launch {targetType === 'local' ? 'Local Code' : targetType === 'github' ? 'GitHub' : 'Live Web'} Scan
				{/if}
			</button>
		</div>

		{#if errorMsg}
			<div style="background: rgba(248, 81, 73, 0.1); border: 1px solid var(--accent-red); padding: 1rem; border-radius: var(--radius-sm); color: #ff7b72; font-size: 0.9rem;">
				{errorMsg}
			</div>
		{/if}

		{#if successMsg}
			<div style="background: rgba(46, 160, 67, 0.1); border: 1px solid var(--accent-primary); padding: 1rem; border-radius: var(--radius-sm); color: #3fb950; font-size: 0.9rem; font-weight: 500;">
				{successMsg}
			</div>
		{/if}
	</div>
</div>

<!-- Dedicated Results Output Section -->
{#if scanResults && scanResults.length > 0}
	<div class="panel" style="margin-bottom: 2rem;">
		<div class="panel-header" style="border-bottom: 1px solid var(--border-subtle); padding-bottom: 1rem; margin-bottom: 1.5rem;">
			<div>
				<h2 class="panel-title">Inspection Results & Findings</h2>
				<span style="font-size: 0.85rem; color: var(--text-secondary);">Direct output from {scanResults.length} scanning engines</span>
			</div>
		</div>

		<div style="display: flex; flex-direction: column; gap: 1.5rem;">
			{#each scanResults as res}
				<div style="background: var(--bg-surface); border: 1px solid var(--border-subtle); border-radius: var(--radius-sm); padding: 1.25rem;">
					<div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 1rem; border-bottom: 1px solid var(--border-subtle); padding-bottom: 0.75rem;">
						<div style="display: flex; align-items: center; gap: 0.75rem;">
							<span style="font-family: var(--font-mono); font-weight: 700; font-size: 1.05rem; color: var(--accent-cyan);">
								{res.Scan.ScannerName.toUpperCase()}
							</span>
							<span class="status-pill {res.Scan.Status === 'passed' ? 'pass' : 'fail'}">
								{res.Scan.Status.toUpperCase()}
							</span>
						</div>
						<div style="font-family: var(--font-mono); font-size: 0.8rem; color: var(--text-secondary);">
							C: {res.Scan.CriticalCount} | H: {res.Scan.HighCount} | M: {res.Scan.MediumCount} | L: {res.Scan.LowCount}
						</div>
					</div>

					{#if !res.Findings || res.Findings.length === 0}
						<div style="color: var(--accent-primary); font-size: 0.85rem; padding: 0.5rem 0;">
							No vulnerabilities or security issues detected by {res.Scan.ScannerName}.
						</div>
					{:else}
						<div style="display: flex; flex-direction: column; gap: 0.75rem;">
							{#each res.Findings as f}
								<div style="background: var(--bg-panel); border: 1px solid var(--border-subtle); padding: 0.85rem 1rem; border-radius: var(--radius-sm);">
									<div style="display: flex; justify-content: space-between; align-items: flex-start; margin-bottom: 0.35rem;">
										<div style="font-weight: 600; font-size: 0.9rem; color: var(--text-primary);">
											{f.RuleID || f.Title}
										</div>
										<span class="status-pill {f.Severity === 'critical' || f.Severity === 'high' ? 'fail' : 'warning'}" style="font-size: 0.7rem;">
											{f.Severity.toUpperCase()}
										</span>
									</div>
									<div style="font-size: 0.85rem; color: var(--text-secondary); margin-bottom: 0.4rem;">
										{f.Description || f.Message}
									</div>
									{#if f.FilePath}
										<div style="font-family: var(--font-mono); font-size: 0.75rem; color: var(--accent-cyan);">
											{f.FilePath}{f.StartLine ? `:${f.StartLine}` : ''}
										</div>
									{/if}
								</div>
							{/each}
						</div>
					{/if}
				</div>
			{/each}
		</div>
	</div>
{:else if liveAuditResult}
	<div class="panel" style="margin-bottom: 2rem;">
		<div class="panel-header" style="border-bottom: 1px solid var(--border-subtle); padding-bottom: 1rem; margin-bottom: 1.5rem;">
			<div>
				<h2 class="panel-title">Live Target Audit Summary</h2>
				<span style="font-size: 0.85rem; color: var(--text-secondary);">Direct analysis for {liveUrl}</span>
			</div>
		</div>

		{#if liveAuditResult.dast}
			<div style="background: var(--bg-surface); border: 1px solid var(--border-subtle); border-radius: var(--radius-sm); padding: 1.25rem; margin-bottom: 1rem;">
				<div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 1rem;">
					<h3 style="font-size: 1rem; font-weight: 700; margin: 0;">Live Security Radar (DAST)</h3>
					<span class="status-pill pass">Grade: {liveAuditResult.dast.grade} ({liveAuditResult.dast.score}/100)</span>
				</div>
				<div style="font-size: 0.85rem; color: var(--text-secondary);">
					Passed Checks: {liveAuditResult.dast.passed_count} | Warnings: {liveAuditResult.dast.warning_count} | Failed: {liveAuditResult.dast.failed_count}
				</div>
			</div>
		{/if}

		{#if liveAuditResult.seo}
			<div style="background: var(--bg-surface); border: 1px solid var(--border-subtle); border-radius: var(--radius-sm); padding: 1.25rem;">
				<div style="display: flex; justify-content: space-between; align-items: center;">
					<div>
						<h3 style="font-size: 1rem; font-weight: 700; margin: 0;">Technical SEO Crawler</h3>
						<span style="font-size: 0.8rem; color: var(--text-secondary);">Job ID #{liveAuditResult.seo.id} is running in background.</span>
					</div>
					<a href={`/audit?id=${liveAuditResult.seo.id}`} class="btn-precision">
						View Full Audit &rarr;
					</a>
				</div>
			</div>
		{/if}
	</div>
{/if}

<!-- GUI Folder Browser Modal -->
{#if showBrowser}
	<div style="position: fixed; inset: 0; background: rgba(0, 0, 0, 0.75); display: flex; align-items: center; justify-content: center; z-index: 1000; padding: 1.5rem; backdrop-filter: blur(6px);">
		<div class="panel" style="width: 100%; max-width: 800px; max-height: 85vh; display: flex; flex-direction: column; background: var(--bg-panel); border: 1px solid var(--border-strong); box-shadow: 0 25px 50px rgba(0,0,0,0.6); padding: 1.25rem;">
			
			<!-- Modal Header -->
			<div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 1rem; border-bottom: 1px solid var(--border-subtle); padding-bottom: 0.75rem;">
				<div>
					<h3 style="font-size: 1.15rem; font-weight: 700; margin: 0;">File System & Network Mount Browser</h3>
					<span style="font-size: 0.8rem; color: var(--text-secondary);">Browse local repositories, NAS shares, USB sticks, and external volumes.</span>
				</div>
				<button type="button" class="btn-precision btn-secondary" style="padding: 0.35rem 0.85rem; font-size: 0.8rem;" onclick={() => showBrowser = false}>
					Close
				</button>
			</div>

			<!-- Direct Path Jump Bar -->
			<form onsubmit={(e) => { e.preventDefault(); navigateFolder(manualInputPath); }} style="display: flex; gap: 0.5rem; margin-bottom: 1rem;">
				<input type="text" bind:value={manualInputPath} placeholder="/path/to/directory, /mnt/nas or E:\projects" style="flex: 1; font-family: var(--font-mono); font-size: 0.85rem;" />
				<button type="submit" class="btn-precision btn-secondary" style="padding: 0.5rem 1rem;">Go &rarr;</button>
			</form>

			<!-- Browser Body with Quick Access Sidebar -->
			<div style="display: grid; grid-template-columns: 220px 1fr; gap: 1rem; flex: 1; min-height: 320px; overflow: hidden;">
				<!-- Left Bookmarks Rail -->
				<div style="background: var(--bg-surface); border: 1px solid var(--border-subtle); border-radius: var(--radius-sm); padding: 0.75rem; display: flex; flex-direction: column; gap: 0.4rem;">
					<span style="font-family: var(--font-mono); font-size: 0.7rem; text-transform: uppercase; color: var(--text-muted); padding: 0 0.25rem 0.25rem; font-weight: 700;">Quick Access Mounts</span>
					{#each browserBookmarks as bm}
						<button type="button" style="text-align: left; padding: 0.45rem 0.65rem; border-radius: 4px; font-size: 0.8rem; color: var(--text-primary); transition: background 0.15s; {browserCurrentPath.startsWith(bm.path) ? 'background: rgba(56, 189, 248, 0.15); color: var(--accent-cyan); font-weight: 600;' : ''}" onclick={() => navigateFolder(bm.path)}>
							{bm.name}
						</button>
					{/each}
				</div>

				<!-- Right Directory Listing -->
				<div style="background: var(--bg-surface); border: 1px solid var(--border-subtle); border-radius: var(--radius-sm); padding: 0.75rem; overflow-y: auto; display: flex; flex-direction: column; gap: 0.35rem;">
					{#if browserLoading}
						<div style="display: flex; align-items: center; justify-content: center; height: 100%; color: var(--text-secondary);">
							<span class="spinner" style="margin-right: 0.75rem;"></span> Scanning directory...
						</div>
					{:else if browserItems.length === 0}
						<div style="padding: 3rem; text-align: center; color: var(--text-muted); font-size: 0.85rem;">
							No accessible sub-directories found in this path.
						</div>
					{:else}
						{#each browserItems as item}
							<div style="display: flex; justify-content: space-between; align-items: center; padding: 0.5rem 0.75rem; border-radius: var(--radius-sm); background: var(--bg-panel); border: 1px solid var(--border-subtle); transition: background 0.15s;">
								<button type="button" style="display: flex; align-items: center; gap: 0.6rem; color: var(--text-primary); font-size: 0.85rem; font-family: var(--font-mono); text-align: left; flex: 1;" onclick={() => navigateFolder(item.path)}>
									<span style="color: var(--accent-cyan); font-weight: bold;">[DIR]</span>
									<span>{item.name}</span>
								</button>
								{#if item.name !== '.. (Parent Directory)'}
									<button type="button" class="btn-precision" style="padding: 0.25rem 0.65rem; font-size: 0.75rem;" onclick={() => selectFolder(item.path)}>
										Select
									</button>
								{/if}
							</div>
						{/each}
					{/if}
				</div>
			</div>

			<!-- Modal Footer -->
			<div style="margin-top: 1rem; border-top: 1px solid var(--border-subtle); display: flex; justify-content: space-between; align-items: center; padding-top: 0.75rem;">
				<div style="font-family: var(--font-mono); font-size: 0.8rem; color: var(--text-secondary); max-width: 480px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;">
					Active: <strong style="color: var(--text-primary);">{browserCurrentPath}</strong>
				</div>
				<button type="button" class="btn-precision" onclick={() => selectFolder(browserCurrentPath)}>
					Select This Directory
				</button>
			</div>
		</div>
	</div>
{/if}
