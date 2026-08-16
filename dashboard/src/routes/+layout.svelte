<script lang="ts">
	import { page } from '$app/stores';
	import '../app.css';
	let { children } = $props();
	let currentPath = $derived($page.url.pathname);

	let secExpanded = $state(true);
	let webExpanded = $state(true);
</script>

<div class="daedalus-layout">
	<!-- Arc Browser Style Floating Glass Sidebar -->
	<aside class="daedalus-sidebar">
		<div class="brand-section">
			<div class="brand-mark">D</div>
			<div class="brand-info">
				<span class="brand-name">Daedalus</span>
				<span class="brand-tagline">Architect Engineering Suite</span>
			</div>
		</div>

		<nav style="display: flex; flex-direction: column; overflow-y: auto; flex: 1; padding-right: 4px;">
			<div class="nav-section-title">
				<span>Overview</span>
			</div>
			<a href="/" class="nav-item" class:active={currentPath === '/'}>
				<span class="nav-icon">
					<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m3 9 9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"></path><polyline points="9 22 9 12 15 12 15 22"></polyline></svg>
				</span>
				<span>System Cockpit</span>
			</a>

			<!-- Collapsible Security Group -->
			<div class="nav-section-title" style="margin-top: 1rem; cursor: pointer;" onclick={() => secExpanded = !secExpanded}>
				<span>Security & Hardening</span>
				<svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="transform: {secExpanded ? 'rotate(90deg)' : 'rotate(0deg)'}; transition: transform 0.2s ease;"><polyline points="9 18 15 12 9 6"></polyline></svg>
			</div>
			{#if secExpanded}
				<div style="display: flex; flex-direction: column; gap: 2px;">
					<a href="/vulnerabilities" class="nav-item" class:active={currentPath.startsWith('/vulnerabilities')}>
						<span class="nav-icon">
							<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"></path></svg>
						</span>
						<span>Vulnerability Matrix</span>
					</a>
					<a href="/web-audit" class="nav-item" class:active={currentPath.startsWith('/web-audit')}>
						<span class="nav-icon">
							<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"></circle><path d="M12 2a14.5 14.5 0 0 0 0 20 14.5 14.5 0 0 0 0-20"></path><path d="M2 12h20"></path></svg>
						</span>
						<span>Dynamic DAST Radar</span>
					</a>
					<a href="/controls" class="nav-item" class:active={currentPath.startsWith('/controls')}>
						<span class="nav-icon">
							<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="20 6 9 17 4 12"></polyline></svg>
						</span>
						<span>ISO 27001 Controls</span>
					</a>
					<a href="/pipeline" class="nav-item" class:active={currentPath.startsWith('/pipeline')}>
						<span class="nav-icon">
							<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="4"></circle><line x1="1.05" y1="12" x2="7" y2="12"></line><line x1="17.01" y1="12" x2="22.96" y2="12"></line></svg>
						</span>
						<span>CI/CD Automation</span>
					</a>
					<a href="/scans" class="nav-item" class:active={currentPath.startsWith('/scans')}>
						<span class="nav-icon">
							<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"></path><polyline points="14 2 14 8 20 8"></polyline></svg>
						</span>
						<span>Audit Logs</span>
					</a>
				</div>
			{/if}

			<!-- Collapsible SEO Group -->
			<div class="nav-section-title" style="margin-top: 1rem; cursor: pointer;" onclick={() => webExpanded = !webExpanded}>
				<span>Web & Architecture</span>
				<svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="transform: {webExpanded ? 'rotate(90deg)' : 'rotate(0deg)'}; transition: transform 0.2s ease;"><polyline points="9 18 15 12 9 6"></polyline></svg>
			</div>
			{#if webExpanded}
				<div style="display: flex; flex-direction: column; gap: 2px;">
					<a href="/audit" class="nav-item" class:active={currentPath.startsWith('/audit')}>
						<span class="nav-icon">
							<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"></circle><line x1="21" y1="21" x2="16.65" y2="16.65"></line></svg>
						</span>
						<span>Technical SEO Audit</span>
					</a>
					<a href="/history" class="nav-item" class:active={currentPath.startsWith('/history')}>
						<span class="nav-icon">
							<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"></circle><polyline points="12 6 12 12 16 14"></polyline></svg>
						</span>
						<span>Crawl History</span>
					</a>
					<a href="/compare" class="nav-item" class:active={currentPath.startsWith('/compare')}>
						<span class="nav-icon">
							<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M16 3h5v5"></path><path d="M4 20L21 3"></path><path d="M21 16v5h-5"></path><path d="M15 15l6 6"></path><path d="M4 4l5 5"></path></svg>
						</span>
						<span>Compare Sites</span>
					</a>
				</div>
			{/if}

			<div class="nav-section-title" style="margin-top: 1rem;">
				<span>System</span>
			</div>
			<a href="/settings" class="nav-item" class:active={currentPath.startsWith('/settings')}>
				<span class="nav-icon">
					<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="3"></circle><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1 0 2.83 2 2 0 0 1-2.83 0l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-2 2 2 2 0 0 1-2-2v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83 0 2 2 0 0 1 0-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1-2-2 2 2 0 0 1 2-2h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 0-2.83 2 2 0 0 1 2.83 0l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 2-2 2 2 0 0 1 2 2v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 0 2 2 0 0 1 0 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 2 2 2 2 0 0 1-2 2h-.09a1.65 1.65 0 0 0-1.51 1z"></path></svg>
				</span>
				<span>Engine Settings</span>
			</a>
		</nav>

		<div style="padding-top: 1rem; border-top: 1px solid var(--border-glass); display: flex; justify-content: space-between; align-items: center;">
			<div style="display: flex; align-items: center; gap: 8px;">
				<span style="display: inline-block; width: 6px; height: 6px; background-color: var(--accent-emerald); border-radius: 50%; box-shadow: 0 0 8px var(--accent-emerald);"></span>
				<span style="font-size: 0.75rem; font-weight: 500; color: var(--text-muted);">Active Engine</span>
			</div>
			<span style="font-family: var(--font-mono); font-size: 0.75rem; color: var(--text-faint);">v1.0</span>
		</div>
	</aside>

	<!-- Main Viewport -->
	<main class="main-viewport">
		{@render children()}
	</main>
</div>
