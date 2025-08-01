// Projects store for managing project state
import { writable, derived } from 'svelte/store';
import { projectsApi } from '../api/projects';
import type { Project } from '../types/project';

// Projects store
export const projects = writable<Project[]>([]);
export const currentProject = writable<Project | null>(null);
export const projectsLoading = writable(false);
export const projectsError = writable<string | null>(null);

// Derived stores
export const activeProjects = derived(projects, ($projects) =>
	$projects.filter(p => p.isActive)
);

export const currentProjectId = derived(currentProject, ($project) => 
	$project?.id || null
);

// Actions
export const projectActions = {
	// Load all projects
	async loadProjects() {
		projectsLoading.set(true);
		projectsError.set(null);
		
		const response = await projectsApi.getProjects();
		
		if (response.success && response.data) {
			projects.set(response.data);
		} else {
			projectsError.set(response.error || 'Failed to load projects');
		}
		
		projectsLoading.set(false);
		return response;
	},

	// Load single project
	async loadProject(id: string) {
		const response = await projectsApi.getProject(id);
		
		if (response.success && response.data) {
			currentProject.set(response.data);
			
			// Update projects list if needed
			projects.update(list => {
				const index = list.findIndex(p => p.id === id);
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

	// Create new project
	async createProject(project: { name: string; description?: string; rootPath: string }) {
		const response = await projectsApi.createProject(project);
		
		if (response.success && response.data) {
			projects.update(list => [...list, response.data!]);
			currentProject.set(response.data);
		}
		
		return response;
	},

	// Update project
	async updateProject(id: string, updates: Partial<Project>) {
		const response = await projectsApi.updateProject(id, updates);
		
		if (response.success && response.data) {
			projects.update(list => 
				list.map(p => p.id === id ? response.data! : p)
			);
			
			// Update current project if it's the one being updated
			currentProject.update(current => 
				current?.id === id ? response.data! : current
			);
		}
		
		return response;
	},

	// Delete project
	async deleteProject(id: string) {
		const response = await projectsApi.deleteProject(id);
		
		if (response.success) {
			projects.update(list => list.filter(p => p.id !== id));
			
			// Clear current project if it was deleted
			currentProject.update(current => 
				current?.id === id ? null : current
			);
		}
		
		return response;
	},

	// Set current project
	setCurrentProject(project: Project | null) {
		currentProject.set(project);
	},

	// Scan project
	async scanProject(id: string) {
		return await projectsApi.scanProject(id);
	},

	// Get scan status
	async getScanStatus(id: string) {
		return await projectsApi.getScanStatus(id);
	}
};
