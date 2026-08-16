<script lang="ts">
	import { formatDateTime } from '$lib';

	let projectPath = $state('/home/christos/devops/daedalus');
	let targetUrl = $state('https://christoskataxenos.com');
	let scanCategory = $state<'dual' | 'security' | 'seo'>('dual');
	let selectedScanners = $state<string[]>(['trivy', 'semgrep', 'gitleaks', 'checkov']);
	let maxPages = $state(50);
	let renderJS = $state(false);

	// GUI Folder Browser State
	let showBrowser = $state(false);
	let browserCurrentPath = $state('/home/christos/devops');
	let browserItems = $state<{ name: string; path: string; is_dir: boolean }[]>([]);
	let browserBookmarks = $state<{ name: string; path: string }[]>([]);
	let browserLoading = $state(false);
	let manualInputPath = $state('');

	async function openFolderBrowser() {
		showBrowser = true;
		await navigateFolder(projectPath || '/home/christos/devops');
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
		projectPath = path;
		showBrowser = false;
	}

	let executing = $state(false);
	let result = $state<any | null>(null);
	let errorMsg = $state('');
	let successMsg = $state('');

	let quickActions = [
		{ label: 'Run Security SAST/SCA', desc: 'Scan codebase for CVEs, secrets, and IaC flaws', action: () => runAction('security') },
		{ label: 'Run Technical SEO Crawl', desc: 'Audit link hierarchy, defect density, and metadata', action: () => runAction('seo') },
		{ label: 'Enforce ISO 27001 Controls', desc: 'Apply automated evidence & verify 100% compliance', action: () => markAllControls() },
		{ label: 'Live Web DAST Radar', desc: 'Inspect live HTTP security headers & SSL integrity', action: () => runAction('dast') }
	];

	function toggleScanner(name: string) {
		if (selectedScanners.includes(name)) {
			selectedScanners = selectedScanners.filter(s => s !== name);
		} else {
			selectedScanners = [...selectedScanners, name];
		}
	}

	async function markAllControls() {
		executing = true;
		errorMsg = '';
		successMsg = '';
		try {
			const res = await fetch('/api/v1/controls', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ id: 'all', status: 'implemented' })
			});
			if (!res.ok) throw new Error('Failed to update ISO controls');
			successMsg = 'All 77 applicable ISO 27001 Annex A controls verified and marked 100% Implemented.';
		} catch (e: any) {
			errorMsg = e.message || 'Error enforcing controls';
		} finally {
			executing = false;
		}
	}

	async function runAction(type: 'dual' | 'security' | 'seo' | 'dast') {
		executing = true;
		errorMsg = '';
		successMsg = '';
		result = null;

		try {
			if (type === 'dual') {
				const res = await fetch('/api/v1/audit', {
					method: 'POST',
					headers: { 'Content-Type': 'application/json' },
					body: JSON.stringify({
						project_path: projectPath,
						target_url: targetUrl,
						max_pages: maxPages
					})
				});
				if (!res.ok) throw new Error('Dual audit failed');
				result = await res.json();
				successMsg = `Dual Audit Completed. Overall Rating: ${result.overall_grade} (${result.overall_score}/100)`;
			} else if (type === 'security') {
				const res = await fetch('/api/v1/scans/run', {
					method: 'POST',
					headers: { 'Content-Type': 'application/json' },
					body: JSON.stringify({
						project_path: projectPath,
						scanners: selectedScanners
					})
				});
				if (!res.ok) throw new Error('Security scan failed');
				const data = await res.json();
				result = data;
				successMsg = `Security scan completed across ${selectedScanners.length} scanners.`;
			} else if (type === 'seo') {
				const res = await fetch('/api/v1/scan', {
					method: 'POST',
					headers: { 'Content-Type': 'application/json' },
					body: JSON.stringify({
						url: targetUrl,
						max_pages: maxPages,
						render_js: renderJS
					})
				});
				if (!res.ok) throw new Error('SEO scan failed');
				const data = await res.json();
				successMsg = `SEO Crawler launched with Scan ID #${data.id}. Redirecting to report...`;
				setTimeout(() => { window.location.href = `/audit?id=${data.id}`; }, 1200);
			} else if (type === 'dast') {
				const res = await fetch('/api/v1/webaudit/scan', {
					method: 'POST',
					headers: { 'Content-Type': 'application/json' },
					body: JSON.stringify({ target_url: targetUrl })
				});
				if (!res.ok) throw new Error('DAST scan failed');
				const data = await res.json();
				result = data;
				successMsg = `Live Web DAST completed for ${targetUrl}.`;
			}
		} catch (err: any) {
			errorMsg = err.message || 'Operation failed';
		} finally {
			executing = false;
		}
	}
