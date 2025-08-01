import { commandActions, commandPaletteOpen } from '$lib/stores/command';
import { get } from 'svelte/store';

type KeyboardShortcutCallback = (event: KeyboardEvent) => void;

const shortcuts: Record<string, KeyboardShortcutCallback> = {};

function handleGlobalKeydown(event: KeyboardEvent) {
	const key = event.key.toLowerCase();
	const modifier = event.metaKey || event.ctrlKey;

	// VSCode-style command palette shortcut
	if (modifier && key === 'k') {
		event.preventDefault();
		const isOpen = get(commandPaletteOpen);
		if (isOpen) {
			commandActions.close();
		} else {
			commandActions.open();
		}
		return;
	}

	const shortcutKey = `${modifier ? 'mod+' : ''}${key}`;
	if (shortcuts[shortcutKey]) {
		shortcuts[shortcutKey](event);
	}
}

export function registerKeyboardShortcut(key: string, callback: KeyboardShortcutCallback) {
	shortcuts[key] = callback;
}

export function unregisterKeyboardShortcut(key: string) {
	delete shortcuts[key];
}

export function initializeKeyboardShortcuts() {
	window.addEventListener('keydown', handleGlobalKeydown);
	return () => {
		window.removeEventListener('keydown', handleGlobalKeydown);
	};
}