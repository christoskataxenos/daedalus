<script lang="ts">
	import { dismiss } from '$lib/interaction';
	import { onMount } from 'svelte';
	import { formatDate } from '$lib';

	interface HeaderCheck {
		header: string;
		value: string;
		status: 'passed' | 'warning' | 'failed';
		severity: string;
		description: string;
		remediation: string;
	}

	interface TLSSummary {
		supported: boolean;
		version: string;
		cipher_suite: string;
		issuer: string;
		subject: string;
		expires_at: string;
		days_remaining: number;
		is_expired: boolean;
		expiring_soon: boolean;
	}

	interface CookieCheck {
		name: string;
		secure: boolean;
		http_only: boolean;
		same_site: string;
		status: string;
	}

	interface WebAuditResult {
		target_url: string;
		final_url: string;
		status_code: number;
		grade: string;
		score: number;
		passed_count: number;
		warning_count: number;
		failed_count: number;
		tls: TLSSummary;
		headers: HeaderCheck[];
		cookies: CookieCheck[];
		server_header: string;
		audited_at: string;
	}

	let targetUrl = $state('https://');
	let isAuditing = $state(false);
	let auditResult = $state<WebAuditResult | null>(null);
	let auditError = $state<string | null>(null);

	// AI Remediation Config State
	let aiConfigModal = $state(false);
	let aiConfigLoading = $state(false);
	let aiConfigText = $state<string | null>(null);
	let serverType = $state<'nginx' | 'caddy' | 'apache' | 'nextjs' | 'cloudflare'>('nginx');

	const quickPresets = [
		'https://github.com',
		'https://cloudflare.com',
		'https://google.com',
		'https://news.ycombinator.com'
	];

	function setTarget(url: string) {
		targetUrl = url;
		runAudit();
	}

	async function runAudit() {
		const cleanUrl = targetUrl.trim();
		if (!cleanUrl || cleanUrl === 'https://') {
			auditError = 'Please enter a valid website URL (e.g. https://example.com)';
			return;
		}

		try {
			isAuditing = true;
			auditError = null;
			auditResult = null;

			const res = await fetch('/api/v1/webaudit/scan', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ target_url: cleanUrl, url: cleanUrl })
			});

			if (!res.ok) {
				const txt = await res.text();
				throw new Error(txt || 'Live Web Audit failed');
			}

			auditResult = await res.json();
		} catch (err) {
			auditError = err instanceof Error ? err.message : 'Error executing web audit';
		} finally {
			isAuditing = false;
		}
	}

	async function generateAIServerConfig() {
		if (!auditResult) return;
		const apiKey = localStorage.getItem('dikastis_nvidia_key') || '';
		const model = localStorage.getItem('dikastis_model') || 'meta/llama-3.3-70b-instruct';

		if (!apiKey) {
			alert('Please configure your NVIDIA API Key in Settings first to generate AI Server Configs.');
			return;
		}

		try {
			aiConfigModal = true;
			aiConfigLoading = true;
			aiConfigText = null;

			const failedHeaders = (auditResult.headers || [])
				.filter(h => h.status === 'failed' || h.status === 'warning')
				.map(h => `- ${h.header}: ${h.remediation}`)
				.join('\n');

			const prompt = `You are a Senior Infrastructure Security Engineer.
The live website "${auditResult.target_url}" was evaluated with Security Score ${auditResult.score}/100 (Grade ${auditResult.grade}).

Identified Header Vulnerabilities / Missing Directives:
${failedHeaders}

Generate an exact, hardened HTTP Security Headers configuration file for: ${serverType.toUpperCase()}.
Include:
1. Strict-Transport-Security (HSTS)
2. Content-Security-Policy (CSP)
3. X-Frame-Options: DENY
4. X-Content-Type-Options: nosniff
5. Referrer-Policy: strict-origin-when-cross-origin
6. Permissions-Policy
7. Server token suppression

Format output as a clean configuration snippet with comments on how to apply.`;

			const res = await fetch('/api/v1/ai/analyze', {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json',
					'Authorization': apiKey
				},
				body: JSON.stringify({
					model: model,
					rule_id: `WEB-CONFIG-${serverType.toUpperCase()}`,
					severity: 'HIGH',
					file_path: `${serverType}.conf`,
					line_start: 1,
					message: prompt,
					code_snippet: failedHeaders
				})
			});

			if (!res.ok) throw new Error('Failed to generate AI config');
			const data = await res.json();
			aiConfigText = data.choices?.[0]?.message?.content || 'Empty configuration generated.';
		} catch (err) {
			aiConfigText = `Error generating config: ${err instanceof Error ? err.message : 'Unknown error'}`;
		} finally {
			aiConfigLoading = false;
		}
	}

	function downloadJSON() {
		if (!auditResult) return;
		const blob = new Blob([JSON.stringify(auditResult, null, 2)], { type: 'application/json' });
		const url = URL.createObjectURL(blob);
		const a = document.createElement('a');
		a.href = url;
		a.download = `web-audit-${new URL(auditResult.target_url).hostname}.json`;
		a.click();
		URL.revokeObjectURL(url);
	}