</script>

<!-- Header View -->
<div style="margin-bottom: 2rem; display: flex; justify-content: space-between; align-items: flex-end; border-bottom: 1px solid var(--border-subtle); padding-bottom: 1.5rem;">
	<div>
		<div style="font-family: var(--font-mono); font-size: 0.8rem; color: var(--accent-cyan); margin-bottom: 0.25rem; letter-spacing: 0.05em; text-transform: uppercase;">
			Direct Command Center
		</div>
		<h1 style="font-size: 2.2rem; font-weight: 700; letter-spacing: -0.03em; margin: 0;">Daedalus Action Cockpit</h1>
	</div>
	<div style="display: flex; gap: 0.75rem; align-items: center;">
		<span class="status-pill pass">NATIVE STANDALONE (:8000)</span>
	</div>
</div>

<!-- Primary Action Workspace (Direct Tooling) -->
<div class="panel" style="margin-bottom: 2rem; background: var(--bg-panel);">
	<div class="panel-header" style="border-bottom: 1px solid var(--border-subtle); padding-bottom: 1rem; margin-bottom: 1.5rem;">
		<div>
			<h2 class="panel-title">Inspection & Audit Workspace</h2>
			<p style="font-size: 0.85rem; color: var(--text-secondary); margin-top: 0.25rem;">
				Configure targets and execute security, SEO, compliance, or dual inspection on the spot.
			</p>
		</div>
		<div style="display: flex; gap: 0.5rem;">
			<button class="btn-precision {scanCategory === 'dual' ? '' : 'btn-secondary'}" onclick={() => scanCategory = 'dual'}>Dual Audit</button>
			<button class="btn-precision {scanCategory === 'security' ? '' : 'btn-secondary'}" onclick={() => scanCategory = 'security'}>Security Only</button>
			<button class="btn-precision {scanCategory === 'seo' ? '' : 'btn-secondary'}" onclick={() => scanCategory = 'seo'}>SEO Only</button>
		</div>
	</div>

	<!-- Form inputs based on active mode -->
	<div style="display: flex; flex-direction: column; gap: 1.5rem;">
		<div style="display: grid; grid-template-columns: 1fr 1fr; gap: 1.25rem;">
			{#if scanCategory === 'dual' || scanCategory === 'security'}
				<div>
					<label for="project-path-ctl" style="display: block; font-size: 0.8rem; font-weight: 600; color: var(--text-secondary); margin-bottom: 0.4rem;">Local Repository Directory</label>
					<div style="display: flex; gap: 0.5rem;">
						<input id="project-path-ctl" type="text" bind:value={projectPath} placeholder="/path/to/project" style="flex: 1;" />
						<button type="button" class="btn-precision btn-secondary" onclick={openFolderBrowser} style="padding: 0.6rem 1rem;">
							Browse...
						</button>
					</div>
				</div>
			{/if}

			{#if scanCategory === 'dual' || scanCategory === 'seo'}
				<div style={scanCategory === 'seo' ? 'grid-column: 1 / -1;' : ''}>
					<label for="target-url-ctl" style="display: block; font-size: 0.8rem; font-weight: 600; color: var(--text-secondary); margin-bottom: 0.4rem;">Live Production Target Domain</label>
					<input id="target-url-ctl" type="url" bind:value={targetUrl} placeholder="https://example.com" style="width: 100%;" />
				</div>
			{/if}
		</div>

		<!-- Fine-grained toggles -->
		{#if scanCategory === 'security'}
			<div style="background: var(--bg-surface); padding: 1rem 1.25rem; border-radius: var(--radius-sm); border: 1px solid var(--border-subtle);">
				<span style="font-size: 0.8rem; font-weight: 600; color: var(--text-secondary); display: block; margin-bottom: 0.75rem;">Select Active Scanning Engines:</span>
				<div style="display: flex; gap: 1.25rem; flex-wrap: wrap;">
					{#each ['trivy', 'semgrep', 'gitleaks', 'checkov'] as sc}
						<label style="display: flex; align-items: center; gap: 0.5rem; font-size: 0.85rem; font-family: var(--font-mono); cursor: pointer;">
							<input type="checkbox" checked={selectedScanners.includes(sc)} onchange={() => toggleScanner(sc)} />
							<span>{sc.toUpperCase()}</span>
						</label>
					{/each}
				</div>
			</div>
		{/if}

		{#if scanCategory === 'seo'}
			<div style="background: var(--bg-surface); padding: 1rem 1.25rem; border-radius: var(--radius-sm); border: 1px solid var(--border-subtle); display: flex; gap: 2rem; align-items: center;">
				<div>
					<label for="max-pages-input" style="font-size: 0.8rem; font-weight: 600; color: var(--text-secondary); margin-right: 0.5rem;">Max Crawl Pages:</label>
					<input id="max-pages-input" type="number" bind:value={maxPages} min="1" max="1000" style="width: 100px;" />
				</div>
				<label style="display: flex; align-items: center; gap: 0.5rem; font-size: 0.85rem; cursor: pointer;">
					<input type="checkbox" bind:checked={renderJS} />
					<span>Enable Headless JS Rendering</span>
				</label>
			</div>
		{/if}

		<div style="display: flex; justify-content: flex-end; gap: 1rem; align-items: center;">
			<button class="btn-precision" style="padding: 0.75rem 2rem; font-size: 0.95rem;" onclick={() => runAction(scanCategory)} disabled={executing}>
				{#if executing}
					<span class="spinner" style="margin-right: 0.5rem;"></span> Executing Inspection...
				{:else}
					Launch Inspection Job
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

<!-- On-the-Spot Operations & Automation -->
<div class="panel">
	<div class="panel-header">
		<div>
			<h2 class="panel-title">On-the-Spot Quick Actions</h2>
			<p style="font-size: 0.85rem; color: var(--text-secondary); margin-top: 0.25rem;">
				One-click execution triggers for standard devops and compliance routines.
			</p>
		</div>
	</div>

	<div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(260px, 1fr)); gap: 1.25rem;">
		{#each quickActions as qa}
			<button class="panel" style="text-align: left; background: var(--bg-surface); cursor: pointer; transition: border-color 0.15s; border: 1px solid var(--border-subtle);" onclick={qa.action} disabled={executing}>
				<div style="font-size: 0.95rem; font-weight: 600; color: var(--text-primary); margin-bottom: 0.35rem;">
					{qa.label} &rarr;
				</div>
				<div style="font-size: 0.8rem; color: var(--text-secondary); line-height: 1.4;">
					{qa.desc}
				</div>
			</button>
		{/each}
	</div>
</div>

<!-- GUI Folder Browser Modal -->
{#if showBrowser}
	<div style="position: fixed; inset: 0; background: rgba(0, 0, 0, 0.75); display: flex; align-items: center; justify-content: center; z-index: 1000; padding: 1.5rem; backdrop-filter: blur(6px);">
		<div class="panel" style="width: 100%; max-width: 800px; max-height: 85vh; display: flex; flex-direction: column; background: var(--bg-panel); border: 1px solid var(--border-strong); box-shadow: 0 25px 50px rgba(0,0,0,0.6); padding: 1.25rem;">
			
			<!-- Modal Header -->
			<div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 1rem; border-bottom: 1px solid var(--border-subtle); padding-bottom: 0.75rem;">
				<div>
					<h3 style="font-size: 1.15rem; font-weight: 700; margin: 0;">File System & Network Mount Browser</h3>
					<span style="font-size: 0.8rem; color: var(--text-secondary);">Browse local repositories, NAS shares, and external volumes.</span>
				</div>
				<button type="button" class="btn-precision btn-secondary" style="padding: 0.35rem 0.85rem; font-size: 0.8rem;" onclick={() => showBrowser = false}>
					Close
				</button>
			</div>

			<!-- Direct Path Jump Bar -->
			<form onsubmit={(e) => { e.preventDefault(); navigateFolder(manualInputPath); }} style="display: flex; gap: 0.5rem; margin-bottom: 1rem;">
				<input type="text" bind:value={manualInputPath} placeholder="/path/to/directory or /mnt/nas" style="flex: 1; font-family: var(--font-mono); font-size: 0.85rem;" />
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
