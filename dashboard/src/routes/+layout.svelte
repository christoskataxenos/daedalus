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
			<a href="/" class="nav-link" class:active={$page.url.pathname === '/'}>
				<span>Master Overview</span>
			</a>
			<a href="http://localhost:8080" target="_blank" class="nav-link">
				<span>Dikastis (Security :8080) ↗</span>
			</a>
			<a href="http://localhost:8090" target="_blank" class="nav-link">
				<span>Arachne (SEO :8090) ↗</span>
			</a>
		</nav>

		<div style="margin-top: auto; padding: 1rem; border-top: 1px solid rgba(255,255,255,0.05); font-size: 0.8rem; color: var(--text-muted);">
			Daedalus Gateway v1.0.0<br/>
			Port: 8000
		</div>
	</aside>

	<main class="main-content">
		{@render children()}
	</main>
</div>
