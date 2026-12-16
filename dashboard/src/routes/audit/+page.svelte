<script lang="ts">
	import { activate, dismiss } from '$lib/interaction';
	import { page } from '$app/stores';
	import { formatDateTime } from '$lib';

	interface Finding {
		severity: string;
		name: string;
		message: string;
		suggestion: string;
		url: string;
		element?: string;
		category?: string;
	}

	let scanId = $derived($page.url.searchParams.get('id'));
	let auditData = $state<any>(null);
	let availableScans = $state<any[]>([]);
	let loading = $state(true);
	let activeCategory = $state<string>('All Categories');
	let activeSeverity = $state<string>('all');
	let searchQuery = $state<string>('');
	let viewMode = $state<'category' | 'page'>('category');
	let expandedPages = $state<Set<string>>(new Set());

	// Active Issue for Slide-over Detail Drawer
	let activeIssue = $state<Finding | null>(null);

	// Strategic AI Report State
	let showAIModal = $state(false);
	let aiGenerating = $state(false);
	let aiReportContent = $state('');
	let aiError = $state<string | null>(null);

	let rawScanData = $state<any>(null);

	$effect(() => {
		async function loadAudit() {
			try {
				loading = true;
				const allRes = await fetch('/api/v1/scan');
				if (allRes.ok) {
					const all = await allRes.json();
					if (Array.isArray(all)) {
						availableScans = all;
					}
				}

				let targetId = scanId;
				if (!targetId || targetId === 'undefined') {
					if (availableScans.length > 0) {
						targetId = String(availableScans[0].id);
					}
				}

				if (!targetId) {
					loading = false;
					return;
				}

				const r = await fetch(`/api/v1/scan/${targetId}`);
				if (!r.ok) throw new Error('Scan not found');
				const data = await r.json();
				rawScanData = data;
				const scan = data.scan || data;
				const rawFindings = data.findings || [];

				const cats: Record<string, Finding[]> = {
								'On-Page SEO': [],
								'Technical SEO': [],
								'Structured Data': [],
								'Link Health': [],
								'Performance': [],
								'Content Quality': [],
								'Accessibility': []
							};

							for (const f of rawFindings) {
								let categoryName = 'On-Page SEO';
								if (f.category === 'technical') categoryName = 'Technical SEO';
								else if (f.category === 'structured') categoryName = 'Structured Data';
								else if (f.category === 'links') categoryName = 'Link Health';
								else if (f.category === 'performance') categoryName = 'Performance';
								else if (f.category === 'content') categoryName = 'Content Quality';
								else if (f.category === 'accessibility') categoryName = 'Accessibility';

					cats[categoryName].push({
									severity: (f.severity || 'low').toLowerCase(),
									name: (f.check_id || 'ISSUE').replace(/_/g, ' ').toUpperCase(),
									message: f.message,
									suggestion: f.suggestion || 'Review element to comply with search engine crawlability and indexation standards.',
									url: f.page_url || scan.url,
									element: f.element,
									category: categoryName
								});
				}

				auditData = {
					id: scan.id,
					domain: scan.domain,
					url: scan.url,
					pages_crawled: scan.pages_crawled,
					score: Math.round(scan.score),
					grade: scan.grade || 'N/A',
					date: scan.completed_at || scan.started_at,
					findings: {
						critical: scan.critical_count || 0,
						high: scan.high_count || 0,
						medium: scan.medium_count || 0,
						low: scan.low_count || 0,
						info: scan.info_count || 0
					},
					categories: cats
				};
			} catch (e) {
				console.error(e);
			} finally {
				loading = false;
			}
		}

		loadAudit();
	});

	// Get all findings flattened
	let allIssues = $derived(() => {
		if (!auditData) return [];
		const list: (Finding & { category: string })[] = [];
		for (const [catName, issues] of Object.entries(auditData.categories)) {
			for (const issue of (issues as Finding[])) {
				list.push({ ...issue, category: catName });
			}
		}
		return list;
	});

	// Filtered issues based on Category, Severity & Search
	let filteredIssues = $derived(() => {
		return allIssues().filter(issue => {
			if (activeCategory !== 'All Categories' && issue.category !== activeCategory) return false;
			if (activeSeverity !== 'all' && issue.severity !== activeSeverity) return false;
			if (searchQuery) {
				const q = searchQuery.toLowerCase();
				return issue.name.toLowerCase().includes(q) || 
					issue.message.toLowerCase().includes(q) || 
					issue.url.toLowerCase().includes(q);
			}
			return true;
		});
	});

	// Category Stats calculation
	let categoryStats = $derived(() => {
		if (!auditData) return [];
		return Object.entries(auditData.categories).map(([catName, issues]) => {
			const items = issues as Finding[];
			return {
				name: catName,
				total: items.length,
				high: items.filter(i => i.severity === 'high').length,
				medium: items.filter(i => i.severity === 'medium').length,
				low: items.filter(i => i.severity === 'low').length
			};
		});
	});

	// Group findings by page URL for tree view
	let issuesByPage = $derived(() => {
		if (!auditData) return {};
		const map: Record<string, (Finding & { category: string })[]> = {};
		for (const [catName, issues] of Object.entries(auditData.categories)) {
			for (const issue of (issues as Finding[])) {
				const url = issue.url || auditData.url;
				if (!map[url]) map[url] = [];
				map[url].push({ ...issue, category: catName });
			}
		}
		return map;
	});

	// Page Stats for tree view
	let pageStats = $derived(() => {
		const pages = issuesByPage();
		return Object.entries(pages).map(([url, issues]) => ({
			url,
			total: issues.length,
			high: issues.filter(i => i.severity === 'high').length,
			medium: issues.filter(i => i.severity === 'medium').length,
			low: issues.filter(i => i.severity === 'low').length,
			categories: [...new Set(issues.map(i => i.category))]
		})).sort((a, b) => b.total - a.total);
	});

	async function generateAIReport() {
		if (!auditData) return;
		showAIModal = true;
		aiGenerating = true;
		aiReportContent = '';
		aiError = null;

		const apiKey = localStorage.getItem('dikastis_nvidia_key') || '';
		let model = localStorage.getItem('dikastis_model') || 'meta/llama-3.3-70b-instruct';

		try {
			const res = await fetch('/api/v1/ai/audit-report', {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json',
					'Authorization': apiKey
				},
				body: JSON.stringify({
					scan_id: auditData.id,
					model: model
				})
			});

			if (!res.ok) throw new Error('Failed to initiate Technical SEO Analysis report');

			const reader = res.body?.getReader();
			const decoder = new TextDecoder();
			if (!reader) throw new Error('Streaming unsupported');

			while (true) {
				const { done, value } = await reader.read();
				if (done) break;
				const chunk = decoder.decode(value, { stream: true });
				const lines = chunk.split('\n');
				for (const line of lines) {
					if (line.startsWith('data: ')) {
						const data = line.slice(6);
						if (data === '[DONE]') {
							aiGenerating = false;
							break;
						}
						aiReportContent += data + '\n';
					}
				}
			}
		} catch (err) {
			aiError = err instanceof Error ? err.message : 'Report generation error';
		} finally {
			aiGenerating = false;
		}
	}

	function exportJSON() {
		if (!auditData) return;
		const payload = JSON.stringify(rawScanData || auditData, null, 2);
		const blob = new Blob([payload], { type: 'application/json' });
		const url = URL.createObjectURL(blob);
		const a = document.createElement('a');
		a.href = url;
		a.download = `technical-seo-audit-${auditData.domain}-${Date.now()}.json`;
		a.click();
		URL.revokeObjectURL(url);
	}

	function downloadAIReport() {
		if (!aiReportContent) return;
		const blob = new Blob([aiReportContent], { type: 'text/markdown' });
		const url = URL.createObjectURL(blob);
		const a = document.createElement('a');
		a.href = url;
		a.download = `technical-seo-analysis-${auditData.domain}-${Date.now()}.md`;
		a.click();
		URL.revokeObjectURL(url);
	}
