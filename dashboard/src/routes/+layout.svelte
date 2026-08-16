<script lang="ts">
	import { page } from '$app/stores';
	import '../app.css';
	let { children } = $props();
	let currentPath = $derived($page.url.pathname);
</script>

<div class="daedalus-layout">
	<!-- Aerospace Titanium Sidebar -->
	<aside class="daedalus-sidebar">
		<div class="brand-section">
			<div class="brand-mark">D</div>
			<div class="brand-info">
				<span class="brand-name">Daedalus</span>
				<span class="brand-tagline">Architect Engineering Suite</span>
			</div>
		</div>

		<nav style="display: flex; flex-direction: column; overflow-y: auto; flex: 1;">
			<div class="nav-group-title">Central Command</div>
			<a href="/" class="nav-link-item" class:active={currentPath === '/'}>
				<span>System Cockpit</span>
			</a>

			<div class="nav-group-title">Security & Hardening</div>
			<a href="/vulnerabilities" class="nav-link-item" class:active={currentPath.startsWith('/vulnerabilities')}>
				<span>Vulnerability Matrix</span>
			</a>
			<a href="/web-audit" class="nav-link-item" class:active={currentPath.startsWith('/web-audit')}>
				<span>Dynamic DAST Radar</span>
			</a>
			<a href="/controls" class="nav-link-item" class:active={currentPath.startsWith('/controls')}>
				<span>ISO 27001 Compliance</span>
			</a>
			<a href="/pipeline" class="nav-link-item" class:active={currentPath.startsWith('/pipeline')}>
				<span>CI/CD Pipeline Gates</span>
			</a>
			<a href="/scans" class="nav-link-item" class:active={currentPath.startsWith('/scans')}>
				<span>Security Audit Logs</span>
			</a>

			<div class="nav-group-title">Web Visibility & Auditing</div>
			<a href="/audit" class="nav-link-item" class:active={currentPath.startsWith('/audit')}>
				<span>Site Architecture Audit</span>
			</a>
			<a href="/history" class="nav-link-item" class:active={currentPath.startsWith('/history')}>
				<span>Audit Telemetry History</span>
			</a>
			<a href="/compare" class="nav-link-item" class:active={currentPath.startsWith('/compare')}>
				<span>Comparative Intelligence</span>
			</a>

			<div class="nav-group-title">Configuration</div>
			<a href="/settings" class="nav-link-item" class:active={currentPath.startsWith('/settings')}>
				<span>Engine & AI Vault</span>
			</a>
		</nav>

		<div style="padding-top: 1.25rem; border-top: 1px solid var(--border-subtle); display: flex; justify-content: space-between; align-items: center;">
			<div style="display: flex; align-items: center; gap: 6px;">
				<span style="display: inline-block; width: 6px; height: 6px; background-color: var(--accent-primary); border-radius: 50%;"></span>
				<span style="font-family: var(--font-mono); font-size: 0.75rem; color: var(--text-secondary);">DAEDALUS CORE</span>
			</div>
			<span style="font-family: var(--font-mono); font-size: 0.75rem; color: var(--text-muted);">v1.0</span>
		</div>
	</aside>

	<!-- Main Execution Viewport -->
	<main class="main-viewport">
		{@render children()}
	</main>
</div>
