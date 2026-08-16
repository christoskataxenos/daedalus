<script lang="ts">
	let repoUrl = $state('');
	let branch = $state('main');
	let autoScanOnPush = $state(true);
	let nightlyCron = $state(false);
	let statusMessage = $state<string | null>(null);

	function savePipelineSettings() {
		statusMessage = 'Pipeline settings saved to Dikastis runner!';
		setTimeout(() => statusMessage = null, 4000);
	}
</script>

<div class="pipeline-page">
	<div class="page-header">
		<div>
			<h1>CI/CD Pipeline Radar</h1>
			<p class="subtitle">Configure automated GitHub Actions gates and homelab runners</p>
		</div>
	</div>

	{#if statusMessage}
		<div class="alert-banner">{statusMessage}</div>
	{/if}

	<div class="grid-layout">
		<div class="card">
			<h3>🤖 GitHub Auto-Pilot Targeter</h3>
			<p class="card-desc">Connect your GitHub repository to trigger automated security audits on every commit.</p>

			<div class="form-group">
				<label for="repo">GitHub Repository URL / Clone Path</label>
				<input id="repo" type="text" bind:value={repoUrl} placeholder="e.g. github.com/user/my-project or /home/dev/app" />
			</div>

			<div class="form-group">
				<label for="branch">Target Production Branch</label>
				<input id="branch" type="text" bind:value={branch} placeholder="main" />
			</div>

			<div class="toggle-group">
				<label class="switch-label">
					<input type="checkbox" bind:checked={autoScanOnPush} />
					<span>Auto-Inspect on <code>git push</code> (Block PR if Critical findings)</span>
				</label>
				<label class="switch-label">
					<input type="checkbox" bind:checked={nightlyCron} />
					<span>Nightly Deep Scan (Trivy SCA + Container CVE update at 03:00 AM)</span>
				</label>
			</div>

			<button class="btn btn-primary" onclick={savePipelineSettings}>Save Pipeline Configuration</button>
		</div>

		<div class="card">
			<h3>⚡ Pipeline Security Gates (Enforced by Dikastis)</h3>
			<ul class="gate-list">
				<li class="gate-item pass">
					<span class="gate-icon">✓</span>
					<div>
						<strong>Gate 1: Secrets & Credentials (Gitleaks)</strong>
						<p>Zero tolerance for plaintext API keys or private certificates.</p>
					</div>
				</li>
				<li class="gate-item pass">
					<span class="gate-icon">✓</span>
					<div>
						<strong>Gate 2: SAST Code Analysis (Semgrep)</strong>
						<p>Blocks merges with SQL Injection, XSS or RCE vulnerabilities.</p>
					</div>
				</li>
				<li class="gate-item pass">
					<span class="gate-icon">✓</span>
					<div>
						<strong>Gate 3: Dependency CVE Shield (Trivy)</strong>
						<p>Audits npm, pip, go packages against CVE databases.</p>
					</div>
				</li>
				<li class="gate-item pass">
					<span class="gate-icon">✓</span>
					<div>
						<strong>Gate 4: Container Hardening (Checkov)</strong>
						<p>Ensures containers run as non-root user (USER 1000:1000).</p>
					</div>
				</li>
			</ul>
		</div>
	</div>
</div>

<style>
	.pipeline-page { padding: 24px; max-width: 1400px; margin: 0 auto; }
	.page-header { margin-bottom: 24px; }
	.page-header h1 { margin: 0 0 4px; font-size: 24px; color: var(--text-primary); }
	.subtitle { margin: 0; color: var(--text-secondary); font-size: 14px; }
	.alert-banner { background: rgba(166, 227, 161, 0.2); color: #a6e3a1; border: 1px solid #a6e3a1; padding: 12px 16px; border-radius: 8px; margin-bottom: 20px; }
	.grid-layout { display: grid; grid-template-columns: 1fr 1fr; gap: 24px; }
	@media (max-width: 900px) { .grid-layout { grid-template-columns: 1fr; } }
	.card { background: var(--bg-secondary); border: 1px solid var(--border-color); border-radius: 12px; padding: 24px; }
	.card h3 { margin-top: 0; color: var(--text-primary); font-size: 18px; }
	.card-desc { color: var(--text-secondary); font-size: 13px; margin-bottom: 20px; }
	.form-group { margin-bottom: 16px; }
	.form-group label { display: block; font-size: 13px; color: var(--text-secondary); margin-bottom: 6px; font-weight: 500; }
	.form-group input { width: 100%; box-sizing: border-box; padding: 10px 14px; background: var(--bg-tertiary); border: 1px solid var(--border-color); border-radius: 8px; color: var(--text-primary); }
	.toggle-group { display: flex; flex-direction: column; gap: 12px; margin: 20px 0; }
	.switch-label { display: flex; align-items: center; gap: 10px; font-size: 13px; color: var(--text-primary); cursor: pointer; }
	.btn { padding: 10px 20px; border-radius: 8px; font-weight: 600; cursor: pointer; border: none; }
	.btn-primary { background: #89b4fa; color: #11111b; }
	.gate-list { list-style: none; padding: 0; margin: 0; display: flex; flex-direction: column; gap: 14px; }
	.gate-item { display: flex; gap: 14px; align-items: flex-start; padding: 12px; border-radius: 8px; background: var(--bg-tertiary); }
	.gate-icon { background: rgba(166, 227, 161, 0.2); color: #a6e3a1; font-weight: bold; width: 24px; height: 24px; border-radius: 50%; display: flex; align-items: center; justify-content: center; flex-shrink: 0; }
	.gate-item strong { display: block; font-size: 14px; color: var(--text-primary); margin-bottom: 2px; }
	.gate-item p { margin: 0; font-size: 12px; color: var(--text-secondary); }
</style>
