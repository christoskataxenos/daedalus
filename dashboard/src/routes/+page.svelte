<script lang="ts">
	let services = $state<any[]>([]);
	let loading = $state(true);
	
	let projectPath = $state('/home/christos/devops/arachne');
	let targetUrl = $state('https://christoskataxenos.com');
	let auditing = $state(false);
	let auditResult = $state<any | null>(null);
	let errorMsg = $state('');

	async function fetchStatus() {
		try {
			const res = await fetch('/api/v1/status');
			if (res.ok) {
				const data = await res.json();
				services = data.services || [];
			}
		} catch (e) {
			console.error(e);
		} finally {
			loading = false;
		}
	}

	$effect(() => {
		fetchStatus();
		const timer = setInterval(fetchStatus, 3000);
		return () => clearInterval(timer);
	});

	async function runDualAudit(e: Event) {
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
				throw new Error(text || 'Dual audit failed to execute');
			}

			auditResult = await res.json();
		} catch (err: any) {
			errorMsg = err.message || 'Error running audit';
		} finally {
			auditing = false;
		}
	}
</script>

<div style="margin-bottom: 2.5rem; display: flex; justify-content: space-between; align-items: center; flex-wrap: wrap; gap: 1rem;">
	<div>
		<h1 style="font-size: 2.2rem; margin-bottom: 0.5rem;">Daedalus Suite Overview</h1>
		<p style="color: var(--text-muted); font-size: 1.05rem;">Unified Command Center for Greek Mythology DevSecOps & Growth Tools</p>
	</div>
</div>

<!-- Supervised Services Matrix -->
<div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(320px, 1fr)); gap: 1.5rem; margin-bottom: 2.5rem;">
	{#each services as svc}
		<div class="card" style="border-top: 3px solid {svc.running ? 'var(--accent-primary)' : 'var(--color-critical)'};">
			<div style="display: flex; justify-content: space-between; align-items: flex-start; margin-bottom: 1rem;">
				<div>
					<h3 style="margin-bottom: 0.25rem;">{svc.name}</h3>
					<span style="font-size: 0.85rem; color: var(--text-muted);">Port :{svc.port}</span>
				</div>
				<span class="badge {svc.running ? 'healthy' : 'offline'}">
					{svc.running ? 'Running' : 'Offline'}
				</span>
			</div>
			<p style="font-size: 0.9rem; color: var(--text-muted); margin-bottom: 1.25rem;">
				{svc.port === 8080 ? 'SAST, SCA, Secrets detection, Container scanning and ISO 27001 evidence.' : 'Crawling, defect density scoring, competitor comparison, and AI studies.'}
			</p>
			<a href="http://localhost:{svc.port}" target="_blank" class="btn btn-secondary" style="width: 100%; text-align: center;">
				Open Dashboard (:{svc.port})
			</a>
		</div>
	{/each}
</div>

<!-- Unified One-Click Dual Audit -->
<div class="card" style="margin-bottom: 2.5rem; background: linear-gradient(145deg, var(--bg-card) 0%, #0d1525 100%);">
	<h2 style="margin-bottom: 0.5rem; font-size: 1.4rem;">One-Click Dual Audit (Security + SEO)</h2>
	<p style="color: var(--text-muted); margin-bottom: 1.5rem; font-size: 0.95rem;">
		Run a simultaneous deep code vulnerability audit with Dikastis and live web technical SEO crawl with Arachne.
	</p>

	<form onsubmit={runDualAudit} style="display: flex; flex-direction: column; gap: 1.25rem;">
		<div style="display: grid; grid-template-columns: 1fr 1fr; gap: 1.25rem;">
			<div>
				<label style="display: block; margin-bottom: 0.5rem; font-size: 0.9rem; color: var(--text-muted);">Project Code Path (for Dikastis SAST/SCA)</label>
				<input type="text" bind:value={projectPath} placeholder="/path/to/project" style="width: 100%;" required />
			</div>
			<div>
				<label style="display: block; margin-bottom: 0.5rem; font-size: 0.9rem; color: var(--text-muted);">Target Domain URL (for Arachne SEO Crawl)</label>
				<input type="url" bind:value={targetUrl} placeholder="https://example.com" style="width: 100%;" required />
			</div>
		</div>

		<div style="display: flex; justify-content: flex-end;">
			<button type="submit" class="btn" style="padding: 0.8rem 2rem; font-size: 1.05rem;" disabled={auditing}>
				{#if auditing}
					<span class="spinner" style="margin-right: 0.75rem;"></span> Running Dual Audit...
				{:else}
					Launch Dual Audit
				{/if}
			</button>
		</div>

		{#if errorMsg}
			<div style="background: rgba(239, 68, 68, 0.1); border: 1px solid var(--color-critical); padding: 1rem; border-radius: 6px; color: #fca5a5;">
				{errorMsg}
			</div>
		{/if}
	</form>

	{#if auditResult}
		<div style="margin-top: 2rem; padding-top: 2rem; border-top: 1px solid rgba(255,255,255,0.08);">
			<h3 style="margin-bottom: 1rem;">Audit Results</h3>
			<div style="display: grid; grid-template-columns: repeat(3, 1fr); gap: 1.5rem; text-align: center;">
				<div class="card" style="background: rgba(0,0,0,0.2);">
					<div style="font-size: 2rem; font-weight: bold; color: var(--accent-primary);">{auditResult.overall_grade}</div>
					<div style="color: var(--text-muted); font-size: 0.85rem;">Overall Suite Grade ({auditResult.overall_score}/100)</div>
				</div>
				<div class="card" style="background: rgba(0,0,0,0.2);">
					<div style="font-size: 2rem; font-weight: bold; color: var(--accent-secondary);">{auditResult.security_grade}</div>
					<div style="color: var(--text-muted); font-size: 0.85rem;">Dikastis Security Health ({auditResult.security_score}/100)</div>
				</div>
				<div class="card" style="background: rgba(0,0,0,0.2);">
					<div style="font-size: 2rem; font-weight: bold; color: var(--color-medium);">{auditResult.seo_grade}</div>
					<div style="color: var(--text-muted); font-size: 0.85rem;">Arachne Technical SEO ({auditResult.seo_score}/100)</div>
				</div>
			</div>
		</div>
	{/if}
</div>
