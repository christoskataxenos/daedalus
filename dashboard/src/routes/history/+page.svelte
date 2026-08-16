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
		fetch('/api/v1/scans')
			.then(r => r.json())
			.then(data => {
				scans = Array.isArray(data) ? data : [];
			})
			.catch(e => {
				console.error(e);
				// Mock data
				scans = [
					{ id: '1', domain: 'example.com', score: 85, grade: 'B', pages: 42, findings: { c: 0, h: 2, m: 5, l: 10 }, date: new Date().toISOString() },
					{ id: '2', domain: 'test.org', score: 92, grade: 'A', pages: 15, findings: { c: 0, h: 0, m: 2, l: 5 }, date: new Date(Date.now() - 86400000).toISOString() },
					{ id: '3', domain: 'bad-site.net', score: 45, grade: 'F', pages: 120, findings: { c: 5, h: 12, m: 25, l: 40 }, date: new Date(Date.now() - 86400000 * 2).toISOString() }
				];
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
</script>

<div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 2rem;">
	<div>
		<h1>Scan History</h1>
		<p style="color: var(--text-muted);">Review past SEO audits and track progress over time.</p>
	</div>
	<div>
		<input type="text" bind:value={search} placeholder="Search domains..." style="width: 250px;" />
	</div>
</div>

<div class="card" style="padding: 0; overflow-x: auto;">
	<table style="min-width: 800px;">
		<thead>
			<tr>
				<th>Domain</th>
				<th>Score</th>
				<th>Grade</th>
				<th>Pages</th>
				<th>Findings (C/H/M/L)</th>
				<th>Date</th>
				<th style="text-align: right;">Actions</th>
			</tr>
		</thead>
		<tbody>
			{#each filteredScans as scan}
				<tr style="cursor: pointer;" onclick={() => window.location.href = `/audit?id=${scan.id}`}>
					<td style="font-weight: 600;">{scan.domain}</td>
					<td>
						<div style="display: flex; align-items: center; gap: 0.5rem;">
							<div style="width: 40px; height: 4px; background: rgba(255,255,255,0.1); border-radius: 2px;">
								<div style="width: {scan.score || 0}%; height: 100%; background: {(scan.score || 0) >= 90 ? 'var(--accent-primary)' : (scan.score || 0) >= 70 ? 'var(--color-medium)' : 'var(--color-critical)'}; border-radius: 2px;"></div>
							</div>
							{Math.round(scan.score || 0)}
						</div>
					</td>
					<td style="font-weight: bold; color: {(scan.score || 0) >= 90 ? 'var(--accent-primary)' : (scan.score || 0) >= 70 ? 'var(--color-medium)' : 'var(--color-critical)'};">{scan.grade || '—'}</td>
					<td>{scan.pages_crawled ?? scan.pages ?? 0}</td>
					<td>
						<div style="display: flex; gap: 0.25rem;">
							<span class="badge critical">{scan.critical_count ?? scan.findings?.c ?? 0}</span>
							<span class="badge high">{scan.high_count ?? scan.findings?.h ?? 0}</span>
							<span class="badge medium">{scan.medium_count ?? scan.findings?.m ?? 0}</span>
							<span class="badge low">{scan.low_count ?? scan.findings?.l ?? 0}</span>
						</div>
					</td>
					<td style="color: var(--text-muted); font-size: 0.9rem;">{formatDateTime(scan.completed_at || scan.started_at || scan.date)}</td>
					<td style="text-align: right;">
						<button class="btn" style="background: transparent; color: var(--color-critical); padding: 0.25rem 0.5rem;" onclick={(e) => { e.stopPropagation(); deleteScan(scan.id); }}>Delete</button>
					</td>
				</tr>
			{/each}
			{#if filteredScans.length === 0}
				<tr>
					<td colspan="7" style="text-align: center; padding: 2rem; color: var(--text-muted);">No scans found.</td>
				</tr>
			{/if}
		</tbody>
	</table>
</div>
