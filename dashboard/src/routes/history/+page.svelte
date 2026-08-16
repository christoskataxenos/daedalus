<script lang="ts">
	import { formatDateTime } from '$lib';

	let scans = $state<any[]>([]);
	let search = $state('');
	let filteredScans = $derived(
		scans.filter(s => {
			const target = String(s.domain || s.project_path || s.url || '').toLowerCase();
			return target.includes((search || '').toLowerCase());
		})
	);

	$effect(() => {
		fetch('/api/v1/scan')
			.then(r => r.json())
			.then(data => {
				scans = Array.isArray(data) ? data : [];
			})
			.catch(e => {
				console.error(e);
				scans = [];
			});
	});

	async function deleteScan(id: number | string) {
		if (confirm('Are you sure you want to delete this scan?')) {
			scans = scans.filter(s => s.id !== id);
			try {
				await fetch(`/api/v1/scan/${id}`, { method: 'DELETE' });
			} catch (e) {
				console.error('Failed to delete scan:', e);
			}
		}
	}

	function getSeverityColor(score: number): string {
		if (score >= 90) return '#10B981';
		if (score >= 70) return '#F59E0B';
		return '#EF4444';
	}

	function getGradeColor(grade: string): string {
		if (!grade) return '#94A3B8';
		if (grade.includes('A')) return '#10B981';
		if (grade.includes('B')) return '#3B82F6';
		if (grade.includes('C')) return '#F59E0B';
		return '#EF4444';
	}
</script>

