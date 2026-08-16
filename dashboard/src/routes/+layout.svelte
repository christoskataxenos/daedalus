<script lang="ts">
	import { page } from '$app/stores';
	import '../app.css';
	let { children } = $props();
</script>

<div class="layout-container">
	<aside class="sidebar">
		<div class="sidebar-logo">
			<span>Daedalus</span>
		</div>
		<div style="margin-bottom: 2rem; color: var(--text-muted); font-size: 0.85rem; padding-left: 0.5rem;">
			DevSecOps & Web Growth Suite
		</div>

		<nav class="nav-links">
			<div style="font-size: 0.75rem; text-transform: uppercase; color: var(--text-muted); padding: 0.5rem 0.5rem 0.25rem; font-weight: 700; letter-spacing: 0.05em;">Command & Overview</div>
			<a href="/" class="nav-link" class:active={$page.url.pathname === '/'}>
				<span>Overview & Cockpit</span>
			</a>

			<div style="font-size: 0.75rem; text-transform: uppercase; color: var(--text-muted); padding: 0.75rem 0.5rem 0.25rem; font-weight: 700; letter-spacing: 0.05em;">Security & Compliance</div>
			<a href="/vulnerabilities" class="nav-link" class:active={$page.url.pathname.startsWith('/vulnerabilities')}>
				<span>Vulnerability Radar</span>
			</a>
			<a href="/web-audit" class="nav-link" class:active={$page.url.pathname.startsWith('/web-audit')}>
				<span>Live Web DAST</span>
			</a>
			<a href="/controls" class="nav-link" class:active={$page.url.pathname.startsWith('/controls')}>
				<span>ISO 27001 Controls</span>
			</a>
			<a href="/pipeline" class="nav-link" class:active={$page.url.pathname.startsWith('/pipeline')}>
				<span>CI/CD Gateways</span>
			</a>
			<a href="/scans" class="nav-link" class:active={$page.url.pathname.startsWith('/scans')}>
				<span>Security Scan Logs</span>
			</a>

			<div style="font-size: 0.75rem; text-transform: uppercase; color: var(--text-muted); padding: 0.75rem 0.5rem 0.25rem; font-weight: 700; letter-spacing: 0.05em;">Technical SEO & Crawling</div>
			<a href="/audit" class="nav-link" class:active={$page.url.pathname.startsWith('/audit')}>
				<span>SEO Audit Report</span>
			</a>
			<a href="/history" class="nav-link" class:active={$page.url.pathname.startsWith('/history')}>
				<span>SEO History</span>
			</a>
			<a href="/compare" class="nav-link" class:active={$page.url.pathname.startsWith('/compare')}>
				<span>Competitor Compare</span>
			</a>

			<div style="font-size: 0.75rem; text-transform: uppercase; color: var(--text-muted); padding: 0.75rem 0.5rem 0.25rem; font-weight: 700; letter-spacing: 0.05em;">System & AI Vault</div>
			<a href="/settings" class="nav-link" class:active={$page.url.pathname.startsWith('/settings')}>
				<span>Settings & AI Vault</span>
			</a>
		</nav>

		<div style="margin-top: auto; padding: 1rem; border-top: 1px solid rgba(255,255,255,0.05); font-size: 0.8rem; color: var(--text-muted);">
			Daedalus Unified Suite v1.0.0
		</div>
	</aside>

	<main class="main-content">
		{@render children()}
	</main>
</div>
