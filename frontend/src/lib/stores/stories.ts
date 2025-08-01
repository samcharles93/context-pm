// Stories store for managing story state
import { writable, derived } from 'svelte/store';
import { storiesApi } from '../api/stories';
import { currentProjectId } from './projects';
import type { Story, StoryRelationship, WorkSession } from '../types/project';

// Stories store
export const stories = writable<Story[]>([]);
export const currentStory = writable<Story | null>(null);
export const storyRelationships = writable<StoryRelationship[]>([]);
export const workSessions = writable<WorkSession[]>([]);
export const storiesLoading = writable(false);
export const storiesError = writable<string | null>(null);

// Derived stores
export const storiesByStatus = derived(stories, ($stories) => {
	const grouped: Record<string, Story[]> = {};
	$stories.forEach(story => {
		if (!grouped[story.status]) {
			grouped[story.status] = [];
		}
		grouped[story.status].push(story);
	});
	return grouped;
});

export const storiesByType = derived(stories, ($stories) => {
	const grouped: Record<string, Story[]> = {};
	$stories.forEach(story => {
		if (!grouped[story.storyType]) {
			grouped[story.storyType] = [];
		}
		grouped[story.storyType].push(story);
	});
	return grouped;
});

export const activeStories = derived(stories, ($stories) =>
	$stories.filter(s => s.status === 'active')
);

export const currentStoryId = derived(currentStory, ($story) => 
	$story?.id || null
);

// Actions
export const storyActions = {
	// Load stories for current project
	async loadStories(projectId?: string) {
		const id = projectId || currentProjectId;
		if (!id) return { success: false, error: 'No project selected' };

		storiesLoading.set(true);
		storiesError.set(null);
		
		const response = await storiesApi.getStories(id);
		
		if (response.success && response.data) {
			stories.set(response.data);
		} else {
			storiesError.set(response.error || 'Failed to load stories');
		}
		
		storiesLoading.set(false);
		return response;
	},

	// Load single story
	async loadStory(projectId: string, storyId: string) {
		const response = await storiesApi.getStory(projectId, storyId);
		
		if (response.success && response.data) {
			currentStory.set(response.data);
			
			// Update stories list if needed
			stories.update(list => {
				const index = list.findIndex(s => s.id === storyId);
				if (index >= 0) {
					list[index] = response.data!;
				} else {
					list.push(response.data!);
				}
				return list;
			});
		}
		
		return response;
	},

	// Create new story
	async createStory(projectId: string, story: {
		title: string;
		description?: string;
		storyType: string;
		priority: string;
		parentStoryId?: string;
		epicId?: string;
		estimatedHours?: number;
		tags: string[];
	}) {
		const response = await storiesApi.createStory(projectId, story);
		
		if (response.success && response.data) {
			stories.update(list => [...list, response.data!]);
		}
		
		return response;
	},

	// Update story
	async updateStory(projectId: string, storyId: string, updates: Partial<Story>) {
		const response = await storiesApi.updateStory(projectId, storyId, updates);
		
		if (response.success && response.data) {
			stories.update(list => 
				list.map(s => s.id === storyId ? response.data! : s)
			);
			
			// Update current story if it's the one being updated
			currentStory.update(current => 
				current?.id === storyId ? response.data! : current
			);
		}
		
		return response;
	},

	// Delete story
	async deleteStory(projectId: string, storyId: string) {
		const response = await storiesApi.deleteStory(projectId, storyId);
		
		if (response.success) {
			stories.update(list => list.filter(s => s.id !== storyId));
			
			// Clear current story if it was deleted
			currentStory.update(current => 
				current?.id === storyId ? null : current
			);
		}
		
		return response;
	},

	// Set current story
	setCurrentStory(story: Story | null) {
		currentStory.set(story);
	},

	// Load story relationships
	async loadStoryRelationships(projectId: string, storyId: string) {
		const response = await storiesApi.getStoryRelationships(projectId, storyId);
		
		if (response.success && response.data) {
			storyRelationships.set(response.data);
		}
		
		return response;
	},

	// Create story relationship
	async createStoryRelationship(
		projectId: string, 
		storyId: string, 
		relationship: Omit<StoryRelationship, 'id' | 'createdAt'>
	) {
		const response = await storiesApi.createStoryRelationship(projectId, storyId, relationship);
		
		if (response.success && response.data) {
			storyRelationships.update(list => [...list, response.data!]);
		}
		
		return response;
	},

	// Work session actions
	async loadWorkSessions(projectId: string) {
		const response = await storiesApi.getWorkSessions(projectId);
		
		if (response.success && response.data) {
			workSessions.set(response.data);
		}
		
		return response;
	},

	async startWorkSession(projectId: string, storyId: string) {
		const response = await storiesApi.createWorkSession(projectId, storyId);
		
		if (response.success && response.data) {
			workSessions.update(list => [...list, response.data!]);
		}
		
		return response;
	},

	async endWorkSession(projectId: string, sessionId: string) {
		const response = await storiesApi.endWorkSession(projectId, sessionId);
		
		if (response.success && response.data) {
			workSessions.update(list => 
				list.map(s => s.id === sessionId ? response.data! : s)
			);
		}
		
		return response;
	}
};
