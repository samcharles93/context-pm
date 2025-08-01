<!-- Main application layout -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { workspaceActions } from '../../stores/workspace';
	
	// Handle global keyboard shortcuts
	onMount(() => {
		function handleKeyDown(event: KeyboardEvent) {
			workspaceActions.handleKeyboardShortcut(event);
		}
		
		document.addEventListener('keydown', handleKeyDown);
		
		return () => {
			document.removeEventListener('keydown', handleKeyDown);
		};
	});
</script>

<div class="app-layout h-screen flex flex-col bg-gray-50">
	<slot />
</div>

<style>
	.app-layout {
		font-feature-settings: 'cv11', 'ss01';
		font-variation-settings: 'opsz' 32;
	}
</style>
