<!-- Root layout for the application -->
<script lang="ts">
	import '../app.css';
	import Layout from '$lib/components/layout/Layout.svelte';
	import Header from '$lib/components/layout/Header.svelte';
	import Sidebar from '$lib/components/layout/Sidebar.svelte';
	import { onMount } from 'svelte';
	import { projectActions } from '$lib/stores/projects';
	
	// Load initial data
	onMount(async () => {
		await projectActions.loadProjects();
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