</script>

<div class="web-audit-page">
	<div class="page-header">
		<div>
			<div class="meta-label">DYNAMIC SECURITY ANALYSIS</div>
			<h1 class="page-title">Live Web Radar</h1>
			<p class="page-subtitle">Passive DAST inspection for active endpoints: HTTP headers, TLS/SSL certificates, cookies, and transport security.</p>
		</div>
	</div>

	<!-- TARGET INPUT HERO -->
	<div class="glass-ambient-card input-hero-card">
		<div class="input-row">
			<div class="url-input-container">
				<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" class="url-icon"><circle cx="12" cy="12" r="10"></circle><line x1="2" y1="12" x2="22" y2="12"></line><path d="M12 2a15.3 15.3 0 0 1 4 10 15.3 15.3 0 0 1-4 10 15.3 15.3 0 0 1-4-10 15.3 15.3 0 0 1 4-10z"></path></svg>
				<input 
					type="url" 
					bind:value={targetUrl} 
					placeholder="https://example.com" 
					onkeydown={(e) => e.key === 'Enter' && runAudit()}
				/>
			</div>
			<button class="btn-primary-glow" onclick={runAudit} disabled={isAuditing}>
				{#if isAuditing}
					<span class="spinner" style="margin-right: 8px;"></span>
					<span>Auditing Target...</span>
				{:else}
					<span>Audit Live Endpoint</span>
				{/if}
			</button>
		</div>

		<div class="presets-row">
			<span class="preset-label">Quick Presets:</span>
			{#each quickPresets as qp}
				<button class="preset-btn" onclick={() => setTarget(qp)}>{qp.replace('https://', '')}</button>
			{/each}
		</div>
	</div>

	{#if auditError}
		<div class="error-banner">
			<span>{auditError}</span>
		</div>
	{/if}

	{#if isAuditing}
		<div class="empty-state-box">
			<span class="spinner" style="width: 28px; height: 28px;"></span>
			<h3>Probing Live Target: {targetUrl}</h3>
			<p>Inspecting TLS handshake, security headers, cookie attributes, and transport enforcement...</p>
		</div>
	{:else if auditResult}
		<!-- AUDIT RESULTS COCKPIT -->
		<div class="results-cockpit">
			<!-- TOP SCORECARD ROW -->
			<div class="scorecard-grid">
				<!-- GRADE CARD -->
				<div class="score-card-horizontal">
					<div style="display: flex; align-items: center; gap: 1.5rem;">
						<div class="circular-grade">
							<span class="grade-text">{auditResult.grade}</span>
						</div>
						<div>
							<h3 style="font-size: 1.15rem; font-weight: 550; color: var(--text-bright); margin-bottom: 0.25rem;">Security Posture Grade</h3>
							<p style="font-size: 0.85rem; color: var(--text-muted);">
								Score: <strong style="color: var(--text-bright);">{auditResult.score}/100</strong> • Status: <strong style="color: var(--text-bright);">{auditResult.status_code} OK</strong>
							</p>
						</div>
					</div>
					<div style="display: flex; gap: 0.5rem;">
						<button class="btn-secondary-glass" onclick={generateAIServerConfig}>
							Generate Hardening Config
						</button>
						<button class="btn-secondary-glass" onclick={downloadJSON}>
							Export JSON
						</button>
					</div>
				</div>

				<!-- TELEMETRY STATS -->
				<div class="stats-row">
					<div class="stat-pill pass">
						<span class="val">{auditResult.passed_count}</span>
						<span class="lbl">Passed Checks</span>
					</div>
					<div class="stat-pill warn">
						<span class="val">{auditResult.warning_count}</span>
						<span class="lbl">Warnings</span>
					</div>
					<div class="stat-pill fail">
						<span class="val">{auditResult.failed_count}</span>
						<span class="lbl">Failed Checks</span>
					</div>
				</div>
			</div>

			<!-- TLS / CERTIFICATE CARD -->
			<div class="glass-ambient-card">
				<div class="card-sec-header">
					<h3>SSL / TLS Transport Layer</h3>
					{#if auditResult.tls.supported}
						<span class="status-badge pass">{auditResult.tls.version} Active</span>
					{:else}
						<span class="status-badge fail">Insecure Connection</span>
					{/if}
				</div>

				{#if auditResult.tls.supported}
					<div class="tls-meta-grid">
						<div class="meta-item">
							<span class="meta-lbl">Subject</span>
							<span class="meta-val">{auditResult.tls.subject || 'N/A'}</span>
						</div>
						<div class="meta-item">
							<span class="meta-lbl">Issuer</span>
							<span class="meta-val">{auditResult.tls.issuer || 'N/A'}</span>
						</div>
						<div class="meta-item">
							<span class="meta-lbl">Cipher Suite</span>
							<span class="meta-val font-mono">{auditResult.tls.cipher_suite || 'N/A'}</span>
						</div>
						<div class="meta-item">
							<span class="meta-lbl">Validity & Expiration</span>
							<span class="meta-val">{formatDate(auditResult.tls.expires_at)} ({auditResult.tls.days_remaining} days remaining)</span>
						</div>
					</div>
				{/if}
			</div>

			<!-- HTTP SECURITY HEADERS BREAKDOWN -->
			<div class="glass-ambient-card">
				<div class="card-sec-header">
					<h3>HTTP Security Headers ({auditResult.headers.length} Checked)</h3>
				</div>

				<div class="headers-list">
					{#each auditResult.headers as h}
						<div class="finding-row status-{h.status}">
							<div style="display: flex; flex-direction: column; gap: 0.25rem; flex: 1;">
								<div style="display: flex; align-items: center; gap: 0.75rem;">
									<span class="status-badge {h.status}">{h.status.toUpperCase()}</span>
									<strong style="font-size: 0.95rem; color: var(--text-bright); font-family: var(--font-mono);">{h.header}</strong>
								</div>
								<span style="font-size: 0.84rem; color: var(--text-muted);">{h.description}</span>
								{#if h.value}
									<span class="code-box font-mono" style="margin-top: 0.35rem; font-size: 0.78rem;">{h.value}</span>
								{/if}
								{#if h.remediation && h.status !== 'passed'}
									<span style="font-size: 0.8rem; color: #FB923C; margin-top: 0.25rem;">Remediation: {h.remediation}</span>
								{/if}
							</div>
						</div>
					{/each}
				</div>
			</div>

			<!-- COOKIE FLAGS -->
			{#if auditResult.cookies && auditResult.cookies.length > 0}
				<div class="glass-ambient-card">
					<div class="card-sec-header">
						<h3>Cookie Security Flags ({auditResult.cookies.length} Cookies)</h3>
					</div>
					<div class="cookie-grid">
						{#each auditResult.cookies as cookie}
							<div class="finding-row">
								<div>
									<strong style="font-size: 0.9rem; color: var(--text-bright);">{cookie.name}</strong>
									<div style="display: flex; gap: 0.5rem; margin-top: 0.4rem;">
										<span class="status-badge {cookie.secure ? 'pass' : 'fail'}">Secure: {cookie.secure ? 'YES' : 'NO'}</span>
										<span class="status-badge {cookie.http_only ? 'pass' : 'fail'}">HttpOnly: {cookie.http_only ? 'YES' : 'NO'}</span>
										<span class="status-badge warn">SameSite: {cookie.same_site || 'None'}</span>
									</div>
								</div>
							</div>
						{/each}
					</div>
				</div>
			{/if}
		</div>
	{/if}
</div>

<!-- Hardening Config Drawer -->
{#if aiConfigModal}
	<div class="slideover-overlay" use:dismiss={() => aiConfigModal = false}>
		<div class="slideover-panel" style="max-width: 720px;">
			<div class="drawer-header">
				<div>
					<h2 class="drawer-title">Hardened Server Configuration</h2>
					<p style="font-size: 0.85rem; color: var(--text-muted); margin-top: 0.25rem;">Generated server directives to enforce missing headers</p>
				</div>
				<button class="btn-secondary-glass" onclick={() => aiConfigModal = false}>✕</button>
			</div>

			<div class="drawer-body">
				<div class="segmented-control" style="width: 100%; justify-content: space-between;">
					<button class="segment-btn" class:active={serverType === 'nginx'} onclick={() => { serverType = 'nginx'; generateAIServerConfig(); }}>NGINX</button>
					<button class="segment-btn" class:active={serverType === 'caddy'} onclick={() => { serverType = 'caddy'; generateAIServerConfig(); }}>Caddy</button>
					<button class="segment-btn" class:active={serverType === 'apache'} onclick={() => { serverType = 'apache'; generateAIServerConfig(); }}>Apache</button>
					<button class="segment-btn" class:active={serverType === 'nextjs'} onclick={() => { serverType = 'nextjs'; generateAIServerConfig(); }}>Next.js</button>
					<button class="segment-btn" class:active={serverType === 'cloudflare'} onclick={() => { serverType = 'cloudflare'; generateAIServerConfig(); }}>Cloudflare</button>
				</div>

				{#if aiConfigLoading}
					<div class="empty-state-box">
						<span class="spinner"></span>
						<p>Synthesizing hardened {serverType.toUpperCase()} configuration...</p>
					</div>
				{:else if aiConfigText}
					<pre class="code-box-full"><code>{aiConfigText}</code></pre>
				{/if}
			</div>
		</div>
	</div>
{/if}

<style>
	.web-audit-page {
		display: flex;
		flex-direction: column;
		gap: 2rem;
		max-width: 1200px;
	}

	.page-header {
		display: flex;
		flex-direction: column;
	}

	.meta-label {
		font-size: 0.75rem;
		color: #60A5FA;
		font-weight: 500;
		letter-spacing: 0.06em;
		margin-bottom: 0.25rem;
	}

	.page-title {
		font-size: 2.25rem;
		font-weight: 550;
		color: #F1F5F9;
		letter-spacing: -0.035em;
		margin: 0 0 0.4rem;
	}

	.page-subtitle {
		font-size: 0.95rem;
		color: #94A3B8;
		font-weight: 350;
		margin: 0;
	}

	.input-hero-card {
		padding: 2rem 2.5rem;
		display: flex;
		flex-direction: column;
		gap: 1.25rem;
	}

	.input-row {
		display: flex;
		gap: 1rem;
		align-items: center;
	}

	.url-input-container {
		position: relative;
		flex: 1;
		display: flex;
		align-items: center;
	}

	.url-icon {
		position: absolute;
		left: 1.25rem;
		color: #64748B;
		pointer-events: none;
	}

	.url-input-container input {
		width: 100%;
		padding-left: 3.25rem;
	}

	.presets-row {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		flex-wrap: wrap;
	}

	.preset-label {
		font-size: 0.8rem;
		color: #64748B;
		font-weight: 400;
	}

	.preset-btn {
		background: rgba(255, 255, 255, 0.04);
		border: 1px solid rgba(255, 255, 255, 0.08);
		color: #94A3B8;
		padding: 0.25rem 0.75rem;
		border-radius: 999px;
		font-size: 0.75rem;
		cursor: pointer;
		transition: all 0.15s ease;
	}

	.preset-btn:hover {
		color: #F1F5F9;
		background: rgba(255, 255, 255, 0.08);
		border-color: rgba(255, 255, 255, 0.15);
	}

	.error-banner {
		background: rgba(239, 68, 68, 0.12);
		border: 1px solid rgba(239, 68, 68, 0.4);
		border-radius: 12px;
		padding: 1rem 1.5rem;
		color: #FCA5A5;
		font-size: 0.9rem;
	}

	.results-cockpit {
		display: flex;
		flex-direction: column;
		gap: 1.75rem;
	}

	.scorecard-grid {
		display: flex;
		flex-direction: column;
		gap: 1rem;
	}

	.circular-grade {
		width: 54px;
		height: 54px;
		border-radius: 50%;
		background: rgba(59, 130, 246, 0.15);
		border: 2px solid #3B82F6;
		display: flex;
		align-items: center;
		justify-content: center;
		box-shadow: 0 0 20px rgba(59, 130, 246, 0.35);
	}

	.grade-text {
		font-size: 1.5rem;
		font-weight: 600;
		color: #60A5FA;
	}

	.stats-row {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: 1rem;
	}

	.stat-pill {
		background: rgba(17, 24, 39, 0.4);
		backdrop-filter: blur(16px);
		border: 1px solid rgba(255, 255, 255, 0.06);
		border-radius: 12px;
		padding: 1rem 1.5rem;
		display: flex;
		align-items: center;
		justify-content: space-between;
	}

	.stat-pill .val {
		font-size: 1.5rem;
		font-weight: 600;
		color: #F1F5F9;
	}

	.stat-pill .lbl {
		font-size: 0.8rem;
		color: #94A3B8;
		font-weight: 450;
	}

	.stat-pill.pass .val { color: #34D399; }
	.stat-pill.warn .val { color: #FBBF24; }
	.stat-pill.fail .val { color: #FB7185; }

	.card-sec-header {
		display: flex;
		justify-content: space-between;
		align-items: center;
		border-bottom: 1px solid rgba(255, 255, 255, 0.06);
		padding-bottom: 1rem;
		margin-bottom: 1.25rem;
	}

	.card-sec-header h3 {
		font-size: 1.1rem;
		font-weight: 550;
		color: #F1F5F9;
	}

	.tls-meta-grid {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
		gap: 1.25rem;
	}

	.meta-item {
		display: flex;
		flex-direction: column;
		gap: 0.25rem;
	}

	.meta-lbl {
		font-size: 0.72rem;
		color: #64748B;
		font-weight: 500;
		letter-spacing: 0.04em;
		text-transform: uppercase;
	}

	.meta-val {
		font-size: 0.88rem;
		color: #E2E8F0;
	}

	.headers-list {
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
	}

	.cookie-grid {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
		gap: 0.75rem;
	}

	.empty-state-box {
		padding: 4rem 2rem;
		text-align: center;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 1rem;
		color: #94A3B8;
	}

	.drawer-header {
		display: flex;
		justify-content: space-between;
		align-items: flex-start;
		border-bottom: 1px solid rgba(255, 255, 255, 0.08);
		padding-bottom: 1.5rem;
		margin-bottom: 1.75rem;
	}

	.drawer-title {
		font-size: 1.25rem;
		font-weight: 550;
		color: #F1F5F9;
		margin: 0;
	}

	.drawer-body {
		display: flex;
		flex-direction: column;
		gap: 1.5rem;
	}
</style>
