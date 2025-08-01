// Command palette store and utilities
import { writable } from 'svelte/store';
import type { Command, CommandCategory } from '../types/api';

// Command palette state
export const commandPaletteOpen = writable(false);
export const commandQuery = writable('');
export const selectedCommandIndex = writable(0);

// Available commands registry
export const commands = writable<Command[]>([]);

// Actions
export const commandActions = {
	// Open command palette
	open() {
		commandPaletteOpen.set(true);
		commandQuery.set('');
		selectedCommandIndex.set(0);
	},

	// Close command palette
	close() {
		commandPaletteOpen.set(false);
		commandQuery.set('');
		selectedCommandIndex.set(0);
	},

	// Execute selected command
	executeSelected(commandList: Command[]) {
		const index = selectedCommandIndex.get();
		const command = commandList[index];
		if (command) {
			command.action();
			this.close();
		}
	},

	// Navigate commands
	selectNext(commandList: Command[]) {
		selectedCommandIndex.update(index => 
			Math.min(index + 1, commandList.length - 1)
		);
	},

	selectPrevious() {
		selectedCommandIndex.update(index => Math.max(index - 1, 0));
	},

	// Register commands
	registerCommands(newCommands: Command[]) {
		commands.update(existing => [...existing, ...newCommands]);
	},

	// Clear all commands
	clearCommands() {
		commands.set([]);
	},

	// Filter commands by query
	filterCommands(commandList: Command[], query: string): Command[] {
		if (!query.trim()) return commandList;
		
		const lowerQuery = query.toLowerCase();
		return commandList.filter(cmd => 
			cmd.label.toLowerCase().includes(lowerQuery) ||
			cmd.description?.toLowerCase().includes(lowerQuery) ||
			cmd.category.toLowerCase().includes(lowerQuery)
		);
	},

	// Group commands by category
	groupCommandsByCategory(commandList: Command[]): Record<CommandCategory, Command[]> {
		const grouped: Record<CommandCategory, Command[]> = {
			project: [],
			story: [],
			navigation: [],
			search: [],
			llm: [],
			analysis: []
		};

		commandList.forEach(cmd => {
			grouped[cmd.category].push(cmd);
		});

		return grouped;
	}
};

// Helper to get current value from a writable store
function getStoreValue<T>(store: { get(): T }): T {
	let value: T;
	store.subscribe(v => value = v)();
	return value!;
}

// Add get method to stores for convenience
commandPaletteOpen.get = () => getStoreValue(commandPaletteOpen);
commandQuery.get = () => getStoreValue(commandQuery);
selectedCommandIndex.get = () => getStoreValue(selectedCommandIndex);
commands.get = () => getStoreValue(commands);
