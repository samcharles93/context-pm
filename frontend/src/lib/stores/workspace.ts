// Workspace store for managing views and UI state
import { writable, derived } from 'svelte/store';
import type { WorkspaceView } from '../types/api';

// Workspace state
export const currentView = writable<WorkspaceView>('story-flow');
export const sidebarOpen = writable(true);
export const contextPanelOpen = writable(true);
export const focusMode = writable(false);

// Theme and UI preferences
export const darkMode = writable(false);
export const compactMode = writable(false);

// Derived stores
export const isFullscreen = derived(
	[sidebarOpen, contextPanelOpen, focusMode], 
	([$sidebar, $context, $focus]) => $focus || (!$sidebar && !$context)
);

// Actions
export const workspaceActions = {
	// View management
	setView(view: WorkspaceView) {
		currentView.set(view);
		
		// Auto-adjust panels based on view
		if (view === 'focus-mode') {
			this.enterFocusMode();
		} else if (view === 'impact-map') {
			this.openContextPanel();
		}
	},

	// Panel management
	toggleSidebar() {
		sidebarOpen.update(open => !open);
	},

	toggleContextPanel() {
		contextPanelOpen.update(open => !open);
	},

	openSidebar() {
		sidebarOpen.set(true);
	},

	closeSidebar() {
		sidebarOpen.set(false);
	},

	openContextPanel() {
		contextPanelOpen.set(true);
	},

	closeContextPanel() {
		contextPanelOpen.set(false);
	},

	// Focus mode
	enterFocusMode() {
		focusMode.set(true);
		sidebarOpen.set(false);
		contextPanelOpen.set(false);
	},

	exitFocusMode() {
		focusMode.set(false);
		sidebarOpen.set(true);
		contextPanelOpen.set(true);
	},

	toggleFocusMode() {
		focusMode.update(focus => {
			if (focus) {
				this.exitFocusMode();
			} else {
				this.enterFocusMode();
			}
			return !focus;
		});
	},

	// Theme management
	toggleDarkMode() {
		darkMode.update(dark => {
			const newMode = !dark;
			// Update document class for CSS
			if (typeof document !== 'undefined') {
				document.documentElement.classList.toggle('dark', newMode);
			}
			return newMode;
		});
	},

	setDarkMode(enabled: boolean) {
		darkMode.set(enabled);
		if (typeof document !== 'undefined') {
			document.documentElement.classList.toggle('dark', enabled);
		}
	},

	toggleCompactMode() {
		compactMode.update(compact => !compact);
	},

	// Keyboard shortcuts
	handleKeyboardShortcut(event: KeyboardEvent) {
		// Ctrl/Cmd + K for command palette
		if ((event.ctrlKey || event.metaKey) && event.key === 'k') {
			event.preventDefault();
			// This will be handled by the command palette component
			return 'open-command-palette';
		}

		// Ctrl/Cmd + B for sidebar
		if ((event.ctrlKey || event.metaKey) && event.key === 'b') {
			event.preventDefault();
			this.toggleSidebar();
			return 'toggle-sidebar';
		}

		// Ctrl/Cmd + Shift + P for context panel
		if ((event.ctrlKey || event.metaKey) && event.shiftKey && event.key === 'P') {
			event.preventDefault();
			this.toggleContextPanel();
			return 'toggle-context-panel';
		}

		// F11 for focus mode
		if (event.key === 'F11') {
			event.preventDefault();
			this.toggleFocusMode();
			return 'toggle-focus-mode';
		}

		// Numbers 1-4 for view switching
		if (event.key >= '1' && event.key <= '4' && (event.ctrlKey || event.metaKey)) {
			event.preventDefault();
			const views: WorkspaceView[] = ['file-first', 'story-flow', 'impact-map', 'focus-mode'];
			this.setView(views[parseInt(event.key) - 1]);
			return `switch-to-view-${event.key}`;
		}

		return null;
	}
};
