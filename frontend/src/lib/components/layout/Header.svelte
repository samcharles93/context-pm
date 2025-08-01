<!-- Application header -->
<script lang="ts">
	import { Menu, Search, Settings } from '@lucide/svelte';
	import { workspaceActions } from '../../stores/workspace';
	import { commandActions } from '../../stores/command';
	import { currentProject } from '../../stores/projects';
	
	function openCommandPalette() {
		commandActions.open();
	}
</script>

<header class="bg-white border-b border-gray-200 px-4 py-3 flex items-center justify-between">
	<!-- Left side -->
	<div class="flex items-center gap-4">
		<button
			class="p-2 hover:bg-gray-100 rounded-lg transition-colors"
			on:click={workspaceActions.toggleSidebar}
			title="Toggle sidebar (Ctrl+B)"
		>
			<Menu class="w-5 h-5 text-gray-600" />
		</button>
		
		<div class="flex items-center gap-3">
			<h1 class="text-xl font-semibold text-gray-900">Context PM</h1>
			{#if $currentProject}
				<span class="text-gray-400">/</span>
				<span class="text-lg text-gray-700">{$currentProject.name}</span>
			{/if}
		</div>
	</div>
	
	<!-- Centre - Search/Command palette trigger -->
	<div class="flex-1 max-w-md mx-8">
		<button
			class="w-full bg-gray-100 hover:bg-gray-200 border border-gray-300 rounded-lg px-4 py-2 flex items-center gap-3 text-gray-500 hover:text-gray-700 transition-all"
			on:click={openCommandPalette}
		>
			<Search class="w-4 h-4" />
			<span class="text-sm">Search or run command...</span>
			<div class="ml-auto flex items-center gap-1 text-xs">
				<kbd class="px-1.5 py-0.5 bg-gray-200 rounded text-gray-600">⌘</kbd>
				<kbd class="px-1.5 py-0.5 bg-gray-200 rounded text-gray-600">K</kbd>
			</div>
		</button>
	</div>
	
	<!-- Right side -->
	<div class="flex items-center gap-2">
		<a
			href="/setup"
			class="p-2 hover:bg-gray-100 rounded-lg transition-colors"
			title="Settings"
		>
			<Settings class="w-5 h-5 text-gray-600" />
		</a>
	</div>
</header>
