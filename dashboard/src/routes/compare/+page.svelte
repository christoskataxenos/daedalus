<script lang="ts">
	let myUrl = $state('');
	let compUrl = $state('');
	let loading = $state(false);
	
	let results = $state<any>(null);

	async function compare(e: Event) {
		e.preventDefault();
		if (!myUrl || !compUrl) return;
		loading = true;
		
		// Simulate running two scans for MVP
		setTimeout(() => {
			results = {
				mine: { domain: myUrl, score: 85, grade: 'B', categories: { onpage: 80, tech: 90, speed: 75 } },
				theirs: { domain: compUrl, score: 72, grade: 'C', categories: { onpage: 65, tech: 70, speed: 85 } }
			};
			loading = false;
		}, 1500);
	}
	
	function getDiffColor(mine: number, theirs: number) {
		if (mine > theirs) return 'var(--accent-primary)';
		if (mine < theirs) return 'var(--color-critical)';
		return 'var(--text-muted)';
	}
</script>

<div style="margin-bottom: 2rem;">
	<h1>Competitor Compare</h1>
	<p style="color: var(--text-muted);">See how your site stacks up against the competition.</p>
</div>

<div class="card" style="margin-bottom: 2rem;">
	<form onsubmit={compare} style="display: flex; gap: 1rem; align-items: flex-end; flex-wrap: wrap;">
		<div style="flex: 1; min-width: 250px;">
			<label style="display: block; margin-bottom: 0.5rem; color: var(--text-muted);">Your Site</label>
			<input type="url" bind:value={myUrl} placeholder="https://yoursite.com" style="width: 100%;" required />
		</div>
		<div style="font-size: 1.5rem; color: var(--text-muted); padding-bottom: 0.5rem; font-weight: bold;">VS</div>
		<div style="flex: 1; min-width: 250px;">
			<label style="display: block; margin-bottom: 0.5rem; color: var(--text-muted);">Competitor Site</label>
			<input type="url" bind:value={compUrl} placeholder="https://competitor.com" style="width: 100%;" required />
		</div>
		<button type="submit" class="btn" style="height: 40px; padding: 0 2rem;" disabled={loading}>
			{loading ? 'Analyzing...' : 'Compare Domains'}
		</button>
	</form>
</div>

{#if results}
	<div style="display: grid; grid-template-columns: 1fr 1fr; gap: 2rem;">
		<!-- My Site -->
		<div class="card" style="text-align: center; border-top: 4px solid var(--accent-primary);">
			<h2 style="margin-bottom: 1rem; word-break: break-all;">{results.mine.domain}</h2>
			<div style="font-size: 3rem; font-weight: bold; color: var(--accent-primary); margin-bottom: 2rem;">
				{results.mine.score} <span style="font-size: 1.5rem; color: var(--text-muted);">/100</span>
			</div>
			
			<div style="text-align: left;">
				<h3 style="margin-bottom: 1rem; border-bottom: 1px solid rgba(255,255,255,0.1); padding-bottom: 0.5rem;">Scores</h3>
				
				<div style="margin-bottom: 1rem;">
					<div style="display: flex; justify-content: space-between; margin-bottom: 0.25rem;">
						<span>On-Page SEO</span>
						<span style="color: {getDiffColor(results.mine.categories.onpage, results.theirs.categories.onpage)}">{results.mine.categories.onpage}</span>
					</div>
					<div style="height: 6px; background: rgba(255,255,255,0.1); border-radius: 3px;">
						<div style="height: 100%; width: {results.mine.categories.onpage}%; background: var(--accent-primary); border-radius: 3px;"></div>
					</div>
				</div>
				
				<div style="margin-bottom: 1rem;">
					<div style="display: flex; justify-content: space-between; margin-bottom: 0.25rem;">
						<span>Technical SEO</span>
						<span style="color: {getDiffColor(results.mine.categories.tech, results.theirs.categories.tech)}">{results.mine.categories.tech}</span>
					</div>
					<div style="height: 6px; background: rgba(255,255,255,0.1); border-radius: 3px;">
						<div style="height: 100%; width: {results.mine.categories.tech}%; background: var(--accent-primary); border-radius: 3px;"></div>
					</div>
				</div>
				
				<div style="margin-bottom: 1rem;">
					<div style="display: flex; justify-content: space-between; margin-bottom: 0.25rem;">
						<span>Speed / UX</span>
						<span style="color: {getDiffColor(results.mine.categories.speed, results.theirs.categories.speed)}">{results.mine.categories.speed}</span>
					</div>
					<div style="height: 6px; background: rgba(255,255,255,0.1); border-radius: 3px;">
						<div style="height: 100%; width: {results.mine.categories.speed}%; background: var(--accent-primary); border-radius: 3px;"></div>
					</div>
				</div>
			</div>
		</div>
		
		<!-- Competitor Site -->
		<div class="card" style="text-align: center; border-top: 4px solid var(--color-critical);">
			<h2 style="margin-bottom: 1rem; word-break: break-all;">{results.theirs.domain}</h2>
			<div style="font-size: 3rem; font-weight: bold; color: {results.theirs.score > results.mine.score ? 'var(--accent-primary)' : 'var(--color-critical)'}; margin-bottom: 2rem;">
				{results.theirs.score} <span style="font-size: 1.5rem; color: var(--text-muted);">/100</span>
			</div>
			
			<div style="text-align: left;">
				<h3 style="margin-bottom: 1rem; border-bottom: 1px solid rgba(255,255,255,0.1); padding-bottom: 0.5rem;">Scores</h3>
				
				<div style="margin-bottom: 1rem;">
					<div style="display: flex; justify-content: space-between; margin-bottom: 0.25rem;">
						<span>On-Page SEO</span>
						<span style="color: {getDiffColor(results.theirs.categories.onpage, results.mine.categories.onpage)}">{results.theirs.categories.onpage}</span>
					</div>
					<div style="height: 6px; background: rgba(255,255,255,0.1); border-radius: 3px;">
						<div style="height: 100%; width: {results.theirs.categories.onpage}%; background: {results.theirs.categories.onpage > results.mine.categories.onpage ? 'var(--accent-primary)' : 'var(--color-critical)'}; border-radius: 3px;"></div>
					</div>
				</div>
				
				<div style="margin-bottom: 1rem;">
					<div style="display: flex; justify-content: space-between; margin-bottom: 0.25rem;">
						<span>Technical SEO</span>
						<span style="color: {getDiffColor(results.theirs.categories.tech, results.mine.categories.tech)}">{results.theirs.categories.tech}</span>
					</div>
					<div style="height: 6px; background: rgba(255,255,255,0.1); border-radius: 3px;">
						<div style="height: 100%; width: {results.theirs.categories.tech}%; background: {results.theirs.categories.tech > results.mine.categories.tech ? 'var(--accent-primary)' : 'var(--color-critical)'}; border-radius: 3px;"></div>
					</div>
				</div>
				
				<div style="margin-bottom: 1rem;">
					<div style="display: flex; justify-content: space-between; margin-bottom: 0.25rem;">
						<span>Speed / UX</span>
						<span style="color: {getDiffColor(results.theirs.categories.speed, results.mine.categories.speed)}">{results.theirs.categories.speed}</span>
					</div>
					<div style="height: 6px; background: rgba(255,255,255,0.1); border-radius: 3px;">
						<div style="height: 100%; width: {results.theirs.categories.speed}%; background: {results.theirs.categories.speed > results.mine.categories.speed ? 'var(--accent-primary)' : 'var(--color-critical)'}; border-radius: 3px;"></div>
					</div>
				</div>
			</div>
		</div>
	</div>
{/if}
