<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import {
		commandPaletteOpen,
		commandQuery,
		selectedCommandIndex,
		commands,
		commandActions
	} from '$lib/stores/command';
	import type { Command, CommandCategory } from '$lib/types/api';
	import { fly } from 'svelte/transition';
	import { quintOut } from 'svelte/easing';

	let filteredCommands: Command[] = [];
	let groupedCommands: Record<CommandCategory, Command[]> = {
		project: [],
		story: [],
		navigation: [],
		search: [],
		llm: [],
		analysis: []
	};

	const unsubscribe = commands.subscribe(value => {
		const query = $commandQuery;
		filteredCommands = commandActions.filterCommands(value, query);
		groupedCommands = commandActions.groupCommandsByCategory(filteredCommands);
		selectedCommandIndex.set(0);
	});

	const unsubscribeQuery = commandQuery.subscribe(query => {
		filteredCommands = commandActions.filterCommands($commands, query);
		groupedCommands = commandActions.groupCommandsByCategory(filteredCommands);
		selectedCommandIndex.set(0);
	});

	function handleKeydown(event: KeyboardEvent) {
		if (event.key === 'ArrowDown') {
			event.preventDefault();
			commandActions.selectNext(filteredCommands);
		} else if (event.key === 'ArrowUp') {
			event.preventDefault();
			commandActions.selectPrevious();
		} else if (event.key === 'Enter') {
			event.preventDefault();
			commandActions.executeSelected(filteredCommands);
		} else if (event.key === 'Escape') {
			commandActions.close();
		}
	}

	onMount(() => {
		window.addEventListener('keydown', handleKeydown);
	});

	onDestroy(() => {
		window.removeEventListener('keydown', handleKeydown);
		unsubscribe();
		unsubscribeQuery();
	});
</script>

{#if $commandPaletteOpen}
	<div
		class="fixed inset-0 z-50 bg-black/50 backdrop-blur-sm"
		on:click={commandActions.close}
		transition:fly={{ y: -20, duration: 200, easing: quintOut }}
	>
		<div
			class="fixed top-1/4 left-1/2 -translate-x-1/2 w-full max-w-2xl bg-neutral-800 border border-neutral-700 rounded-lg shadow-2xl"
			on:click|stopPropagation
		>
			<div class="p-4">
				<input
					type="text"
					bind:value={$commandQuery}
					placeholder="Search or run a command..."
					class="w-full px-4 py-2 bg-neutral-900 border border-neutral-700 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
					autofocus
				/>
			</div>
			<div class="max-h-[40vh] overflow-y-auto p-2">
				{#each Object.entries(groupedCommands) as [category, cmds]}
					{#if cmds.length > 0}
						<div class="px-2 py-1 text-xs font-semibold text-neutral-400">
							{category.charAt(0).toUpperCase() + category.slice(1)}
						</div>
						<ul>
							{#each cmds as cmd, i}
								{@const globalIndex = filteredCommands.indexOf(cmd)}
								<li
									class="px-4 py-2 rounded-md cursor-pointer {globalIndex === $selectedCommandIndex
										? 'bg-blue-600 text-white'
										: 'hover:bg-neutral-700'}"
									on:mouseenter={() => selectedCommandIndex.set(globalIndex)}
									on:click={() => commandActions.executeSelected(filteredCommands)}
								>
									<div class="font-medium">{cmd.label}</div>
									{#if cmd.description}
										<div class="text-sm text-neutral-400">{cmd.description}</div>
									{/if}
								</li>
							{/each}
						</ul>
					{/if}
				{/each}
			</div>
		</div>
	</div>
{/if}