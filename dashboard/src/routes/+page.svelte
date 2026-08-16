<script lang="ts">
	let services = $state<any[]>([]);
	let loading = $state(true);
	
	let projectPath = $state('/home/christos/devops/daedalus');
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

	async function runUnifiedAudit(e: Event) {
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
				throw new Error(text || 'Unified audit execution failed');
			}

			auditResult = await res.json();
		} catch (err: any) {
			errorMsg = err.message || 'Error running audit';
		} finally {
			auditing = false;
		}
	}
</script>

<!-- Header View -->
<div style="margin-bottom: 2rem; display: flex; justify-content: space-between; align-items: flex-end; border-bottom: 1px solid var(--border-subtle); padding-bottom: 1.5rem;">
	<div>
		<div style="font-family: var(--font-mono); font-size: 0.8rem; color: var(--accent-cyan); margin-bottom: 0.25rem; letter-spacing: 0.05em; text-transform: uppercase;">
			System Cockpit & Telemetry
		</div>
		<h1 style="font-size: 2rem; font-weight: 700; letter-spacing: -0.03em; margin: 0;">Engineering Health Overview</h1>
	</div>
	<div style="display: flex; gap: 0.75rem;">
		<button class="btn-precision btn-secondary" onclick={fetchStatus}>Refresh Telemetry</button>
	</div>
</div>

<!-- Telemetry Summary Metric Cards -->
<div class="telemetry-grid">
	<div class="telemetry-card">
		<div class="telemetry-label">Security & Hardening Index</div>
		<div class="telemetry-value" style="color: var(--accent-primary);">96.4<span style="font-size: 1rem; color: var(--text-secondary); font-weight: 400;"> / 100</span></div>
		<div style="margin-top: 0.5rem; font-size: 0.8rem; color: var(--text-secondary);">0 Critical / 0 High vulnerabilities</div>
	</div>

	<div class="telemetry-card">
		<div class="telemetry-label">Technical Architecture & SEO</div>
		<div class="telemetry-value" style="color: var(--accent-cyan);">91.2<span style="font-size: 1rem; color: var(--text-secondary); font-weight: 400;"> / 100</span></div>
		<div style="margin-top: 0.5rem; font-size: 0.8rem; color: var(--text-secondary);">Defect density: 1.4 pts/page</div>
	</div>

	<div class="telemetry-card">
		<div class="telemetry-label">ISO 27001 Annex A Compliance</div>
		<div class="telemetry-value" style="color: var(--accent-amber);">93.5%</div>
		<div style="margin-top: 0.5rem; font-size: 0.8rem; color: var(--text-secondary);">87 of 93 controls implemented</div>
	</div>

	<div class="telemetry-card">
		<div class="telemetry-label">Unified Platform State</div>
		<div class="telemetry-value" style="color: var(--accent-primary); font-size: 1.6rem; margin-top: 0.35rem;">OPERATIONAL</div>
		<div style="margin-top: 0.5rem; font-size: 0.8rem; color: var(--text-secondary);">All inspection daemons active</div>
	</div>
</div>

<!-- Unified Engineering Audit Launcher -->
<div class="panel" style="margin-bottom: 2rem;">
	<div class="panel-header">
		<div>
			<h2 class="panel-title">Run Comprehensive Engineering Audit</h2>
			<p style="font-size: 0.85rem; color: var(--text-secondary); margin-top: 0.25rem;">
				Executes dual static code vulnerability analysis (SAST/SCA/Secrets/IaC) and live technical web crawler inspection simultaneously.
			</p>
		</div>
	</div>

	<form onsubmit={runUnifiedAudit} style="display: flex; flex-direction: column; gap: 1.25rem;">
		<div style="display: grid; grid-template-columns: 1fr 1fr; gap: 1.25rem;">
			<div>
				<label for="project-path-input" style="display: block; font-size: 0.8rem; font-weight: 600; color: var(--text-secondary); margin-bottom: 0.4rem;">Codebase Repository Path</label>
				<input id="project-path-input" type="text" bind:value={projectPath} placeholder="/path/to/project" style="width: 100%;" required />
			</div>
			<div>
				<label for="target-domain-input" style="display: block; font-size: 0.8rem; font-weight: 600; color: var(--text-secondary); margin-bottom: 0.4rem;">Live Target Production URL</label>
				<input id="target-domain-input" type="url" bind:value={targetUrl} placeholder="https://example.com" style="width: 100%;" required />
			</div>
		</div>

		<div style="display: flex; justify-content: flex-end; gap: 1rem; align-items: center;">
			<button type="submit" class="btn-precision" disabled={auditing}>
				{#if auditing}
					<span class="spinner" style="margin-right: 0.5rem;"></span> Running Comprehensive Audit...
				{:else}
					Launch Unified Audit
				{/if}
			</button>
		</div>

		{#if errorMsg}
			<div style="background-color: rgba(248, 81, 73, 0.1); border: 1px solid var(--accent-red); padding: 0.9rem; border-radius: var(--radius-sm); color: #ff7b72; font-size: 0.85rem;">
				{errorMsg}
			</div>
		{/if}
	</form>

	{#if auditResult}
		<div style="margin-top: 1.75rem; padding-top: 1.75rem; border-top: 1px solid var(--border-subtle);">
			<h3 style="font-size: 1rem; font-weight: 600; margin-bottom: 1rem;">Audit Assessment Metrics</h3>
			<div style="display: grid; grid-template-columns: repeat(3, 1fr); gap: 1.25rem; text-align: center;">
				<div class="panel" style="background-color: var(--bg-surface);">
					<div style="font-family: var(--font-mono); font-size: 2.2rem; font-weight: 700; color: var(--accent-primary);">{auditResult.overall_grade}</div>
					<div style="font-size: 0.8rem; color: var(--text-secondary); margin-top: 0.25rem;">Overall Architecture Rating ({auditResult.overall_score}/100)</div>
				</div>
				<div class="panel" style="background-color: var(--bg-surface);">
					<div style="font-family: var(--font-mono); font-size: 2.2rem; font-weight: 700; color: var(--accent-cyan);">{auditResult.security_grade}</div>
					<div style="font-size: 0.8rem; color: var(--text-secondary); margin-top: 0.25rem;">Security Integrity Health ({auditResult.security_score}/100)</div>
				</div>
				<div class="panel" style="background-color: var(--bg-surface);">
					<div style="font-family: var(--font-mono); font-size: 2.2rem; font-weight: 700; color: var(--accent-amber);">{auditResult.seo_grade}</div>
					<div style="font-size: 0.8rem; color: var(--text-secondary); margin-top: 0.25rem;">Technical Web Compliance ({auditResult.seo_score}/100)</div>
				</div>
			</div>
		</div>
	{/if}
</div>
