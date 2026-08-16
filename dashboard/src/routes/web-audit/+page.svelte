<script lang="ts">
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
				body: JSON.stringify({ url: cleanUrl })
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

			const prompt = `You are the Supreme Court DevSecOps Engineer.
The user just audited the live website "${auditResult.target_url}" and received a Security Grade of ${auditResult.grade} (${auditResult.score}/100).

The following security issues were detected:
${failedHeaders}

Generate a production-ready, bulletproof HTTP Security Headers configuration file specifically for: ${serverType.toUpperCase()}.
Include:
1. Strict-Transport-Security (HSTS)
2. Content-Security-Policy (CSP) tailored and strict
3. X-Frame-Options: DENY
4. X-Content-Type-Options: nosniff
5. Referrer-Policy: strict-origin-when-cross-origin
6. Permissions-Policy
7. Server header masking

Format your response cleanly with the exact configuration code block (e.g. nginx.conf snippet or Caddyfile or .htaccess) and brief comments explaining how to apply it.`;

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
		a.download = `dikastis-web-audit-${new URL(auditResult.target_url).hostname}.json`;
		a.click();
		URL.revokeObjectURL(url);
	}
</script>

<div class="web-audit-page">
	<div class="page-header">
		<div>
			<h1>🌐 Live Web Radar (DAST & Security Headers)</h1>
			<p class="subtitle">Black-box passive audit for active websites: <b>HTTP Security Headers, SSL/TLS Certificates, Cookies & Attack Vectors</b></p>
		</div>
	</div>

	<!-- TARGET INPUT HERO -->
	<div class="audit-input-card">
		<div class="input-row">
			<div class="url-input-container">
				<span class="url-icon">🌐</span>
				<input 
					type="url" 
					bind:value={targetUrl} 
					placeholder="https://your-domain.com or https://example.com" 
					onkeydown={(e) => e.key === 'Enter' && runAudit()}
				/>
			</div>
			<button class="btn btn-audit" onclick={runAudit} disabled={isAuditing}>
				{isAuditing ? '⏳ PROBING ENDPOINT...' : '⚡ AUDIT LIVE ENDPOINT'}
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
		<div class="alert-error">
			<span>⚠️ {auditError}</span>
		</div>
	{/if}

	{#if isAuditing}
		<div class="scanning-hero">
			<div class="radar-spinner"></div>
			<h3>Probing Live Web Target: <code>{targetUrl}</code></h3>
			<p>Testing SSL/TLS handshake, HSTS enforcement, Content-Security-Policy, Cookie flags, and X-Frame-Options...</p>
		</div>
	{:else if auditResult}
		<!-- AUDIT RESULTS COCKPIT -->
		<div class="results-cockpit">
			<!-- TOP SCORECARD ROW -->
			<div class="scorecard-grid">
				<!-- GRADE CARD -->
				<div class="grade-card grade-{auditResult.grade.replace('+', '-plus')}">
					<div class="grade-badge">{auditResult.grade}</div>
					<div class="grade-info">
						<span class="grade-title">SECURITY POSTURE GRADE</span>
						<span class="grade-sub">Score: <b>{auditResult.score}/100</b> • Status: <b>{auditResult.status_code} OK</b></span>
					</div>
				</div>

				<!-- TELEMETRY STATS -->
				<div class="telemetry-card">
					<div class="tele-item pass">
						<span class="tele-val">{auditResult.passed_count}</span>
						<span class="tele-lbl">PASSED CHECKS</span>
					</div>
					<div class="tele-item warn">
						<span class="tele-val">{auditResult.warning_count}</span>
						<span class="tele-lbl">WARNINGS</span>
					</div>
					<div class="tele-item fail">
						<span class="tele-val">{auditResult.failed_count}</span>
						<span class="tele-lbl">FAILED / MISSING</span>
					</div>
				</div>

				<!-- ACTION CARD -->
				<div class="action-card">
					<button class="btn btn-ai-fix" onclick={generateAIServerConfig}>
						🤖 Generate AI Server Config Fix
					</button>
					<button class="btn btn-export-json" onclick={downloadJSON}>
						💾 Export Audit JSON
					</button>
				</div>
			</div>

			<!-- SSL/TLS CERTIFICATE CARD -->
			<div class="section-card">
				<div class="section-header">
					<h3>🔒 SSL / TLS Certificate Telemetry</h3>
					{#if auditResult.tls.supported}
						<span class="badge-tls-ok">✅ {auditResult.tls.version} Valid</span>
					{:else}
						<span class="badge-tls-bad">❌ Insecure / HTTP Only</span>
					{/if}
				</div>

				{#if auditResult.tls.supported}
					<div class="tls-grid">
						<div class="tls-item">
							<span class="tls-lbl">Common Name / Subject</span>
							<span class="tls-val">{auditResult.tls.subject || 'N/A'}</span>
						</div>
						<div class="tls-item">
							<span class="tls-lbl">Certificate Issuer</span>
							<span class="tls-val">{auditResult.tls.issuer || 'N/A'}</span>
						</div>
						<div class="tls-item">
							<span class="tls-lbl">Cipher Suite</span>
							<span class="tls-val font-mono">{auditResult.tls.cipher_suite || 'N/A'}</span>
						</div>
						<div class="tls-item">
							<span class="tls-lbl">Expiration Status</span>
							<span class="tls-val {auditResult.tls.days_remaining < 20 ? 'exp-warn' : 'exp-ok'}">
								🗓️ {formatDate(auditResult.tls.expires_at)} ({auditResult.tls.days_remaining} days remaining)
							</span>
						</div>
					</div>
				{/if}
			</div>

			<!-- HTTP SECURITY HEADERS BREAKDOWN -->
			<div class="section-card">
				<div class="section-header">
					<h3>🛡️ HTTP Security Headers Audit ({auditResult.headers.length} Checked)</h3>
				</div>

				<div class="headers-table-container">
					<table class="headers-table">
						<thead>
							<tr>
								<th>Status</th>
								<th>Security Header</th>
								<th>Live Response Value</th>
								<th>Threat & Remediation</th>
							</tr>
						</thead>
						<tbody>
							{#each auditResult.headers as h}
								<tr class="header-row status-{h.status}">
									<td class="status-cell">
										{#if h.status === 'passed'}
											<span class="badge-pass">PASS</span>
										{:else if h.status === 'warning'}
											<span class="badge-warn">WARN</span>
										{:else}
											<span class="badge-fail">MISSING</span>
										{/if}
									</td>
									<td class="header-name-cell font-mono">
										<strong>{h.header}</strong>
										<p class="header-desc">{h.description}</p>
									</td>
									<td class="header-val-cell font-mono">
										<code>{h.value}</code>
									</td>
									<td class="header-rem-cell">
										<p class="rem-text">{h.remediation}</p>
									</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
			</div>

			<!-- COOKIES SECURITY HYGIENE -->
			{#if auditResult.cookies && auditResult.cookies.length > 0}
				<div class="section-card">
					<div class="section-header">
						<h3>🍪 Cookie Security Flags ({auditResult.cookies.length} Cookies)</h3>
					</div>

					<div class="cookies-grid">
						{#each auditResult.cookies as c}
							<div class="cookie-card status-{c.status}">
								<div class="cookie-top">
									<strong class="cookie-name font-mono">{c.name}</strong>
									<span class="cookie-badge">{c.status.toUpperCase()}</span>
								</div>
								<div class="cookie-flags">
									<span class="flag {c.secure ? 'on' : 'off'}">Secure: {c.secure ? 'YES' : 'NO'}</span>
									<span class="flag {c.http_only ? 'on' : 'off'}">HttpOnly: {c.http_only ? 'YES' : 'NO'}</span>
									<span class="flag on">SameSite: {c.same_site}</span>
								</div>
							</div>
						{/each}
					</div>
				</div>
			{/if}
		</div>
	{/if}

	<!-- MODAL: AI SERVER CONFIG GENERATOR -->
	{#if aiConfigModal}
		<div class="modal-overlay" onclick={() => aiConfigModal = false}>
			<div class="modal-card" onclick={(e) => e.stopPropagation()}>
				<div class="modal-header">
					<div>
						<h2>🤖 Supreme Court AI: Hardened Server Configuration</h2>
						<p class="modal-sub">Auto-generate drop-in headers config for Nginx, Caddy, Apache, or Cloudflare</p>
					</div>
					<button class="btn-close" onclick={() => aiConfigModal = false}>✕</button>
				</div>

				<div class="server-type-bar">
					<button class="btn-server {serverType === 'nginx' ? 'active' : ''}" onclick={() => { serverType = 'nginx'; generateAIServerConfig(); }}>Nginx</button>
					<button class="btn-server {serverType === 'caddy' ? 'active' : ''}" onclick={() => { serverType = 'caddy'; generateAIServerConfig(); }}>Caddy</button>
					<button class="btn-server {serverType === 'apache' ? 'active' : ''}" onclick={() => { serverType = 'apache'; generateAIServerConfig(); }}>Apache (.htaccess)</button>
					<button class="btn-server {serverType === 'nextjs' ? 'active' : ''}" onclick={() => { serverType = 'nextjs'; generateAIServerConfig(); }}>Next.js / Vercel</button>
					<button class="btn-server {serverType === 'cloudflare' ? 'active' : ''}" onclick={() => { serverType = 'cloudflare'; generateAIServerConfig(); }}>Cloudflare Rules</button>
				</div>

				<div class="modal-body">
					{#if aiConfigLoading}
						<div class="loading-box">
							<div class="radar-spinner"></div>
							<p>Consulting Supreme Court LLM to construct a hardened <code>{serverType}</code> configuration...</p>
						</div>
					{:else if aiConfigText}
						<pre class="ai-config-view"><code>{aiConfigText}</code></pre>
					{/if}
				</div>
			</div>
		</div>
	{/if}
</div>

<style>
	.web-audit-page { padding: 24px; max-width: 1500px; margin: 0 auto; display: flex; flex-direction: column; gap: 24px; }
	.page-header h1 { margin: 0 0 4px; font-size: 22px; font-weight: 800; color: #ffffff; letter-spacing: 0.5px; }
	.subtitle { margin: 0; color: #8b9bb4; font-size: 13px; }

	/* Input Hero */
	.audit-input-card { background: #0d121f; border: 1px solid #1c2638; border-radius: 12px; padding: 20px; display: flex; flex-direction: column; gap: 14px; box-shadow: 0 4px 20px rgba(0,0,0,0.3); }
	.input-row { display: flex; gap: 12px; }
	@media (max-width: 768px) { .input-row { flex-direction: column; } }
	.url-input-container { flex: 1; display: flex; align-items: center; gap: 10px; background: #090d16; border: 1px solid #1f293d; border-radius: 8px; padding: 10px 16px; }
	.url-icon { font-size: 16px; }
	.url-input-container input { flex: 1; background: none; border: none; color: #ffffff; font-size: 14px; outline: none; font-family: monospace; }
	.btn { display: inline-flex; align-items: center; justify-content: center; gap: 8px; padding: 10px 18px; border-radius: 8px; font-weight: 700; font-size: 13px; cursor: pointer; border: none; transition: all 0.15s ease; }
	.btn-audit { background: #00e5ff; color: #090d16; white-space: nowrap; font-size: 13px; letter-spacing: 0.5px; }
	.btn-audit:hover { background: #33ebff; box-shadow: 0 0 15px rgba(0, 229, 255, 0.4); }

	.presets-row { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
	.preset-label { font-size: 11px; font-weight: 700; color: #62728d; text-transform: uppercase; }
	.preset-btn { background: #141c2e; border: 1px solid #1c2638; color: #8b9bb4; padding: 4px 10px; border-radius: 6px; font-size: 11px; cursor: pointer; }
	.preset-btn:hover { color: #00e5ff; border-color: #00e5ff; }

	.alert-error { background: rgba(255, 0, 85, 0.15); border: 1px solid #ff0055; color: #ff0055; padding: 12px 16px; border-radius: 8px; font-size: 13px; }

	.scanning-hero { background: #0d121f; border: 1px solid #1c2638; border-radius: 12px; padding: 40px; text-align: center; display: flex; flex-direction: column; align-items: center; gap: 12px; }
	.radar-spinner { width: 40px; height: 40px; border: 3px solid rgba(0, 229, 255, 0.2); border-top-color: #00e5ff; border-radius: 50%; animation: spin 0.8s linear infinite; }
	@keyframes spin { to { transform: rotate(360deg); } }

	/* Scorecard */
	.results-cockpit { display: flex; flex-direction: column; gap: 20px; }
	.scorecard-grid { display: grid; grid-template-columns: 1.2fr 1fr 1fr; gap: 16px; }
	@media (max-width: 1000px) { .scorecard-grid { grid-template-columns: 1fr; } }

	.grade-card { display: flex; align-items: center; gap: 18px; padding: 18px 24px; border-radius: 10px; border: 1px solid #1c2638; background: #0d121f; }
	.grade-badge { width: 64px; height: 64px; border-radius: 12px; display: flex; align-items: center; justify-content: center; font-size: 28px; font-weight: 900; font-family: monospace; }
	.grade-A-plus, .grade-A { border-color: #00ff9d; }
	.grade-A-plus .grade-badge, .grade-A .grade-badge { background: rgba(0, 255, 157, 0.2); color: #00ff9d; border: 2px solid #00ff9d; }
	.grade-B { border-color: #ffb800; }
	.grade-B .grade-badge { background: rgba(255, 184, 0, 0.2); color: #ffb800; border: 2px solid #ffb800; }
	.grade-C, .grade-D, .grade-F { border-color: #ff0055; }
	.grade-C .grade-badge, .grade-D .grade-badge, .grade-F .grade-badge { background: rgba(255, 0, 85, 0.2); color: #ff0055; border: 2px solid #ff0055; }
	
	.grade-title { display: block; font-size: 11px; font-weight: 800; color: #8b9bb4; letter-spacing: 0.5px; }
	.grade-sub { display: block; font-size: 13px; color: #ffffff; margin-top: 4px; }

	.telemetry-card { background: #0d121f; border: 1px solid #1c2638; border-radius: 10px; padding: 14px 20px; display: grid; grid-template-columns: repeat(3, 1fr); gap: 10px; text-align: center; }
	.tele-item { display: flex; flex-direction: column; justify-content: center; }
	.tele-val { font-size: 22px; font-weight: 800; font-family: monospace; }
	.tele-lbl { font-size: 9px; font-weight: 800; color: #62728d; letter-spacing: 0.5px; margin-top: 2px; }
	.tele-item.pass .tele-val { color: #00ff9d; }
	.tele-item.warn .tele-val { color: #ffb800; }
	.tele-item.fail .tele-val { color: #ff0055; }

	.action-card { display: flex; flex-direction: column; gap: 10px; justify-content: center; background: #0d121f; border: 1px solid #1c2638; border-radius: 10px; padding: 14px 18px; }
	.btn-ai-fix { background: rgba(189, 0, 255, 0.2); border: 1px solid #bd00ff; color: #e07aff; }
	.btn-ai-fix:hover { background: #bd00ff; color: #ffffff; }
	.btn-export-json { background: rgba(0, 229, 255, 0.15); border: 1px solid #00e5ff; color: #00e5ff; }
	.btn-export-json:hover { background: #00e5ff; color: #090d16; }

	/* Sections */
	.section-card { background: #0d121f; border: 1px solid #1c2638; border-radius: 10px; padding: 20px; }
	.section-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
	.section-header h3 { margin: 0; font-size: 15px; font-weight: 800; color: #ffffff; }
	.badge-tls-ok { background: rgba(0, 255, 157, 0.15); border: 1px solid #00ff9d; color: #00ff9d; font-size: 11px; font-weight: 700; padding: 4px 10px; border-radius: 4px; }
	.badge-tls-bad { background: rgba(255, 0, 85, 0.15); border: 1px solid #ff0055; color: #ff0055; font-size: 11px; font-weight: 700; padding: 4px 10px; border-radius: 4px; }

	.tls-grid { display: grid; grid-template-columns: repeat(4, 1fr); gap: 12px; }
	@media (max-width: 900px) { .tls-grid { grid-template-columns: repeat(2, 1fr); } }
	.tls-item { background: #090d16; border: 1px solid #1f293d; border-radius: 6px; padding: 12px; }
	.tls-lbl { display: block; font-size: 10px; font-weight: 800; color: #62728d; margin-bottom: 4px; }
	.tls-val { font-size: 12px; color: #d1d7e0; font-weight: 600; }
	.exp-ok { color: #00ff9d; }
	.exp-warn { color: #ff0055; font-weight: 800; }

	/* Table */
	.headers-table-container { overflow-x: auto; }
	.headers-table { width: 100%; border-collapse: collapse; font-size: 12px; }
	.headers-table th { text-align: left; padding: 10px 14px; background: #090d16; color: #8b9bb4; font-size: 11px; text-transform: uppercase; border-bottom: 1px solid #1c2638; }
	.headers-table td { padding: 12px 14px; border-bottom: 1px solid #141c2e; vertical-align: top; }
	
	.badge-pass { background: rgba(0, 255, 157, 0.2); color: #00ff9d; font-weight: 800; padding: 3px 8px; border-radius: 4px; font-size: 10px; }
	.badge-warn { background: rgba(255, 184, 0, 0.2); color: #ffb800; font-weight: 800; padding: 3px 8px; border-radius: 4px; font-size: 10px; }
	.badge-fail { background: rgba(255, 0, 85, 0.2); color: #ff0055; font-weight: 800; padding: 3px 8px; border-radius: 4px; font-size: 10px; }
	
	.header-name-cell strong { color: #ffffff; font-size: 13px; }
	.header-desc { margin: 4px 0 0; color: #8b9bb4; font-size: 11px; line-height: 1.4; }
	.header-val-cell code { background: #090d16; border: 1px solid #1f293d; padding: 4px 8px; border-radius: 4px; color: #a6e3a1; font-size: 11px; word-break: break-all; }
	.header-row.status-failed .header-val-cell code { color: #ff0055; border-color: rgba(255, 0, 85, 0.3); }
	.rem-text { margin: 0; color: #d1d7e0; font-size: 12px; line-height: 1.4; }

	/* Cookies */
	.cookies-grid { display: grid; grid-template-columns: repeat(3, 1fr); gap: 12px; }
	@media (max-width: 900px) { .cookies-grid { grid-template-columns: 1fr; } }
	.cookie-card { background: #090d16; border: 1px solid #1f293d; border-radius: 8px; padding: 12px 14px; }
	.cookie-top { display: flex; justify-content: space-between; align-items: center; margin-bottom: 8px; }
	.cookie-name { color: #ffffff; font-size: 13px; }
	.cookie-badge { font-size: 10px; font-weight: 800; padding: 2px 6px; border-radius: 4px; background: rgba(0, 255, 157, 0.15); color: #00ff9d; }
	.cookie-card.status-warning .cookie-badge { background: rgba(255, 184, 0, 0.15); color: #ffb800; }
	.cookie-flags { display: flex; gap: 6px; flex-wrap: wrap; }
	.flag { font-size: 10px; padding: 3px 8px; border-radius: 4px; font-weight: 700; }
	.flag.on { background: rgba(0, 255, 157, 0.1); color: #00ff9d; }
	.flag.off { background: rgba(255, 0, 85, 0.1); color: #ff0055; }

	/* Modal */
	.modal-overlay { position: fixed; inset: 0; background: rgba(4, 7, 13, 0.85); backdrop-filter: blur(8px); display: flex; align-items: center; justify-content: center; z-index: 1000; padding: 24px; }
	.modal-card { background: #0d121f; border: 1px solid #1c2638; border-radius: 12px; max-width: 950px; width: 100%; max-height: 85vh; display: flex; flex-direction: column; box-shadow: 0 10px 40px rgba(0,0,0,0.6); }
	.modal-header { display: flex; justify-content: space-between; align-items: flex-start; padding: 20px 24px; border-bottom: 1px solid #1c2638; }
	.modal-header h2 { margin: 0 0 4px; font-size: 17px; color: #ffffff; }
	.modal-sub { margin: 0; color: #8b9bb4; font-size: 12px; }
	.btn-close { background: none; border: none; color: #8b9bb4; font-size: 18px; cursor: pointer; }
	.btn-close:hover { color: #ffffff; }

	.server-type-bar { display: flex; gap: 8px; padding: 12px 24px; background: #090d16; border-bottom: 1px solid #1c2638; overflow-x: auto; }
	.btn-server { background: #141c2e; border: 1px solid #1c2638; color: #8b9bb4; padding: 6px 14px; border-radius: 6px; font-size: 12px; cursor: pointer; font-weight: 600; }
	.btn-server.active { background: #00e5ff; color: #090d16; border-color: #00e5ff; font-weight: 700; }

	.modal-body { padding: 20px 24px; overflow-y: auto; }
	.ai-config-view { background: #050811; border: 1px solid #1f293d; border-radius: 8px; padding: 16px; margin: 0; color: #d1d7e0; font-size: 12px; line-height: 1.6; white-space: pre-wrap; font-family: monospace; }
	.loading-box { text-align: center; padding: 40px 20px; display: flex; flex-direction: column; align-items: center; gap: 14px; color: #8b9bb4; }
</style>
