// Stories API functions
import { apiClient } from './client';
import type {
    Story,
    StoryRelationship,
    WorkSession,
    CreateStoryForm
} from '../types/project';
import type {
    ApiResponse,
    CreateStoriesFromMarkdownRequest
} from '../types/api';

export class StoriesApi {
    // Get all stories for a project
    async getStories(projectId: string): Promise<ApiResponse<Story[]>> {
        return apiClient.get<Story[]>(`/api/v1/projects/${projectId}/stories`);
    }

    // Get single story
    async getStory(projectId: string, storyId: string): Promise<ApiResponse<Story>> {
        return apiClient.get<Story>(`/api/v1/projects/${projectId}/stories/${storyId}`);
    }

    // Create new story
    async createStory(projectId: string, story: CreateStoryForm): Promise<ApiResponse<Story>> {
        return apiClient.post<Story>(`/api/v1/projects/${projectId}/stories`, story);
    }

    // Update story
    async updateStory(projectId: string, storyId: string, story: Partial<Story>): Promise<ApiResponse<Story>> {
        return apiClient.put<Story>(`/api/v1/projects/${projectId}/stories/${storyId}`, story);
    }

    // Delete story
    async deleteStory(projectId: string, storyId: string): Promise<ApiResponse<void>> {
        return apiClient.delete<void>(`/api/v1/projects/${projectId}/stories/${storyId}`);
    }

    // Get story relationships
    async getStoryRelationships(projectId: string, storyId: string): Promise<ApiResponse<StoryRelationship[]>> {
        return apiClient.get<StoryRelationship[]>(`/api/v1/projects/${projectId}/stories/${storyId}/relationships`);
    }

    // Create story relationship
    async createStoryRelationship(
        projectId: string,
        storyId: string,
        relationship: Omit<StoryRelationship, 'id' | 'createdAt'>
    ): Promise<ApiResponse<StoryRelationship>> {
        return apiClient.post<StoryRelationship>(
            `/api/v1/projects/${projectId}/stories/${storyId}/relationships`,
            relationship
        );
    }

    // Create stories from markdown
    async createStoriesFromMarkdown(
        projectId: string,
        request: CreateStoriesFromMarkdownRequest
    ): Promise<ApiResponse<Story[]>> {
        return apiClient.post<Story[]>(`/api/v1/projects/${projectId}/stories/from-markdown`, request);
    }

    // Work sessions
    async getWorkSessions(projectId: string): Promise<ApiResponse<WorkSession[]>> {
        return apiClient.get<WorkSession[]>(`/api/v1/projects/${projectId}/sessions`);
    }

    async createWorkSession(projectId: string, storyId: string): Promise<ApiResponse<WorkSession>> {
        return apiClient.post<WorkSession>(`/api/v1/projects/${projectId}/sessions`, { storyId });
    }

    async endWorkSession(projectId: string, sessionId: string): Promise<ApiResponse<WorkSession>> {
        return apiClient.put<WorkSession>(`/api/v1/projects/${projectId}/sessions/${sessionId}/end`);
    }
}

// Export singleton instance
export const storiesApi = new StoriesApi();
