<script lang="ts">
	let ollamaUrl = $state('http://localhost:11434');
	let ngcApiKey = $state('');
	let aiModel = $state('llama3');
	
	let maxPages = $state(50);
	let renderJs = $state(false);
	
	let saved = $state(false);

	$effect(() => {
		const storedOllama = localStorage.getItem('arachne_ollama_url') || localStorage.getItem('dikastis_ollama_url');
		const storedNgc = localStorage.getItem('arachne_nvidia_key') || localStorage.getItem('arachne_ngc_key') || localStorage.getItem('dikastis_nvidia_key');
		const storedModel = localStorage.getItem('arachne_model') || localStorage.getItem('dikastis_model');
		const storedPages = localStorage.getItem('arachne_max_pages');
		const storedJs = localStorage.getItem('arachne_render_js');
		
		if (storedOllama) ollamaUrl = storedOllama;
		if (storedNgc) ngcApiKey = storedNgc;
		if (storedModel) aiModel = storedModel;
		if (storedPages) maxPages = parseInt(storedPages, 10);
		if (storedJs) renderJs = storedJs === 'true';
	});

	function saveSettings(e: Event) {
		e.preventDefault();
		const cleanKey = ngcApiKey.trim();
		localStorage.setItem('arachne_ollama_url', ollamaUrl.trim());
		localStorage.setItem('arachne_nvidia_key', cleanKey);
		localStorage.setItem('arachne_ngc_key', cleanKey);
		localStorage.setItem('dikastis_nvidia_key', cleanKey);
		localStorage.setItem('arachne_model', aiModel);
		localStorage.setItem('arachne_max_pages', maxPages.toString());
		localStorage.setItem('arachne_render_js', renderJs.toString());
		
		saved = true;
		setTimeout(() => saved = false, 3000);
	}
</script>

<div style="margin-bottom: 2rem;">
	<h1>Settings</h1>
	<p style="color: var(--text-muted);">Configure AI providers and default scan preferences. Settings are stored locally.</p>
</div>

<form onsubmit={saveSettings}>
	<div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(300px, 1fr)); gap: 2rem; margin-bottom: 2rem;">
		
		<!-- AI Provider Settings -->
		<div class="card">
			<h2 style="margin-bottom: 1.5rem; font-size: 1.25rem;">AI Provider (Mentor)</h2>
			
			<div style="margin-bottom: 1rem;">
				<label for="setting-ollamaUrl" style="display: block; margin-bottom: 0.5rem;">Ollama URL</label>
				<input id="setting-ollamaUrl" type="url" bind:value={ollamaUrl} style="width: 100%;" placeholder="http://localhost:11434" />
			</div>
			
			<div style="margin-bottom: 1rem;">
				<label for="setting-ngcApiKey" style="display: block; margin-bottom: 0.5rem;">NVIDIA NGC API Key</label>
				<input id="setting-ngcApiKey" type="password" bind:value={ngcApiKey} style="width: 100%;" placeholder="nvapi-..." />
			</div>
			
			<div style="margin-bottom: 1rem;">
				<label for="setting-aiModel" style="display: block; margin-bottom: 0.5rem;">AI Model</label>
				<select id="setting-aiModel" bind:value={aiModel} style="width: 100%;">
					<option value="meta/llama-3.3-70b-instruct">Llama 3.3 70B (NVIDIA Recommended)</option>
					<option value="meta/llama-3.1-70b-instruct">Llama 3.1 70B (NVIDIA)</option>
					<option value="meta/llama-3.1-8b-instruct">Llama 3.1 8B (NVIDIA Fast)</option>
					<option value="deepseek-ai/deepseek-r1">DeepSeek R1 (NVIDIA)</option>
					<option value="mistralai/mistral-large-2-instruct">Mistral Large 2 (NVIDIA)</option>
					<option value="llama3">Llama 3 (Ollama Local)</option>
					<option value="mistral">Mistral (Ollama Local)</option>
				</select>
			</div>
		</div>

		<!-- Scan Defaults -->
		<div class="card">
			<h2 style="margin-bottom: 1.5rem; font-size: 1.25rem;">Scan Defaults</h2>
			
			<div style="margin-bottom: 1rem;">
				<label for="setting-maxPages" style="display: block; margin-bottom: 0.5rem;">Default Max Pages</label>
				<input id="setting-maxPages" type="number" bind:value={maxPages} min="1" max="10000" style="width: 100%;" />
			</div>
			
			<div style="margin-bottom: 1rem;">
				<label style="display: flex; align-items: center; gap: 0.5rem; cursor: pointer;">
					<input type="checkbox" bind:checked={renderJs} />
					Enable JS Rendering by Default
				</label>
				<p style="color: var(--text-muted); font-size: 0.85rem; margin-top: 0.5rem;">Note: JS rendering significantly slows down audits but is necessary for SPAs.</p>
			</div>
		</div>
	</div>

	<div style="display: flex; align-items: center; gap: 1rem;">
		<button type="submit" class="btn" style="padding: 0.75rem 2rem; font-size: 1.1rem;">Save Settings</button>
		{#if saved}
			<span style="color: var(--accent-primary);">Settings saved successfully.</span>
		{/if}
	</div>
</form>
