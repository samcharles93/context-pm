<!-- Dashboard/home page -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { Plus, FolderOpen, Activity } from '@lucide/svelte';
	import { projects, currentProject, projectActions } from '$lib/stores/projects';
	import { stories, storyActions } from '$lib/stores/stories';
	import { formatRelativeTime } from '$lib/utils/format';
	
	// Load data on mount
	onMount(async () => {
		if ($currentProject) {
			await storyActions.loadStories($currentProject.id);
		}
	});
	
	function selectProject(project: typeof $projects[0]) {
		projectActions.setCurrentProject(project);
		storyActions.loadStories(project.id);
	}
	
	$: recentStories = $stories
		.sort((a, b) => new Date(b.updatedAt).getTime() - new Date(a.updatedAt).getTime())
		.slice(0, 5);
		
	$: activeStoriesCount = $stories.filter(s => s.status === 'active').length;
	$: completedStoriesCount = $stories.filter(s => s.status === 'completed').length;
</script>

<svelte:head>
	<title>Dashboard - Context PM</title>
</svelte:head>

<div class="p-6 max-w-7xl mx-auto">
	<!-- Welcome section -->
	<div class="mb-8">
		<h1 class="text-3xl font-bold text-gray-900 mb-2">
			{#if $currentProject}
				Welcome back to {$currentProject.name}
			{:else}
				Welcome to Context PM
			{/if}
		</h1>
		<p class="text-gray-600">
			{#if $currentProject}
				Your intelligent project management dashboard
			{:else}
				Select a project to get started with intelligent project management
			{/if}
		</p>
	</div>
	
	{#if !$currentProject}
		<!-- No project selected -->
		<div class="text-center py-12">
			<FolderOpen class="w-16 h-16 text-gray-400 mx-auto mb-4" />
			<h2 class="text-xl font-semibold text-gray-900 mb-2">No Project Selected</h2>
			<p class="text-gray-600 mb-6">Choose a project to start managing your stories and tasks</p>
			
			{#if $projects.length > 0}
				<div class="max-w-md mx-auto space-y-3">
					{#each $projects as project}
						<button
							class="w-full p-4 border border-gray-200 rounded-lg hover:border-primary-300 hover:bg-primary-50 transition-all text-left"
							on:click={() => selectProject(project)}
						>
							<div class="flex items-center gap-3">
								<div class="w-10 h-10 bg-primary-500 rounded-lg flex items-center justify-center">
									<span class="text-white font-semibold">
										{project.name.charAt(0).toUpperCase()}
									</span>
								</div>
								<div class="flex-1">
									<h3 class="font-medium text-gray-900">{project.name}</h3>
									<p class="text-sm text-gray-500">{project.rootPath}</p>
								</div>
							</div>
						</button>
					{/each}
				</div>
			{:else}
				<button class="inline-flex items-center gap-2 px-4 py-2 bg-primary-600 text-white rounded-lg hover:bg-primary-700 transition-colors">
					<Plus class="w-4 h-4" />
					Create New Project
				</button>
			{/if}
		</div>
	{:else}
		<!-- Project dashboard -->
		<div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
			<!-- Stats cards -->
			<div class="lg:col-span-3 grid grid-cols-1 md:grid-cols-3 gap-4 mb-6">
				<div class="bg-white rounded-lg border border-gray-200 p-6">
					<div class="flex items-center gap-3">
						<div class="w-10 h-10 bg-blue-100 rounded-lg flex items-center justify-center">
							<Activity class="w-5 h-5 text-blue-600" />
						</div>
						<div>
							<p class="text-sm text-gray-600">Active Stories</p>
							<p class="text-2xl font-semibold text-gray-900">{activeStoriesCount}</p>
						</div>
					</div>
				</div>
				
				<div class="bg-white rounded-lg border border-gray-200 p-6">
					<div class="flex items-center gap-3">
						<div class="w-10 h-10 bg-green-100 rounded-lg flex items-center justify-center">
							<Activity class="w-5 h-5 text-green-600" />
						</div>
						<div>
							<p class="text-sm text-gray-600">Completed</p>
							<p class="text-2xl font-semibold text-gray-900">{completedStoriesCount}</p>
						</div>
					</div>
				</div>
				
				<div class="bg-white rounded-lg border border-gray-200 p-6">
					<div class="flex items-center gap-3">
						<div class="w-10 h-10 bg-purple-100 rounded-lg flex items-center justify-center">
							<Activity class="w-5 h-5 text-purple-600" />
						</div>
						<div>
							<p class="text-sm text-gray-600">Total Stories</p>
							<p class="text-2xl font-semibold text-gray-900">{$stories.length}</p>
						</div>
					</div>
				</div>
			</div>
			
			<!-- Recent activity -->
			<div class="lg:col-span-2">
				<div class="bg-white rounded-lg border border-gray-200 p-6">
					<h2 class="text-lg font-semibold text-gray-900 mb-4">Recent Stories</h2>
					
					{#if recentStories.length > 0}
						<div class="space-y-3">
							{#each recentStories as story}
								<div class="flex items-center gap-3 p-3 rounded-lg hover:bg-gray-50 transition-colors">
									<div class="w-3 h-3 rounded-full bg-{story.storyType === 'feature' ? 'green' : story.storyType === 'bug' ? 'red' : 'blue'}-500"></div>
									<div class="flex-1">
										<h3 class="font-medium text-gray-900">{story.title}</h3>
										<p class="text-sm text-gray-500">
											{story.storyType} • Updated {formatRelativeTime(story.updatedAt)}
										</p>
									</div>
									<div class="text-sm px-2 py-1 rounded-full bg-gray-100 text-gray-600">
										{story.status}
									</div>
								</div>
							{/each}
						</div>
					{:else}
						<div class="text-center py-8 text-gray-500">
							<p>No stories yet. Create your first story to get started!</p>
						</div>
					{/if}
				</div>
			</div>
			
			<!-- Quick actions -->
			<div class="bg-white rounded-lg border border-gray-200 p-6">
				<h2 class="text-lg font-semibold text-gray-900 mb-4">Quick Actions</h2>
				<div class="space-y-3">
					<button class="w-full flex items-center gap-3 p-3 text-left rounded-lg hover:bg-gray-50 transition-colors">
						<Plus class="w-4 h-4 text-gray-600" />
						<span>Create New Story</span>
					</button>
					
					<button class="w-full flex items-center gap-3 p-3 text-left rounded-lg hover:bg-gray-50 transition-colors">
						<Activity class="w-4 h-4 text-gray-600" />
						<span>Scan Project</span>
					</button>
				</div>
			</div>
		</div>
	{/if}
</div>
