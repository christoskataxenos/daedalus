<script lang="ts">
	import { onMount } from 'svelte';
	import { formatDate } from '$lib';

	interface Control {
		id: string;
		name: string;
		category: string;
		applicable: boolean;
		justification: string | null;
		implementation_status: string;
		evidence_path: string | null;
		last_reviewed: string | null;
	}

	let controls = $state<Control[]>([]);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let filterCategory = $state('all');
	let filterStatus = $state('all');
	let searchQuery = $state('');

	async function fetchControls() {
		try {
			const res = await fetch('/api/v1/controls');
			if (!res.ok) throw new Error('Failed to fetch controls');
			controls = await res.json();
		} catch (err) {
			error = err instanceof Error ? err.message : 'Unknown error';
		} finally {
			loading = false;
		}
	}

	function filteredControls() {
		return controls.filter(c => {
			if (filterCategory !== 'all' && c.category !== filterCategory) return false;
			if (filterStatus !== 'all' && c.implementation_status !== filterStatus) return false;
			if (searchQuery && !c.name.toLowerCase().includes(searchQuery.toLowerCase()) && 
				!c.id.toLowerCase().includes(searchQuery.toLowerCase())) return false;
			return true;
		});
	}

	function getCategories() {
		const cats = new Set(controls.map(c => c.category));
		return Array.from(cats).sort();
	}

	function getStatuses() {
		const statuses = new Set(controls.map(c => c.implementation_status));
		return Array.from(statuses).sort();
	}

	function statusIcon(status: string) {
		switch (status) {
			case 'implemented': return '✅';
			case 'in_progress': return '🔄';
			case 'not_started': return '⏳';
			case 'na': return '➖';
			default: return '❓';
		}
	}

	function statusLabel(status: string) {
		return status.replace('_', ' ').replace(/\b\w/g, l => l.toUpperCase());
	}

	function categoryLabel(cat: string) {
		return cat.charAt(0).toUpperCase() + cat.slice(1);
	}

	onMount(() => {
		fetchControls();
	});
</script>

