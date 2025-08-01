// Projects API functions
import { apiClient } from './client';
import type { 
	Project, 
	CreateProjectForm,
	ScanStatus 
} from '../types/project';
import type { ApiResponse } from '../types/api';

export class ProjectsApi {
	// Get all projects
	async getProjects(): Promise<ApiResponse<Project[]>> {
		return apiClient.get<Project[]>('/api/v1/projects');
	}

	// Get single project
	async getProject(id: string): Promise<ApiResponse<Project>> {
		return apiClient.get<Project>(`/api/v1/projects/${id}`);
	}

	// Create new project
	async createProject(project: CreateProjectForm): Promise<ApiResponse<Project>> {
		return apiClient.post<Project>('/api/v1/projects', project);
	}

	// Update project
	async updateProject(id: string, project: Partial<Project>): Promise<ApiResponse<Project>> {
		return apiClient.put<Project>(`/api/v1/projects/${id}`, project);
	}

	// Delete project
	async deleteProject(id: string): Promise<ApiResponse<void>> {
		return apiClient.delete<void>(`/api/v1/projects/${id}`);
	}

	// Scan project directory for stories
	async scanProject(id: string): Promise<ApiResponse<{ message: string }>> {
		return apiClient.post<{ message: string }>(`/api/v1/projects/${id}/scan`);
	}

	// Get scan status
	async getScanStatus(id: string): Promise<ApiResponse<ScanStatus>> {
		return apiClient.get<ScanStatus>(`/api/v1/projects/${id}/scan/status`);
	}

	// Get project files
	async getProjectFiles(id: string): Promise<ApiResponse<string[]>> {
		return apiClient.get<string[]>(`/api/v1/projects/${id}/files`);
	}
}

// Export singleton instance
export const projectsApi = new ProjectsApi();
