<!-- Application sidebar -->
<script lang="ts">
	import { Folder, List, GitBranch, Zap, Eye } from '@lucide/svelte';
	import { currentView, sidebarOpen, workspaceActions } from '../../stores/workspace';
	import { currentProject } from '../../stores/projects';
	import type { WorkspaceView } from '../../types/api';
	
	const views: { id: WorkspaceView; label: string; icon: any; shortcut: string }[] = [
		{ id: 'file-first', label: 'Files First', icon: Folder, shortcut: '1' },
		{ id: 'story-flow', label: 'Story Flow', icon: List, shortcut: '2' },
		{ id: 'impact-map', label: 'Impact Map', icon: GitBranch, shortcut: '3' },
		{ id: 'focus-mode', label: 'Focus Mode', icon: Eye, shortcut: '4' }
	];
	
	function selectView(view: WorkspaceView) {
		workspaceActions.setView(view);
	}
</script>

{#if $sidebarOpen}
	<aside class="w-64 bg-white border-r border-gray-200 flex flex-col">
		<!-- Project info -->
		{#if $currentProject}
			<div class="p-4 border-b border-gray-100">
				<div class="flex items-center gap-3">
					<div class="w-8 h-8 bg-primary-500 rounded-lg flex items-center justify-center">
						<span class="text-white font-semibold text-sm">
							{$currentProject.name.charAt(0).toUpperCase()}
						</span>
					</div>
					<div class="flex-1 min-w-0">
						<h3 class="font-medium text-gray-900 truncate">
							{$currentProject.name}
						</h3>
						<p class="text-sm text-gray-500 truncate">
							{$currentProject.rootPath}
						</p>
					</div>
				</div>
			</div>
		{/if}
		
		<!-- Navigation -->
		<nav class="flex-1 p-4">
			<div class="space-y-2">
				<h4 class="text-xs font-semibold text-gray-500 uppercase tracking-wider mb-3">
					Views
				</h4>
				
				{#each views as view}
					<button
						class="w-full flex items-center gap-3 px-3 py-2 rounded-lg text-left transition-all {$currentView === view.id 
							? 'bg-primary-50 text-primary-700 border border-primary-200' 
							: 'text-gray-700 hover:bg-gray-100'}"
						on:click={() => selectView(view.id)}
					>
						<svelte:component this={view.icon} class="w-4 h-4" />
						<span class="flex-1">{view.label}</span>
						<kbd class="text-xs text-gray-400 font-mono">⌘{view.shortcut}</kbd>
					</button>
				{/each}
			</div>
			
			<!-- Quick actions -->
			<div class="mt-8 space-y-2">
				<h4 class="text-xs font-semibold text-gray-500 uppercase tracking-wider mb-3">
					Quick Actions
				</h4>
				
				<button class="w-full flex items-center gap-3 px-3 py-2 rounded-lg text-left text-gray-700 hover:bg-gray-100 transition-colors">
					<Zap class="w-4 h-4" />
					<span>Scan Project</span>
				</button>
			</div>
		</nav>
		
		<!-- Status -->
		<div class="p-4 border-t border-gray-100">
			<div class="text-xs text-gray-500">
				{#if $currentProject}
					Last scanned: {$currentProject.lastScannedAt ? 'Recently' : 'Never'}
				{:else}
					No project selected
				{/if}
			</div>
		</div>
	</aside>
{/if}