</script>

<div class="seo-audit-container">
	{#if loading}
		<div class="empty-state-box">
			<span class="spinner"></span>
			<p>Loading Technical SEO Architecture telemetry...</p>
		</div>
	{:else if auditData}
		<!-- Header -->
		<header class="audit-header">
			<div>
				<div class="meta-label">WEB INTELLIGENCE & ARCHITECTURE</div>
				<div style="display: flex; align-items: center; gap: 1rem; flex-wrap: wrap;">
					<h1 class="page-title">{auditData.domain}</h1>
					{#if availableScans.length > 1}
						<select 
							value={auditData.id} 
							onchange={(e) => window.location.href = `/audit?id=${(e.target as HTMLSelectElement).value}`}
							style="background: rgba(15, 23, 42, 0.6); border: 1px solid var(--border-glass); color: var(--text-bright); border-radius: var(--radius-sm); padding: 0.35rem 0.75rem; font-size: 0.85rem; cursor: pointer;"
						>
							{#each availableScans as sc}
								<option value={sc.id}>{sc.domain} (#{sc.id})</option>
							{/each}
						</select>
					{/if}
				</div>
				<p class="page-subtitle">Audited {auditData.pages_crawled || 1} crawled page(s) on {formatDateTime(auditData.date)}</p>
			</div>
			<div class="header-actions">
				<button class="btn-primary-glow" onclick={generateAIReport}>
					<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polygon points="13 2 3 14 12 14 11 22 21 10 12 10 13 2"/></svg>
					Generate Strategic Plan
				</button>
				<button class="btn-secondary-glass" onclick={exportJSON}>
					Export JSON
				</button>
			</div>
		</header>

		<!-- 1. Top Overview Scorecard & Severity Distribution -->
		<div class="overview-grid">
			<!-- Circular Health Score -->
			<div class="score-card-horizontal">
				<div style="display: flex; align-items: center; gap: 1.5rem;">
					<div class="circular-grade grade-{auditData.grade.replace('+', '-plus')}">
						<span class="grade-text">{auditData.grade}</span>
					</div>
					<div>
						<h3 style="font-size: 1.2rem; font-weight: 550; color: #F1F5F9; margin-bottom: 0.2rem;">SEO Health: {auditData.score}/100</h3>
						<p style="font-size: 0.85rem; color: #94A3B8;">
							{auditData.score >= 85 ? 'Optimized architecture with high crawlability' : auditData.score >= 70 ? 'Moderate indexation and on-page bottlenecks' : 'Critical structural SEO issues detected'}
						</p>
					</div>
				</div>
			</div>

			<!-- Severity Breakdown Cards -->
			<div class="sev-summary-cards">
				<button class="sev-card high" class:active={activeSeverity === 'high'} onclick={() => activeSeverity = activeSeverity === 'high' ? 'all' : 'high'}>
					<div class="sev-top">
						<span>High Priority</span>
						<span class="sev-dot high"></span>
					</div>
					<div class="sev-count">{auditData.findings.high}</div>
				</button>

				<button class="sev-card med" class:active={activeSeverity === 'medium'} onclick={() => activeSeverity = activeSeverity === 'medium' ? 'all' : 'medium'}>
					<div class="sev-top">
						<span>Medium Priority</span>
						<span class="sev-dot med"></span>
					</div>
					<div class="sev-count">{auditData.findings.medium}</div>
				</button>

				<button class="sev-card low" class:active={activeSeverity === 'low'} onclick={() => activeSeverity = activeSeverity === 'low' ? 'all' : 'low'}>
					<div class="sev-top">
						<span>Low / Info</span>
						<span class="sev-dot low"></span>
					</div>
					<div class="sev-count">{auditData.findings.low}</div>
				</button>
			</div>
		</div>

		<!-- 2. Category Navigation Cards -->
		<div class="category-cards-grid">
			<button class="cat-card" class:active={activeCategory === 'All Categories'} onclick={() => activeCategory = 'All Categories'}>
				<div class="cat-top">
					<span class="cat-title">All Categories</span>
					<span class="cat-badge">{allIssues().length}</span>
				</div>
				<p class="cat-desc">Complete overview of all identified SEO issues</p>
			</button>

			{#each categoryStats() as cat}
				<button class="cat-card" class:active={activeCategory === cat.name} onclick={() => activeCategory = cat.name}>
					<div class="cat-top">
						<span class="cat-title">{cat.name}</span>
						<span class="cat-badge">{cat.total}</span>
					</div>
					<div class="cat-distribution">
						{#if cat.high > 0}<span class="dist-tag high">{cat.high} High</span>{/if}
						{#if cat.medium > 0}<span class="dist-tag med">{cat.medium} Med</span>{/if}
						{#if cat.low > 0}<span class="dist-tag low">{cat.low} Low</span>{/if}
						{#if cat.total === 0}<span class="dist-tag pass">0 Issues</span>{/if}
					</div>
				</button>
			{/each}
		</div>

		<!-- 3. Filter & Search Toolbar -->
		<div class="filters-toolbar">
			<div class="search-bar-wrap">
				<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" class="search-icon"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>
				<input type="text" bind:value={searchQuery} placeholder="Filter issues by name, description, or URL..." />
			</div>
			<div class="view-mode-toggle">
				<button class="segment-btn" class:active={viewMode === 'category'} onclick={() => viewMode = 'category'}>
					<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><rect x="3" y="3" width="7" height="7" rx="1"/><rect x="14" y="3" width="7" height="7" rx="1"/><rect x="3" y="14" width="7" height="7" rx="1"/><rect x="14" y="14" width="7" height="7" rx="1"/></svg>
					By Category
				</button>
				<button class="segment-btn" class:active={viewMode === 'page'} onclick={() => viewMode = 'page'}>
					<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><path d="M3 9l9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/><polyline points="9 22 9 12 15 12 15 22"/></svg>
					By Page
				</button>
			</div>
			<div class="active-filter-indicator">
				Showing <strong>{viewMode === 'category' ? filteredIssues().length : Object.values(issuesByPage()).flat().length}</strong> issues
				{#if activeCategory !== 'All Categories'} • <em>{activeCategory}</em>{/if}
				{#if viewMode === 'page'} across <strong>{Object.keys(issuesByPage()).length}</strong> pages{/if}
				{#if activeSeverity !== 'all'} • Severity: <span class="sev-pill {activeSeverity}">{activeSeverity.toUpperCase()}</span>{/if}
			</div>
		</div>

		<!-- 4. Modular Issue Cards (Left Severity Stripe) -->
		{#if viewMode === 'category'}
			{#if filteredIssues().length === 0}
				<div class="empty-state-box">
					<svg width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" style="color: var(--text-muted);"><circle cx="12" cy="12" r="10"/><path d="m9 12 2 2 4-4"/></svg>
					<p>No SEO defects discovered in this category matching your filter.</p>
				</div>
			{:else}
				<div class="issues-list">
					{#each filteredIssues() as issue}
						<div role="button" tabindex="0" onkeydown={activate} class="issue-card sev-{issue.severity}" onclick={() => activeIssue = issue}>
							<div class="stripe sev-bg-{issue.severity}"></div>
							<div class="issue-content">
								<div class="issue-top">
									<div class="title-group">
										<span class="sev-pill {issue.severity}">{issue.severity.toUpperCase()}</span>
										<span class="category-pill">{issue.category}</span>
										<h3 class="issue-title">{issue.name}</h3>
									</div>
									<button class="btn-micro" onclick={(e) => { e.stopPropagation(); activeIssue = issue; }}>
										View Details
									</button>
								</div>
								<p class="issue-msg">{issue.message}</p>
								<div class="issue-bottom">
									<div class="url-tag">
										<svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><circle cx="12" cy="12" r="10"/><line x1="2" y1="12" x2="22" y2="12"/><path d="M12 2a15.3 15.3 0 0 1 4 10 15.3 15.3 0 0 1-4 10 15.3 15.3 0 0 1-4-10 15.3 15.3 0 0 1 4-10z"/></svg>
										<span>{issue.url}</span>
									</div>
								</div>
							</div>
						</div>
					{/each}
				</div>
			{/if}
		{:else}
			<!-- Page Tree View -->
			{#if Object.keys(issuesByPage()).length === 0}
				<div class="empty-state-box">
					<svg width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" style="color: var(--text-muted);"><circle cx="12" cy="12" r="10"/><path d="m9 12 2 2 4-4"/></svg>
					<p>No pages with issues found.</p>
				</div>
			{:else}
				<div class="page-tree-list">
					{#each pageStats() as page}
						<div class="page-tree-node">
							<div role="button" tabindex="0" onkeydown={activate} class="page-tree-header" onclick={() => { if (expandedPages.has(page.url)) expandedPages.delete(page.url); else expandedPages.add(page.url); }}>
								<div class="page-tree-main">
									<span class="tree-expander">{expandedPages.has(page.url) ? '▼' : '▶'}</span>
									<div class="page-url-info">
										<span class="page-url">{page.url}</span>
										<div class="page-meta">
											<span class="page-issue-count">{page.total} issue{page.total !== 1 ? 's' : ''}</span>
											{#if page.high > 0}<span class="sev-pill high">{page.high} High</span>{/if}
											{#if page.medium > 0}<span class="sev-pill medium">{page.medium} Med</span>{/if}
											{#if page.low > 0}<span class="sev-pill low">{page.low} Low</span>{/if}
										</div>
									</div>
								</div>
								<div class="page-categories">
									{#each page.categories as cat}
										<span class="category-pill">{cat}</span>
									{/each}
								</div>
							</div>
							{#if expandedPages.has(page.url)}
								<div class="page-tree-children">
									{#each issuesByPage()[page.url] as issue}
															<div role="button" tabindex="0" onkeydown={activate} class="issue-card sev-{issue.severity}" onclick={(e) => { e.stopPropagation(); activeIssue = issue; }}>
																<div class="stripe sev-bg-{issue.severity}"></div>
																<div class="issue-content">
																	<div class="issue-top">
																		<div class="title-group">
																			<span class="sev-pill {issue.severity}">{issue.severity.toUpperCase()}</span>
																			<span class="category-pill">{issue.category}</span>
																			<h3 class="issue-title">{issue.name}</h3>
																		</div>
																		<button class="btn-micro" onclick={(e) => { e.stopPropagation(); activeIssue = issue; }}>
																			View Details
																		</button>
																	</div>
																	<p class="issue-msg">{issue.message}</p>
																	<div class="issue-bottom">
																		<div class="url-tag">
																			<svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><circle cx="12" cy="12" r="10"/><line x1="2" y1="12" x2="22" y2="12"/><path d="M12 2a15.3 15.3 0 0 1 4 10 15.3 15.3 0 0 1-4 10 15.3 15.3 0 0 1-4-10 15.3 15.3 0 0 1 4-10z"/></svg>
																			<span>{issue.url}</span>
																		</div>
																	</div>
																</div>
															</div>
														{/each}
								</div>
							{/if}
						</div>
					{/each}
				</div>
			{/if}
		{/if}
	{:else}
		<div class="empty-state-box">
			<p>No crawl data available. Run an audit from the System Cockpit to inspect technical SEO.</p>
		</div>
	{/if}
</div>

<!-- Slide-over Drawer for Issue Details (No inline breaking) -->
{#if activeIssue}
	<div class="slideover-overlay" use:dismiss={() => activeIssue = null}>
		<div class="slideover-panel">
			<div class="drawer-header">
				<div>
					<div style="display: flex; gap: 0.5rem; align-items: center; margin-bottom: 0.5rem;">
						<span class="sev-pill {activeIssue.severity}">{activeIssue.severity.toUpperCase()}</span>
						<span class="category-pill">{activeIssue.category}</span>
					</div>
					<h2 class="drawer-title">{activeIssue.name}</h2>
				</div>
				<button class="btn-secondary-glass" onclick={() => activeIssue = null}>✕</button>
			</div>

			<div class="drawer-body">
				<div class="detail-section">
					<div class="section-lbl">AFFECTED URL</div>
					<div class="code-box font-mono">{activeIssue.url}</div>
				</div>

				<div class="detail-section">
					<div class="section-lbl">DESCRIPTION & BOTTLENECK</div>
					<p class="detail-desc">{activeIssue.message}</p>
				</div>

				<div class="detail-section">
					<div class="section-lbl">RECOMMENDED FIX & ACTION PLAN</div>
					<div class="remediation-box">
						<p>{activeIssue.suggestion}</p>
					</div>
				</div>

				{#if activeIssue.element}
				<div class="detail-section">
					<div class="section-lbl">AFFECTED ELEMENT</div>
					<div class="code-box font-mono">{activeIssue.element}</div>
				</div>
				{/if}

				<div class="detail-section">
					<div class="section-lbl">CATEGORY</div>
					<div class="code-box">{activeIssue.category}</div>
				</div>

				<div class="detail-section">
					<div class="section-lbl">SEVERITY</div>
					<div class="code-box">
						<span class="sev-pill {activeIssue.severity}">{activeIssue.severity.toUpperCase()}</span>
					</div>
				</div>

				<div class="drawer-actions">
					<button class="btn-primary-glow" onclick={() => { generateAIReport(); activeIssue = null; }}>
						<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polygon points="13 2 3 14 12 14 11 22 21 10 12 10 13 2"/></svg>
						Generate Full AI Strategy
					</button>
				</div>
			</div>
		</div>
	</div>
{/if}

<!-- Strategic AI Report Modal -->
{#if showAIModal}
	<div class="slideover-overlay" use:dismiss={() => showAIModal = false}>
		<div class="slideover-panel" style="max-width: 750px;">
			<div class="drawer-header">
				<div>
					<h2 class="drawer-title">Technical SEO Strategic Master Plan</h2>
					<p style="font-size: 0.85rem; color: #94A3B8; margin-top: 0.25rem;">Prioritized architectural fixes for {auditData?.domain}</p>
				</div>
				<div style="display: flex; gap: 0.5rem; align-items: center;">
					{#if aiReportContent}
						<button class="btn-secondary-glass" onclick={downloadAIReport}>
							Download .MD
						</button>
					{/if}
					<button class="btn-secondary-glass" onclick={() => showAIModal = false}>✕</button>
				</div>
			</div>

			<div class="drawer-body">
				{#if aiGenerating && !aiReportContent}
					<div class="empty-state-box">
						<span class="spinner"></span>
						<p>Formulating technical SEO remediation strategy...</p>
					</div>
				{:else if aiError}
					<div class="error-banner">{aiError}</div>
				{:else if aiReportContent}
					<pre class="code-box-full"><code>{aiReportContent}</code></pre>
					{#if aiGenerating}
						<span class="spinner" style="margin-top: 0.5rem;"></span>
					{/if}
				{/if}
			</div>
		</div>
	</div>
{/if}

<style>
	.seo-audit-container {
		display: flex;
		flex-direction: column;
		gap: 2rem;
		max-width: 1200px;
	}

	.audit-header {
		display: flex;
		justify-content: space-between;
		align-items: flex-end;
	}

	.header-actions {
		display: flex;
		gap: 0.75rem;
		align-items: center;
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

	/* Overview Grid */
	.overview-grid {
		display: grid;
		grid-template-columns: 1.2fr 1fr;
		gap: 1.25rem;
	}

	.circular-grade {
		width: 56px;
		height: 56px;
		border-radius: 50%;
		background: rgba(59, 130, 246, 0.15);
		border: 2px solid #3B82F6;
		display: flex;
		align-items: center;
		justify-content: center;
		box-shadow: 0 0 20px rgba(59, 130, 246, 0.35);
	}

	.grade-text {
		font-size: 1.6rem;
		font-weight: 600;
		color: #60A5FA;
	}

	.circular-grade.grade-A-plus, .circular-grade.grade-A { border-color: #10B981; }
	.circular-grade.grade-A-plus .grade-text, .circular-grade.grade-A .grade-text { color: #34D399; }
	.circular-grade.grade-B-plus, .circular-grade.grade-B { border-color: #3B82F6; }
	.circular-grade.grade-B-plus .grade-text, .circular-grade.grade-B .grade-text { color: #60A5FA; }
	.circular-grade.grade-C-plus, .circular-grade.grade-C { border-color: #F59E0B; }
	.circular-grade.grade-C-plus .grade-text, .circular-grade.grade-C .grade-text { color: #FBBF24; }
	.circular-grade.grade-D, .circular-grade.grade-F { border-color: #EF4444; }
	.circular-grade.grade-D .grade-text, .circular-grade.grade-F .grade-text { color: #F87171; }

	.sev-summary-cards {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: 0.75rem;
	}

	.sev-card {
		background: rgba(17, 24, 39, 0.4);
		backdrop-filter: blur(16px);
		border: 1px solid rgba(255, 255, 255, 0.06);
		border-radius: 12px;
		padding: 1rem 1.25rem;
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
		cursor: pointer;
		text-align: left;
		transition: all 0.2s cubic-bezier(0.16, 1, 0.3, 1);
	}

	.sev-card:hover {
		background: rgba(30, 41, 59, 0.5);
		transform: translateY(-2px);
	}

	.sev-card.active {
		background: rgba(30, 41, 59, 0.7);
		border-color: rgba(59, 130, 246, 0.5);
		box-shadow: 0 0 16px -4px rgba(59, 130, 246, 0.25);
	}

	.sev-top {
		display: flex;
		align-items: center;
		justify-content: space-between;
		color: #94A3B8;
		font-size: 0.8rem;
		font-weight: 450;
	}

	.sev-count {
		font-size: 1.5rem;
		font-weight: 550;
		color: #F1F5F9;
		line-height: 1;
	}

	.sev-dot {
		width: 8px;
		height: 8px;
		border-radius: 50%;
	}

	.sev-dot.high { background: #F97316; box-shadow: 0 0 8px #F97316; }
	.sev-dot.med { background: #FACC15; box-shadow: 0 0 8px #FACC15; }
	.sev-dot.low { background: #3B82F6; box-shadow: 0 0 8px #3B82F6; }

	/* Category Cards */
	.category-cards-grid {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
		gap: 0.85rem;
	}

	.cat-card {
		background: rgba(17, 24, 39, 0.3);
		backdrop-filter: blur(16px);
		border: 1px solid rgba(255, 255, 255, 0.05);
		border-radius: 12px;
		padding: 1.15rem;
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
		cursor: pointer;
		text-align: left;
		transition: all 0.2s ease;
	}

	.cat-card:hover {
		background: rgba(30, 41, 59, 0.45);
		border-color: rgba(255, 255, 255, 0.12);
		transform: translateY(-2px);
	}

	.cat-card.active {
		background: rgba(30, 41, 59, 0.7);
		border-color: #3B82F6;
		box-shadow: 0 0 20px -4px rgba(59, 130, 246, 0.3);
	}

	.cat-top {
		display: flex;
		align-items: center;
		justify-content: space-between;
	}

	.cat-title {
		font-size: 0.9rem;
		font-weight: 500;
		color: #F1F5F9;
	}

	.cat-badge {
		background: rgba(255, 255, 255, 0.08);
		color: #CBD5E1;
		font-size: 0.75rem;
		padding: 2px 7px;
		border-radius: 999px;
		font-weight: 500;
	}

	.cat-desc {
		font-size: 0.78rem;
		color: #94A3B8;
		margin: 0;
	}

	.cat-distribution {
		display: flex;
		gap: 0.4rem;
		flex-wrap: wrap;
	}

	.dist-tag {
		font-size: 0.7rem;
		padding: 2px 6px;
		border-radius: 4px;
		font-weight: 500;
	}

	.dist-tag.high { background: rgba(249, 115, 22, 0.15); color: #FDBA74; }
	.dist-tag.med { background: rgba(250, 204, 21, 0.15); color: #FDE047; }
	.dist-tag.low { background: rgba(59, 130, 246, 0.15); color: #93C5FD; }
	.dist-tag.pass { background: rgba(16, 185, 129, 0.15); color: #34D399; }

	/* Filter Toolbar */
	.filters-toolbar {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 1rem;
		flex-wrap: wrap;
	}

	.search-bar-wrap {
		position: relative;
		flex: 1;
		min-width: 280px;
		display: flex;
		align-items: center;
	}

	.search-icon {
		position: absolute;
		left: 1.25rem;
		color: #64748B;
		pointer-events: none;
	}

	.search-bar-wrap input {
		width: 100%;
		padding-left: 3rem;
		font-size: 0.88rem;
		font-weight: 350;
	}

	.active-filter-indicator {
		font-size: 0.82rem;
		color: #94A3B8;
	}

	/* Modular Issue Cards */
	.issues-list {
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
	}

	.issue-card {
		position: relative;
		background: rgba(17, 24, 39, 0.4);
		backdrop-filter: blur(16px);
		border: 1px solid rgba(255, 255, 255, 0.05);
		border-radius: 12px;
		padding: 1.25rem 1.5rem;
		display: flex;
		gap: 1.25rem;
		cursor: pointer;
		overflow: hidden;
		transition: all 0.2s cubic-bezier(0.16, 1, 0.3, 1);
	}

	.issue-card:hover {
		background: rgba(30, 41, 59, 0.5);
		border-color: rgba(255, 255, 255, 0.12);
		transform: translateX(2px);
		box-shadow: 0 8px 24px -4px rgba(0, 0, 0, 0.4);
	}

	.stripe {
		position: absolute;
		left: 0;
		top: 0;
		bottom: 0;
		width: 4px;
	}

	.sev-bg-high { background: #F97316; box-shadow: 0 0 10px #F97316; }
	.sev-bg-medium { background: #FACC15; box-shadow: 0 0 10px #FACC15; }
	.sev-bg-low { background: #3B82F6; box-shadow: 0 0 10px #3B82F6; }

	.issue-content {
		display: flex;
		flex-direction: column;
		gap: 0.65rem;
		flex: 1;
	}

	.issue-top {
		display: flex;
		align-items: center;
		justify-content: space-between;
	}

	.title-group {
		display: flex;
		align-items: center;
		gap: 0.65rem;
		flex-wrap: wrap;
	}

	.sev-pill {
		font-size: 0.7rem;
		font-weight: 500;
		padding: 2px 8px;
		border-radius: 6px;
		letter-spacing: 0.04em;
	}

	.sev-pill.high { background: rgba(249, 115, 22, 0.15); color: #FDBA74; border: 1px solid rgba(249, 115, 22, 0.3); }
	.sev-pill.medium { background: rgba(250, 204, 21, 0.15); color: #FDE047; border: 1px solid rgba(250, 204, 21, 0.3); }
	.sev-pill.low { background: rgba(59, 130, 246, 0.15); color: #93C5FD; border: 1px solid rgba(59, 130, 246, 0.3); }

	.category-pill {
		background: rgba(255, 255, 255, 0.06);
		color: #94A3B8;
		font-size: 0.7rem;
		padding: 2px 6px;
		border-radius: 4px;
		font-weight: 500;
	}

	.issue-title {
		font-size: 0.95rem;
		font-weight: 500;
		color: #F1F5F9;
		margin: 0;
	}

	.btn-micro {
		background: rgba(59, 130, 246, 0.12);
		border: 1px solid rgba(59, 130, 246, 0.3);
		color: #93C5FD;
		font-size: 0.75rem;
		font-weight: 450;
		padding: 0.3rem 0.75rem;
		border-radius: 6px;
		cursor: pointer;
		transition: all 0.15s ease;
	}

	.btn-micro:hover {
		background: rgba(59, 130, 246, 0.25);
		color: #ffffff;
	}

	.issue-msg {
		font-size: 0.875rem;
		color: #CBD5E1;
		line-height: 1.45;
		margin: 0;
		display: -webkit-box;
		-webkit-line-clamp: 2;
		line-clamp: 2;
		-webkit-box-orient: vertical;
		overflow: hidden;
	}

	.issue-bottom {
		display: flex;
		align-items: center;
		justify-content: space-between;
	}

	.url-tag {
		display: flex;
		align-items: center;
		gap: 6px;
		font-family: var(--font-mono);
		font-size: 0.75rem;
		color: #94A3B8;
		max-width: 90%;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}

	/* Drawer Details */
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
		letter-spacing: -0.02em;
	}

	.drawer-body {
		display: flex;
		flex-direction: column;
		gap: 1.5rem;
	}

	.detail-section {
		display: flex;
		flex-direction: column;
		gap: 0.4rem;
	}

	.section-lbl {
		font-size: 0.72rem;
		font-weight: 500;
		color: #64748B;
		letter-spacing: 0.06em;
	}

	.code-box {
		background: rgba(15, 23, 42, 0.7);
		border: 1px solid rgba(255, 255, 255, 0.06);
		padding: 0.75rem 1rem;
		border-radius: 8px;
		font-size: 0.85rem;
		color: #F1F5F9;
		word-break: break-all;
	}

	.detail-desc {
		font-size: 0.9rem;
		color: #CBD5E1;
		line-height: 1.6;
		font-weight: 350;
		margin: 0;
	}

	.remediation-box {
		background: rgba(59, 130, 246, 0.08);
		border: 1px solid rgba(59, 130, 246, 0.25);
		border-radius: 8px;
		padding: 1rem 1.25rem;
		font-size: 0.88rem;
		color: #E2E8F0;
		line-height: 1.5;
	}

	.drawer-actions {
		display: flex;
		gap: 0.75rem;
		margin-top: 1rem;
	}

	.code-box-full {
		background: rgba(15, 23, 42, 0.8);
		border: 1px solid rgba(255, 255, 255, 0.08);
		border-radius: 10px;
		padding: 1.25rem;
		font-family: var(--font-mono);
		font-size: 0.82rem;
		color: #F1F5F9;
		line-height: 1.6;
		overflow-x: auto;
		white-space: pre-wrap;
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

	.error-banner {
		background: rgba(239, 68, 68, 0.1);
		border: 1px solid #EF4444;
		border-radius: 8px;
		padding: 1rem;
		color: #FCA5A5;
		font-size: 0.85rem;
	}

	/* View Mode Toggle */
	.view-mode-toggle {
		display: inline-flex;
		background: rgba(17, 24, 39, 0.8);
		backdrop-filter: blur(16px);
		padding: 4px;
		border-radius: var(--radius-md);
		gap: 4px;
		border: 1px solid var(--border-glass);
	}

	.segment-btn {
		padding: 0.5rem 1rem;
		font-size: 0.8rem;
		font-weight: 400;
		color: var(--text-muted);
		border-radius: var(--radius-sm);
		transition: all 0.2s cubic-bezier(0.16, 1, 0.3, 1);
		border: none;
		background: transparent;
		cursor: pointer;
		display: inline-flex;
		align-items: center;
		gap: 0.5rem;
	}

	.segment-btn:hover {
		color: var(--text-bright);
	}

	.segment-btn.active {
		background: var(--bg-surface-elevated);
		color: var(--text-bright);
		box-shadow: 0 4px 14px rgba(0, 0, 0, 0.35);
		font-weight: 500;
	}

	/* Page Tree View */
	.page-tree-list {
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
	}

	.page-tree-node {
		background: rgba(17, 24, 39, 0.3);
		backdrop-filter: blur(16px);
		border: 1px solid rgba(255, 255, 255, 0.05);
		border-radius: 12px;
		overflow: hidden;
	}

	.page-tree-header {
		display: flex;
		align-items: center;
		justify-content: space-between;
		padding: 1rem 1.25rem;
		cursor: pointer;
		transition: background 0.15s ease;
		gap: 1rem;
	}

	.page-tree-header:hover {
		background: rgba(30, 41, 59, 0.4);
	}

	.page-tree-main {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		flex: 1;
		min-width: 0;
	}

	.tree-expander {
		font-size: 0.7rem;
		color: #94A3B8;
		width: 1rem;
		text-align: center;
		transition: transform 0.15s ease;
		flex-shrink: 0;
	}

	.page-url-info {
		display: flex;
		flex-direction: column;
		gap: 0.35rem;
		min-width: 0;
		flex: 1;
	}

	.page-url {
		font-family: var(--font-mono);
		font-size: 0.85rem;
		color: #F1F5F9;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}

	.page-meta {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		flex-wrap: wrap;
	}

	.page-issue-count {
		font-size: 0.75rem;
		color: #94A3B8;
		font-weight: 400;
	}

	.page-categories {
		display: flex;
		gap: 0.4rem;
		flex-wrap: wrap;
		flex-shrink: 0;
	}

	.page-tree-children {
		border-top: 1px solid rgba(255, 255, 255, 0.06);
		background: rgba(15, 23, 42, 0.3);
		padding: 0.5rem;
		animation: slideDown 0.15s ease;
	}

	@keyframes slideDown {
		from { opacity: 0; transform: translateY(-4px); }
		to { opacity: 1; transform: translateY(0); }
	}

	.page-tree-children .issue-card {
		margin-bottom: 0.5rem;
		cursor: pointer;
	}

	.page-tree-children .issue-card:hover {
		background: rgba(30, 41, 59, 0.5);
		border-color: rgba(255, 255, 255, 0.12);
		transform: translateX(2px);
		box-shadow: 0 8px 24px -4px rgba(0, 0, 0, 0.4);
	}

	.page-tree-children .issue-card:last-child {
		margin-bottom: 0;
	}
</style>
