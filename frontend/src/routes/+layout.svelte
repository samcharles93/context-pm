<!-- Root layout for the application -->
<script lang="ts">
	import '../app.css';
	import Layout from '$lib/components/layout/Layout.svelte';
	import Header from '$lib/components/layout/Header.svelte';
	import Sidebar from '$lib/components/layout/Sidebar.svelte';
	import { onMount } from 'svelte';
	import { projectActions } from '$lib/stores/projects';
	import { getSettings, getProviders, testProvider, type UserSettings } from '$lib/api/settings';
	import { goto } from '$app/navigation';

	let settings: UserSettings | null = null;
	let testResults: Record<string, { available: boolean; models: string[] }> = {};

	async function ensureSettingsConfigured() {
		try {
			const [s, providers] = await Promise.all([
				getSettings().catch(() => null),
				getProviders()
			]);

			settings = s;

			// test default provider only if exists
			if (settings?.default_provider) {
				try {
					const res = await testProvider(settings.default_provider);
					testResults[settings.default_provider] = {
						available: res.available,
						models: res.models
					};
				} catch {
					testResults[settings.default_provider] = { available: false, models: [] };
				}
			}

			// basic gating: if no settings or missing critical fields, redirect to setup
			const needsSetup =
				!settings ||
				!settings.default_provider ||
				(settings.default_provider === 'ollama'
					? !settings.ollama_base_url
					: !settings.llm_providers?.[settings.default_provider]) ||
				!settings.default_model ||
				(testResults[settings.default_provider]?.available !== true);

			if (needsSetup) {
				// prevent loop if already on setup
				if (window.location.pathname !== '/setup') {
					goto('/setup');
				}
			}
		} catch {
			// on error, send user to setup
			if (window.location.pathname !== '/setup') {
				goto('/setup');
			}
		}
	}

	// Load initial data
	onMount(async () => {
		await Promise.all([
			projectActions.loadProjects(),
			ensureSettingsConfigured()
		]);
	});
</script>

<svelte:head>
	<title>Context PM - Intelligent Project Management</title>
	<meta name="description" content="AI-powered project management for solo developers" />
</svelte:head>

<Layout>
	<Header />
	<div class="flex flex-1 overflow-hidden">
		<Sidebar />
		<main class="flex-1 overflow-auto">
			<slot />
		</main>
	</div>
</Layout>
