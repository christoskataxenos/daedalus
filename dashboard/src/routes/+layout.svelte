<script lang="ts">
	import { page } from '$app/stores';
	import '../app.css';
	let { children } = $props();
	let currentPath = $derived($page.url.pathname);

	// Collapsible Section State
	let secOpen = $state(true);
	let webOpen = $state(true);

	// Slim Sidebar state
	let isSlim = $state(false);
</script>

<div class="daedalus-layout">
	<!-- Arc Browser / Linear Style Floating Sidebar -->
	<aside class="sidebar-container" class:slim={isSlim}>
		<!-- Brand Identity Header -->
		<div class="sidebar-header">
			<div class="brand-glyph">
				<svg width="22" height="22" viewBox="0 0 100 100" fill="none">
					<defs>
						<linearGradient id="brandGrad" x1="0%" y1="0%" x2="100%" y2="100%">
							<stop offset="0%" stop-color="#00F2FE" />
							<stop offset="100%" stop-color="#0EA5E9" />
						</linearGradient>
					</defs>
					<path d="M50 5 L90 28 L90 72 L50 95 L10 72 L10 28 Z" stroke="url(#brandGrad)" stroke-width="5" stroke-linejoin="round" />
					<path d="M10 40 L30 51 L30 68" stroke="url(#brandGrad)" stroke-width="4.5" stroke-linecap="round" stroke-linejoin="round" />
					<path d="M90 40 L70 51 L70 68" stroke="url(#brandGrad)" stroke-width="4.5" stroke-linecap="round" stroke-linejoin="round" />
					<path d="M35 19 L50 11 L65 19 L65 30 L50 21 L35 30 Z" stroke="url(#brandGrad)" stroke-width="4.5" stroke-linejoin="round" />
					<path d="M50 5 L50 11" stroke="url(#brandGrad)" stroke-width="4.5" stroke-linecap="round" />
					<path d="M25 80 L50 95 L75 80" stroke="url(#brandGrad)" stroke-width="4.5" stroke-linejoin="round" />
					<path d="M50 28 L72 68 L28 68 Z" stroke="url(#brandGrad)" stroke-width="5" stroke-linejoin="round" />
					<path d="M50 42 L50 78" stroke="url(#brandGrad)" stroke-width="4.5" stroke-linecap="round" />
					<path d="M42 58 L50 46 L58 58" stroke="url(#brandGrad)" stroke-width="4.5" stroke-linecap="round" stroke-linejoin="round" />
				</svg>
			</div>
			{#if !isSlim}
				<div class="brand-text">
					<span class="brand-title">Daedalus</span>
					<span class="brand-subtitle">Architect Suite</span>
				</div>
			{/if}
			<button class="toggle-slim-btn" onclick={() => isSlim = !isSlim} title={isSlim ? 'Expand Sidebar' : 'Collapse Sidebar'}>
				<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" style="transform: {isSlim ? 'rotate(180deg)' : 'rotate(0deg)'}; transition: transform 0.2s ease;"><polyline points="15 18 9 12 15 6"></polyline></svg>
			</button>
		</div>

		<!-- Navigation Tree -->
		<nav class="sidebar-nav">
			<!-- Section 1: Overview -->
			<div class="nav-group">
				{#if !isSlim}
					<div class="group-header">Overview</div>
				{/if}
				<a href="/" class="nav-row" class:active={currentPath === '/'}>
					<span class="nav-icon">
						<svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="m3 9 9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"></path><polyline points="9 22 9 12 15 12 15 22"></polyline></svg>
					</span>
					{#if !isSlim}
						<span class="nav-label">System Cockpit</span>
					{/if}
				</a>
			</div>

			<!-- Section 2: Security & Hardening -->
			<div class="nav-group">
				{#if !isSlim}
					<button class="group-header group-toggle" onclick={() => secOpen = !secOpen}>
						<span>Security</span>
						<svg width="10" height="10" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" style="transform: {secOpen ? 'rotate(90deg)' : 'rotate(0deg)'}; transition: transform 0.2s ease;"><polyline points="9 18 15 12 9 6"></polyline></svg>
					</button>
				{/if}

				{#if secOpen || isSlim}
					<div class="group-items">
						<a href="/vulnerabilities" class="nav-row" class:active={currentPath.startsWith('/vulnerabilities')}>
							<span class="nav-icon">
								<svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"></path></svg>
							</span>
							{#if !isSlim}
								<span class="nav-label">Vulnerability Matrix</span>
							{/if}
						</a>
						<a href="/web-audit" class="nav-row" class:active={currentPath.startsWith('/web-audit')}>
							<span class="nav-icon">
								<svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"></circle><path d="M12 2a14.5 14.5 0 0 0 0 20 14.5 14.5 0 0 0 0-20"></path><path d="M2 12h20"></path></svg>
							</span>
							{#if !isSlim}
								<span class="nav-label">Dynamic DAST Radar</span>
							{/if}
						</a>
						<a href="/controls" class="nav-row" class:active={currentPath.startsWith('/controls')}>
							<span class="nav-icon">
								<svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><polyline points="20 6 9 17 4 12"></polyline></svg>
							</span>
							{#if !isSlim}
								<span class="nav-label">ISO 27001 Controls</span>
							{/if}
						</a>
						<a href="/pipeline" class="nav-row" class:active={currentPath.startsWith('/pipeline')}>
							<span class="nav-icon">
								<svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="4"></circle><line x1="1.05" y1="12" x2="7" y2="12"></line><line x1="17.01" y1="12" x2="22.96" y2="12"></line></svg>
							</span>
							{#if !isSlim}
								<span class="nav-label">CI/CD Automation</span>
							{/if}
						</a>
						<a href="/scans" class="nav-row" class:active={currentPath.startsWith('/scans')}>
							<span class="nav-icon">
								<svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"></path><polyline points="14 2 14 8 20 8"></polyline></svg>
							</span>
							{#if !isSlim}
								<span class="nav-label">Audit Logs</span>
							{/if}
						</a>
					</div>
				{/if}
			</div>

			<!-- Section 3: Web Intelligence -->
			<div class="nav-group">
				{#if !isSlim}
					<button class="group-header group-toggle" onclick={() => webOpen = !webOpen}>
						<span>Web Intelligence</span>
						<svg width="10" height="10" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" style="transform: {webOpen ? 'rotate(90deg)' : 'rotate(0deg)'}; transition: transform 0.2s ease;"><polyline points="9 18 15 12 9 6"></polyline></svg>
					</button>
				{/if}

				{#if webOpen || isSlim}
					<div class="group-items">
						<a href="/audit" class="nav-row" class:active={currentPath.startsWith('/audit')}>
							<span class="nav-icon">
								<svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"></circle><line x1="21" y1="21" x2="16.65" y2="16.65"></line></svg>
							</span>
							{#if !isSlim}
								<span class="nav-label">Technical SEO Audit</span>
							{/if}
						</a>
						<a href="/history" class="nav-row" class:active={currentPath.startsWith('/history')}>
							<span class="nav-icon">
								<svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"></circle><polyline points="12 6 12 12 16 14"></polyline></svg>
							</span>
							{#if !isSlim}
								<span class="nav-label">Crawl History</span>
							{/if}
						</a>
						<a href="/compare" class="nav-row" class:active={currentPath.startsWith('/compare')}>
							<span class="nav-icon">
								<svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M16 3h5v5"></path><path d="M4 20L21 3"></path><path d="M21 16v5h-5"></path><path d="M15 15l6 6"></path><path d="M4 4l5 5"></path></svg>
							</span>
							{#if !isSlim}
								<span class="nav-label">Compare Sites</span>
							{/if}
						</a>
					</div>
				{/if}
			</div>

			<!-- Section 4: System -->
			<div class="nav-group">
				{#if !isSlim}
					<div class="group-header">System</div>
				{/if}
				<a href="/settings" class="nav-row" class:active={currentPath.startsWith('/settings')}>
					<span class="nav-icon">
						<svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="3"></circle><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1 0 2.83 2 2 0 0 1-2.83 0l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-2 2 2 2 0 0 1-2-2v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83 0 2 2 0 0 1 0-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1-2-2 2 2 0 0 1 2-2h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 0-2.83 2 2 0 0 1 2.83 0l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 2-2 2 2 0 0 1 2 2v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 0 2 2 0 0 1 0 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 2 2 2 2 0 0 1-2 2h-.09a1.65 1.65 0 0 0-1.51 1z"></path></svg>
					</span>
					{#if !isSlim}
						<span class="nav-label">Engine Settings</span>
					{/if}
				</a>
			</div>
		</nav>

		<!-- Footer Telemetry Badge -->
		<div class="sidebar-footer">
			{#if !isSlim}
				<div class="engine-badge">
					<span class="engine-pulse"></span>
					<span class="engine-name">Active Engine</span>
				</div>
				<span class="engine-version">v1.0</span>
			{:else}
				<span class="engine-pulse" title="Active Engine v1.0"></span>
			{/if}
		</div>
	</aside>

	<!-- Main Execution Viewport -->
	<main class="main-viewport">
		{@render children()}
	</main>
</div>

<style>
	.sidebar-container {
		width: 250px;
		background: #0D1117;
		border-right: 1px solid rgba(255, 255, 255, 0.08);
		display: flex;
		flex-direction: column;
		padding: 1.75rem 1rem;
		position: sticky;
		top: 0;
		height: 100vh;
		z-index: 50;
		transition: width 0.2s cubic-bezier(0.16, 1, 0.3, 1);
		user-select: none;
	}

	.sidebar-container.slim {
		width: 72px;
		padding: 1.75rem 0.5rem;
		align-items: center;
	}

	.sidebar-header {
		display: flex;
		align-items: center;
		justify-content: space-between;
		padding: 0 0.5rem;
		margin-bottom: 2.25rem;
	}

	.sidebar-container.slim .sidebar-header {
		justify-content: center;
		padding: 0;
	}

	.brand-glyph {
		width: 32px;
		height: 32px;
		background: linear-gradient(135deg, #3B82F6 0%, #1D4ED8 100%);
		border-radius: 10px;
		display: flex;
		align-items: center;
		justify-content: center;
		color: #ffffff;
		box-shadow: 0 0 20px rgba(59, 130, 246, 0.35);
	}

	.brand-text {
		display: flex;
		flex-direction: column;
		flex: 1;
		margin-left: 0.75rem;
	}

	.brand-title {
		font-size: 0.95rem;
		font-weight: 550;
		color: #F1F5F9;
		letter-spacing: -0.3px;
		line-height: 1.2;
	}

	.brand-subtitle {
		font-size: 0.72rem;
		color: #94A3B8;
		font-weight: 350;
	}

	.toggle-slim-btn {
		background: transparent;
		border: none;
		color: #94A3B8;
		cursor: pointer;
		display: flex;
		align-items: center;
		justify-content: center;
		padding: 4px;
		border-radius: 6px;
		transition: color 0.15s ease;
	}

	.toggle-slim-btn:hover {
		color: #F1F5F9;
	}

	.sidebar-nav {
		display: flex;
		flex-direction: column;
		gap: 1.5rem;
		overflow-y: auto;
		flex: 1;
	}

	.nav-group {
		display: flex;
		flex-direction: column;
		gap: 3px;
	}

	.group-header {
		font-size: 0.7rem;
		font-weight: 500;
		color: #64748B;
		text-transform: uppercase;
		letter-spacing: 0.06em;
		padding: 0.35rem 0.75rem;
		display: flex;
		align-items: center;
		justify-content: space-between;
		width: 100%;
		border: none;
		background: transparent;
	}

	.group-toggle {
		cursor: pointer;
		transition: color 0.15s ease;
	}

	.group-toggle:hover {
		color: #CBD5E1;
	}

	.group-items {
		display: flex;
		flex-direction: column;
		gap: 3px;
	}

	.nav-row {
		display: flex;
		align-items: center;
		gap: 0.85rem;
		padding: 0.6rem 0.85rem;
		border-radius: 10px;
		font-size: 0.85rem;
		font-weight: 400;
		line-height: 1.5;
		color: #CBD5E1;
		transition: all 0.2s cubic-bezier(0.16, 1, 0.3, 1);
		position: relative;
	}

	.sidebar-container.slim .nav-row {
		justify-content: center;
		padding: 0.65rem;
	}

	.nav-row:hover {
		color: #F1F5F9;
		background: rgba(255, 255, 255, 0.05);
		transform: translateX(2px);
	}

	.sidebar-container.slim .nav-row:hover {
		transform: none;
	}

	.nav-row.active {
		color: #F1F5F9;
		background: #1E293B;
		font-weight: 500;
		box-shadow: 0 0 16px -4px rgba(59, 130, 246, 0.3);
	}

	.nav-row.active::before {
		content: '';
		position: absolute;
		left: 0;
		top: 25%;
		height: 50%;
		width: 2px;
		background: #3B82F6;
		border-radius: 2px;
		box-shadow: 0 0 8px #3B82F6;
	}

	.nav-icon {
		display: flex;
		align-items: center;
		justify-content: center;
		width: 18px;
		height: 18px;
		color: #CBD5E1;
		transition: all 0.2s ease;
	}

	.nav-row:hover .nav-icon {
		transform: translateX(1px);
		color: #F1F5F9;
	}

	.nav-row.active .nav-icon {
		color: #3B82F6;
	}

	.nav-label {
		letter-spacing: -0.2px;
	}

	.sidebar-footer {
		padding-top: 1.25rem;
		border-top: 1px solid rgba(255, 255, 255, 0.08);
		display: flex;
		justify-content: space-between;
		align-items: center;
		padding-left: 0.5rem;
		padding-right: 0.5rem;
	}

	.engine-badge {
		display: flex;
		align-items: center;
		gap: 0.5rem;
	}

	.engine-pulse {
		width: 6px;
		height: 6px;
		background-color: #10B981;
		border-radius: 50%;
		box-shadow: 0 0 10px #10B981;
	}

	.engine-name {
		font-size: 0.75rem;
		font-weight: 400;
		color: #94A3B8;
	}

	.engine-version {
		font-family: var(--font-mono);
		font-size: 0.72rem;
		color: #64748B;
		font-weight: 350;
	}
</style>