<div class="page">
	<header class="page-header">
		<div class="header-content">
			<div>
				<h1>Controls Matrix</h1>
				<p class="subtitle">ISO 27001:2022 Annex A controls tracking</p>
			</div>
			<div class="header-actions">
				<button class="btn btn-primary" on:click={fetchControls}>
					<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
						<path d="M23 4v6h-6"></path>
						<path d="M1 20v-6h6"></path>
						<path d="M3.51 9a9 9 0 0 1 14.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0 0 20.49 15"></path>
					</svg>
					Refresh
				</button>
				<a href="/controls/export" class="btn btn-secondary">
					<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
						<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"></path>
						<polyline points="7 10 12 15 17 10"></polyline>
						<line x1="12" y1="15" x2="12" y2="3"></line>
					</svg>
					Export CSV
				</a>
			</div>
		</div>
	</header>

	{#if loading}
		<div class="loading-state">
			<div class="spinner"></div>
			<p>Loading controls...</p>
		</div>
	{:else if error}
		<div class="error-banner">
			<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
				<circle cx="12" cy="12" r="10"></circle>
				<line x1="12" y1="8" x2="12" y2="12"></line>
				<line x1="12" y1="16" x2="12.01" y2="16"></line>
			</svg>
			<span>{error}</span>
			<button class="btn btn-sm" on:click={fetchControls}>Retry</button>
		</div>
	{:else}
		<!-- Filters -->
		<div class="filters-bar">
			<div class="filter-group">
				<label for="category-filter" class="sr-only">Category</label>
				<select id="category-filter" bind:value={filterCategory}>
					<option value="all">All Categories</option>
					{#each getCategories() as cat}
						<option value={cat}>{categoryLabel(cat)}</option>
					{/each}
				</select>
			</div>
			<div class="filter-group">
				<label for="status-filter" class="sr-only">Status</label>
				<select id="status-filter" bind:value={filterStatus}>
					<option value="all">All Statuses</option>
					{#each getStatuses() as status}
						<option value={status}>{statusLabel(status)}</option>
					{/each}
				</select>
			</div>
			<div class="filter-group search-group">
				<label for="search" class="sr-only">Search</label>
				<div class="search-input-wrapper">
					<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
						<circle cx="11" cy="11" r="8"></circle>
						<line x1="21" y1="21" x2="16.65" y2="16.65"></line>
					</svg>
					<input id="search" type="text" placeholder="Search controls..." bind:value={searchQuery} />
				</div>
			</div>
			<div class="filter-results">
				{filteredControls().length} of {controls.length} controls
			</div>
		</div>

		<!-- Controls Table -->
		<div class="table-container">
			<table class="controls-table">
				<thead>
					<tr>
						<th scope="col">Control</th>
						<th scope="col">Name</th>
						<th scope="col">Category</th>
						<th scope="col">Applicable</th>
						<th scope="col">Status</th>
						<th scope="col">Evidence</th>
						<th scope="col">Last Reviewed</th>
						<th scope="col">Actions</th>
					</tr>
				</thead>
				<tbody>
					{#each filteredControls() as control}
						<tr>
							<td class="control-id">
								<code>{control.id}</code>
							</td>
							<td class="control-name">{control.name}</td>
							<td>
								<span class="category-badge">{categoryLabel(control.category)}</span>
							</td>
							<td class="text-center">
								{#if control.applicable}
									<span class="badge yes">Yes</span>
								{:else}
									<span class="badge no">No</span>
								{/if}
							</td>
							<td>
								<span class="status-badge {control.implementation_status}">
									<span class="status-dot"></span>
									{statusIcon(control.implementation_status)} {statusLabel(control.implementation_status)}
								</span>
							</td>
							<td>
								{#if control.evidence_path}
									<a href={control.evidence_path} target="_blank" class="evidence-link">
										<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
											<path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"></path>
											<polyline points="14 2 14 8 20 8"></polyline>
										</svg>
										View
									</a>
								{:else}
									<span class="no-evidence">—</span>
								{/if}
							</td>
							<td class="text-muted">
								{#if control.last_reviewed}
									{formatDate(control.last_reviewed)}
								{:else}
									—
								{/if}
							</td>
							<td>
								<div class="action-buttons">
									<button class="btn btn-sm btn-ghost" title="Edit status">
										<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
											<path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7"></path>
											<path d="M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5a2.121 2.121 0 0 1 3 3z"></path>
										</svg>
									</button>
									<button class="btn btn-sm btn-ghost" title="View evidence">
										<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
											<path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"></path>
											<circle cx="12" cy="12" r="3"></circle>
										</svg>
									</button>
								</div>
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>

		{#if filteredControls().length === 0}
			<div class="empty-state">
				<svg width="48" height="48" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
					<circle cx="11" cy="11" r="8"></circle>
					<line x1="21" y1="21" x2="16.65" y2="16.65"></line>
				</svg>
				<h3>No controls found</h3>
				<p>Try adjusting your filters or search query</p>
			</div>
		{/if}

		<!-- Summary Stats -->
		<div class="summary-stats">
			<div class="stat">
				<span class="stat-value">{controls.filter(c => c.applicable && c.implementation_status === 'implemented').length}</span>
				<span class="stat-label">Implemented</span>
			</div>
			<div class="stat">
				<span class="stat-value">{controls.filter(c => c.applicable && c.implementation_status === 'in_progress').length}</span>
				<span class="stat-label">In Progress</span>
			</div>
			<div class="stat">
				<span class="stat-value">{controls.filter(c => c.applicable && c.implementation_status === 'not_started').length}</span>
				<span class="stat-label">Not Started</span>
			</div>
			<div class="stat">
				<span class="stat-value">{controls.filter(c => !c.applicable).length}</span>
				<span class="stat-label">Not Applicable</span>
			</div>
		</div>
	{/if}
</div>

<style>
	.page {
		animation: fadeIn 300ms ease;
	}

	@keyframes fadeIn {
		from { opacity: 0; transform: translateY(8px); }
		to { opacity: 1; transform: translateY(0); }
	}

	/* Page header */
	.page-header {
		margin-bottom: 1.5rem;
	}

	.header-content {
		display: flex;
		align-items: flex-start;
		justify-content: space-between;
		gap: 1rem;
		flex-wrap: wrap;
	}

	.header-content h1 {
		margin: 0 0 0.25rem;
		font-size: 1.75rem;
		font-weight: 700;
		color: var(--text-primary);
		letter-spacing: -0.02em;
	}

	.subtitle {
		margin: 0;
		color: var(--text-secondary);
		font-size: 1rem;
	}

	.header-actions {
		display: flex;
		gap: 0.75rem;
	}

	/* Loading & Error */
	.loading-state {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		padding: 4rem;
		color: var(--text-muted);
		gap: 1rem;
	}

	.spinner {
		width: 40px;
		height: 40px;
		border: 3px solid var(--bg-hover);
		border-top-color: var(--accent-blue);
		border-radius: 50%;
		animation: spin 1s linear infinite;
	}

	@keyframes spin {
		to { transform: rotate(360deg); }
	}

	.error-banner {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		padding: 1rem 1.25rem;
		background: rgba(243, 139, 168, 0.15);
		border: 1px solid #f38ba8;
		border-radius: var(--radius-md);
		color: #f38ba8;
		margin-bottom: 1.5rem;
	}

	.error-banner button {
		margin-left: auto;
	}

	/* Filters */
	.filters-bar {
		display: flex;
		align-items: center;
		gap: 1rem;
		padding: 1rem 1.25rem;
		background: var(--bg-secondary);
		border: 1px solid var(--border-color);
		border-radius: var(--radius-lg);
		margin-bottom: 1rem;
		flex-wrap: wrap;
	}

	.filter-group {
		display: flex;
		align-items: center;
		gap: 0.5rem;
	}

	.filter-group select {
		padding: 0.5rem 0.75rem;
		background: var(--bg-primary);
		border: 1px solid var(--border-color);
		border-radius: var(--radius-sm);
		color: var(--text-primary);
		font-size: 0.875rem;
		min-width: 180px;
		cursor: pointer;
		transition: all var(--transition);
	}

	.filter-group select:hover,
	.filter-group select:focus {
		border-color: var(--accent-blue);
		outline: none;
	}

	.search-group {
		flex: 1;
		max-width: 400px;
	}

	.search-input-wrapper {
		position: relative;
		width: 100%;
	}

	.search-input-wrapper svg {
		position: absolute;
		left: 0.75rem;
		top: 50%;
		transform: translateY(-50%);
		color: var(--text-muted);
		pointer-events: none;
	}

	.search-input-wrapper input {
		width: 100%;
		padding: 0.5rem 0.75rem 0.5rem 2.5rem;
		background: var(--bg-primary);
		border: 1px solid var(--border-color);
		border-radius: var(--radius-sm);
		color: var(--text-primary);
		font-size: 0.875rem;
		transition: all var(--transition);
	}

	.search-input-wrapper input:focus {
		border-color: var(--accent-blue);
		outline: none;
		box-shadow: 0 0 0 3px rgba(137, 180, 250, 0.15);
	}

	.filter-results {
		margin-left: auto;
		font-size: 0.875rem;
		color: var(--text-muted);
		white-space: nowrap;
	}

	/* Table */
	.table-container {
		background: var(--bg-secondary);
		border: 1px solid var(--border-color);
		border-radius: var(--radius-lg);
		overflow: hidden;
	}

	.controls-table {
		width: 100%;
		border-collapse: collapse;
		font-size: 0.875rem;
	}

	.controls-table th,
	.controls-table td {
		padding: 0.875rem 1rem;
		text-align: left;
		border-bottom: 1px solid var(--border-color);
	}

	.controls-table th {
		background: var(--bg-tertiary);
		font-weight: 600;
		color: var(--text-secondary);
		font-size: 0.75rem;
		text-transform: uppercase;
		letter-spacing: 0.05em;
		white-space: nowrap;
	}

	.controls-table tbody tr {
		transition: background var(--transition);
	}

	.controls-table tbody tr:hover {
		background: var(--bg-hover);
	}

	.controls-table tbody tr:last-child td {
		border-bottom: none;
	}

	.control-id code {
		background: var(--bg-primary);
		padding: 0.125rem 0.375rem;
		border-radius: var(--radius-sm);
		font-size: 0.8125rem;
		color: var(--accent-blue);
		font-family: 'JetBrains Mono', monospace;
	}

	.control-name {
		font-weight: 500;
		color: var(--text-primary);
		max-width: 300px;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}

	.category-badge {
		display: inline-block;
		padding: 0.125rem 0.5rem;
		background: var(--bg-tertiary);
		border-radius: var(--radius-sm);
		font-size: 0.7rem;
		font-weight: 500;
		color: var(--text-secondary);
		text-transform: capitalize;
	}

	.text-center { text-align: center; }
	.text-muted { color: var(--text-muted); }

	.badge {
		display: inline-block;
		padding: 0.125rem 0.5rem;
		border-radius: var(--radius-sm);
		font-size: 0.7rem;
		font-weight: 600;
	}

	.badge.yes { background: rgba(166, 227, 161, 0.15); color: var(--accent-green); }
	.badge.no { background: rgba(137, 180, 250, 0.15); color: var(--accent-blue); }

	.status-badge {
		display: inline-flex;
		align-items: center;
		gap: 0.375rem;
		padding: 0.25rem 0.625rem;
		border-radius: 9999px;
		font-size: 0.75rem;
		font-weight: 500;
		white-space: nowrap;
	}

	.status-badge.implemented { background: rgba(166, 227, 161, 0.15); color: var(--accent-green); }
	.status-badge.in_progress { background: rgba(249, 226, 175, 0.15); color: var(--accent-yellow); }
	.status-badge.not_started { background: rgba(243, 139, 168, 0.15); color: var(--accent-red); }
	.status-badge.na { background: var(--bg-tertiary); color: var(--text-muted); }

	.status-dot {
		width: 6px;
		height: 6px;
		border-radius: 50%;
		background: currentColor;
	}

	.evidence-link {
		display: inline-flex;
		align-items: center;
		gap: 0.25rem;
		color: var(--accent-blue);
		text-decoration: none;
		font-size: 0.8125rem;
		font-weight: 500;
		transition: color var(--transition);
	}

	.evidence-link:hover { color: var(--accent-peach); }

	.no-evidence { color: var(--text-muted); font-style: italic; font-size: 0.8125rem; }

	.action-buttons {
		display: flex;
		gap: 0.25rem;
	}

	.btn {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 0.5rem;
		padding: 0.5rem 1rem;
		border-radius: var(--radius-sm);
		font-size: 0.875rem;
		font-weight: 500;
		border: none;
		cursor: pointer;
		transition: all var(--transition);
	}

	.btn-sm { padding: 0.375rem; }
	.btn-ghost { background: transparent; color: var(--text-secondary); }
	.btn-ghost:hover { background: var(--bg-hover); color: var(--text-primary); }
	.btn-primary { background: var(--accent-blue); color: var(--bg-primary); }
	.btn-primary:hover { background: #74a0e8; }
	.btn-secondary { background: var(--bg-tertiary); color: var(--text-primary); border: 1px solid var(--border-color); }
	.btn-secondary:hover { background: var(--bg-hover); }

	.sr-only {
		position: absolute;
		width: 1px;
		height: 1px;
		padding: 0;
		margin: -1px;
		overflow: hidden;
		clip: rect(0, 0, 0, 0);
		white-space: nowrap;
		border: 0;
	}

	/* Empty state */
	.empty-state {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		padding: 4rem;
		color: var(--text-muted);
		gap: 1rem;
		text-align: center;
	}

	.empty-state h3 {
		margin: 0;
		font-size: 1.125rem;
		color: var(--text-secondary);
	}

	.empty-state p {
		margin: 0;
		font-size: 0.875rem;
	}

	/* Summary stats */
	.summary-stats {
		display: grid;
		grid-template-columns: repeat(4, 1fr);
		gap: 1rem;
		margin-top: 1.5rem;
		padding: 1rem 1.25rem;
		background: var(--bg-secondary);
		border: 1px solid var(--border-color);
		border-radius: var(--radius-lg);
	}

	.stat {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 0.25rem;
		text-align: center;
	}

	.stat-value {
		font-size: 2rem;
		font-weight: 700;
		color: var(--text-primary);
		line-height: 1.2;
	}

	.stat-label {
		font-size: 0.75rem;
		color: var(--text-muted);
		text-transform: uppercase;
		letter-spacing: 0.05em;
	}

	/* Responsive */
	@media (max-width: 1024px) {
		.filters-bar {
			flex-direction: column;
			align-items: stretch;
		}
		.search-group { max-width: none; }
		.filter-results { margin-left: 0; }
		.table-container { overflow-x: auto; }
	}

	@media (max-width: 640px) {
		.header-content {
			flex-direction: column;
			align-items: stretch;
		}
		.header-actions { justify-content: flex-start; }
		.controls-table th:nth-child(7),
		.controls-table td:nth-child(7) { display: none; }
		.controls-table th:nth-child(8),
		.controls-table td:nth-child(8) { display: none; }
	}
</style>