<div class="history-container">
	<!-- Header -->
	<header class="history-header">
		<div>
			<div class="meta-label">WEB INTELLIGENCE & ARCHITECTURE</div>
			<h1 class="page-title">Crawl History</h1>
			<p class="page-subtitle">Review past SEO audits and track progress over time.</p>
		</div>
		<div class="header-actions">
			<div class="search-bar-wrap">
				<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" class="search-icon">
					<circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/>
				</svg>
				<input type="text" bind:value={search} placeholder="Search domains..." />
			</div>
		</div>
	</header>

	<!-- Stats Summary -->
	{#if filteredScans.length > 0}
	<div class="stats-summary">
		<div class="stat-card">
			<div class="stat-value">{filteredScans.length}</div>
			<div class="stat-label">Total Audits</div>
		</div>
		<div class="stat-card">
			<div class="stat-value">
				{filteredScans.reduce((a, b) => a + (b.pages_crawled || b.pages || 0), 0)}
			</div>
			<div class="stat-label">Pages Crawled</div>
		</div>
		<div class="stat-card">
			<div class="stat-value">
				{filteredScans.reduce((a, b) => a + (b.findings_count || 0), 0)}
			</div>
			<div class="stat-label">Total Findings</div>
		</div>
		<div class="stat-card">
			<div class="stat-value">
				{Math.round(filteredScans.reduce((a, b) => a + (b.score || 0), 0) / filteredScans.length || 0)}
			</div>
			<div class="stat-label">Avg Health Score</div>
		</div>
	</div>
	{/if}

	<!-- Scans List -->
	{#if filteredScans.length === 0}
		<div class="empty-state-box">
			<svg width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" style="color: var(--text-muted);">
				<path d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z"/>
			</svg>
			<p>No crawl history found. Run an audit from the System Cockpit to get started.</p>
		</div>
	{:else}
		<div class="scans-list">
			{#each filteredScans as scan}
				<a href="/audit?id={scan.id}" class="scan-card">
					<div class="scan-main">
						<div class="scan-domain">{scan.domain}</div>
						<div class="scan-meta">
							<span class="scan-date">{formatDateTime(scan.completed_at || scan.started_at || scan.date)}</span>
							<span class="scan-pages">{scan.pages_crawled ?? scan.pages ?? 0} pages</span>
						</div>
					</div>
					<div class="scan-score-section">
						<div class="score-circle" style="--score-color: {getSeverityColor(scan.score || 0)}">
							<span>{Math.round(scan.score || 0)}</span>
						</div>
						<div class="grade-badge" style="color: {getGradeColor(scan.grade || '')}">{scan.grade || '—'}</div>
					</div>
					<div class="scan-findings">
						<span class="finding-pill critical">{scan.critical_count ?? 0}</span>
						<span class="finding-pill high">{scan.high_count ?? 0}</span>
						<span class="finding-pill medium">{scan.medium_count ?? 0}</span>
						<span class="finding-pill low">{scan.low_count ?? 0}</span>
					</div>
					<div class="scan-action">
						<button class="btn-delete" onclick={(e) => { e.preventDefault(); e.stopPropagation(); deleteScan(scan.id); }} title="Delete">
							<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
								<polyline points="3 6 5 6 21 6"/>
								<path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/>
							</svg>
						</button>
					</div>
				</a>
			{/each}
		</div>
	{/if}
</div>

<style>
	.history-container {
		display: flex;
		flex-direction: column;
		gap: 2rem;
		max-width: 1200px;
	}

	.history-header {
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

	.search-bar-wrap {
		position: relative;
		flex: 1;
		min-width: 300px;
		max-width: 400px;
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
		background: rgba(17, 24, 39, 0.7);
		border: 1px solid rgba(255, 255, 255, 0.08);
		color: #F1F5F9;
		font-family: var(--font-sans);
		border-radius: var(--radius-md);
		padding: 0.7rem 1.25rem;
		transition: all 0.2s ease;
	}

	.search-bar-wrap input:focus {
		border-color: rgba(59, 130, 246, 0.5);
		box-shadow: 0 0 0 3px rgba(59, 130, 246, 0.15);
		outline: none;
	}

	/* Stats Summary */
	.stats-summary {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
		gap: 1rem;
	}

	.stat-card {
		background: rgba(17, 24, 39, 0.4);
		backdrop-filter: blur(16px);
		border: 1px solid rgba(255, 255, 255, 0.05);
		border-radius: 12px;
		padding: 1.5rem;
		text-align: center;
		transition: all 0.2s ease;
	}

	.stat-card:hover {
		background: rgba(30, 41, 59, 0.5);
		border-color: rgba(255, 255, 255, 0.12);
		transform: translateY(-2px);
	}

	.stat-value {
		font-size: 2rem;
		font-weight: 600;
		color: #F1F5F9;
		line-height: 1;
		margin-bottom: 0.5rem;
	}

	.stat-label {
		font-size: 0.8rem;
		color: #94A3B8;
		font-weight: 400;
		text-transform: uppercase;
		letter-spacing: 0.04em;
	}

	/* Scans List */
	.scans-list {
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
	}

	.scan-card {
		display: grid;
		grid-template-columns: 2fr 0.8fr 1.5fr 1fr auto;
		gap: 1.5rem;
		align-items: center;
		background: rgba(17, 24, 39, 0.4);
		backdrop-filter: blur(16px);
		border: 1px solid rgba(255, 255, 255, 0.05);
		border-radius: 12px;
		padding: 1.25rem 1.5rem;
		text-decoration: none;
		color: inherit;
		transition: all 0.2s cubic-bezier(0.16, 1, 0.3, 1);
	}

	.scan-card:hover {
		background: rgba(30, 41, 59, 0.5);
		border-color: rgba(255, 255, 255, 0.12);
		transform: translateX(2px);
		box-shadow: 0 8px 24px -4px rgba(0, 0, 0, 0.4);
	}

	.scan-main {
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
		min-width: 0;
	}

	.scan-domain {
		font-size: 1rem;
		font-weight: 550;
		color: #F1F5F9;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}

	.scan-meta {
		display: flex;
		align-items: center;
		gap: 1rem;
		font-size: 0.75rem;
		color: #94A3B8;
		flex-wrap: wrap;
	}

	.scan-score-section {
		display: flex;
		align-items: center;
		gap: 1rem;
		justify-content: flex-end;
	}

	.score-circle {
		width: 56px;
		height: 56px;
		border-radius: 50%;
		display: flex;
		align-items: center;
		justify-content: center;
		background: rgba(59, 130, 246, 0.15);
		border: 2px solid var(--score-color, #3B82F6);
		box-shadow: 0 0 20px rgba(59, 130, 246, 0.35);
		font-size: 1.25rem;
		font-weight: 600;
		color: var(--score-color, #60A5FA);
	}

	.grade-badge {
		font-size: 1.5rem;
		font-weight: 600;
	}

	.scan-findings {
		display: flex;
		gap: 0.4rem;
		align-items: center;
	}

	.finding-pill {
		font-size: 0.7rem;
		font-weight: 500;
		padding: 2px 8px;
		border-radius: 6px;
		min-width: 2.5rem;
		text-align: center;
	}

	.finding-pill.critical { background: rgba(239, 68, 68, 0.15); color: #FCA5A5; border: 1px solid rgba(239, 68, 68, 0.3); }
	.finding-pill.high { background: rgba(249, 115, 22, 0.15); color: #FDBA74; border: 1px solid rgba(249, 115, 22, 0.3); }
	.finding-pill.medium { background: rgba(250, 204, 21, 0.15); color: #FDE047; border: 1px solid rgba(250, 204, 21, 0.3); }
	.finding-pill.low { background: rgba(59, 130, 246, 0.15); color: #93C5FD; border: 1px solid rgba(59, 130, 246, 0.3); }

	.scan-action {
		display: flex;
		justify-content: flex-end;
	}

	.btn-delete {
		background: transparent;
		border: 1px solid rgba(239, 68, 68, 0.3);
		color: #FCA5A5;
		padding: 0.5rem;
		border-radius: 8px;
		cursor: pointer;
		transition: all 0.15s ease;
		display: flex;
		align-items: center;
		justify-content: center;
	}

	.btn-delete:hover {
		background: rgba(239, 68, 68, 0.15);
		border-color: #EF4444;
		color: #F87171;
	}

	.empty-state-box {
		padding: 4rem 2rem;
		text-align: center;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 1rem;
		color: #94A3B8;
		background: rgba(17, 24, 39, 0.3);
		backdrop-filter: blur(16px);
		border: 1px solid rgba(255, 255, 255, 0.05);
		border-radius: 16px;
	}

	/* Responsive */
	@media (max-width: 900px) {
		.scan-card {
			grid-template-columns: 1fr;
			gap: 1rem;
		}
		.scan-score-section {
			justify-content: flex-start;
		}
		.scan-findings {
			justify-content: flex-start;
		}
		.scan-action {
			justify-content: flex-start;
		}
	}
</style>