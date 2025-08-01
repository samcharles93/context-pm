// Core domain types matching the backend schema

export interface Project {
	id: string;
	name: string;
	description?: string;
	rootPath: string;
	contextEmbedding?: number[];
	gitRepoUrl?: string;
	defaultBranch: string;
	languagePrimary?: string;
	frameworkDetected?: string;
	createdAt: string;
	updatedAt: string;
	lastScannedAt?: string;
	isActive: boolean;
}

export interface Story {
	id: string;
	projectId: string;
	title: string;
	description?: string;
	storyType: StoryType;
	priority: Priority;
	status: StoryStatus;
	contextFingerprint?: string;
	embedding?: number[];
	effortEstimate?: number;
	confidenceScore: number;
	parentStoryId?: string;
	epicId?: string;
	createdAt: string;
	updatedAt: string;
	startedAt?: string;
	completedAt?: string;
	estimatedHours?: number;
	actualHours?: number;
	generatedByLlm: boolean;
	llmProvider?: string;
	generationPromptHash?: string;
	tags: string[];
}

export type StoryType = 
	| 'feature' 
	| 'bug' 
	| 'refactor' 
	| 'exploration' 
	| 'chore' 
	| 'documentation';

export type Priority = 'low' | 'medium' | 'high' | 'urgent';

export type StoryStatus = 
	| 'discovered' 
	| 'planned' 
	| 'active' 
	| 'blocked' 
	| 'review' 
	| 'completed' 
	| 'obsolete';

export interface StoryFile {
	id: string;
	storyId: string;
	filePath: string;
	snapshotId?: string;
	relationshipType: FileRelationshipType;
	confidence: number;
	createdAt: string;
}

export type FileRelationshipType = 
	| 'modifies' 
	| 'depends_on' 
	| 'tests' 
	| 'documents' 
	| 'configures';

export interface StoryRelationship {
	id: string;
	fromStoryId: string;
	toStoryId: string;
	relationshipType: RelationshipType;
	confidence: number;
	isBidirectional: boolean;
	createdAt: string;
	createdBy: 'user' | 'llm' | 'system';
	notes?: string;
}

export type RelationshipType = 
	| 'blocks' 
	| 'enables' 
	| 'conflicts' 
	| 'similar' 
	| 'depends_on' 
	| 'duplicates';

export interface WorkSession {
	id: string;
	storyId: string;
	startedAt: string;
	endedAt?: string;
	durationMinutes?: number;
	filesChanged: string[];
	commits: string[];
	notes?: string;
	detectedAutomatically: boolean;
	detectionMethod?: 'file_watcher' | 'git_commits' | 'manual';
	ideProjectPath?: string;
	activeFiles: string[];
}

export interface CodeSnapshot {
	id: string;
	projectId: string;
	filePath: string;
	contentHash: string;
	content: string;
	fileSize: number;
	language?: string;
	createdAt: string;
}

export interface LlmInteraction {
	id: string;
	projectId: string;
	storyId?: string;
	provider: LlmProvider;
	model: string;
	interactionType: LlmInteractionType;
	promptText: string;
	promptHash: string;
	responseText?: string;
	tokensUsed?: number;
	costEstimate?: number;
	success: boolean;
	errorMessage?: string;
	responseTimeMs?: number;
	createdAt: string;
}

export type LlmProvider = 'openai' | 'anthropic' | 'gemini' | 'openrouter';

export type LlmInteractionType = 
	| 'story_generation' 
	| 'analysis' 
	| 'relationship_detection' 
	| 'effort_estimation';

export interface ProjectSettings {
	id: string;
	projectId: string;
	preferredLlmProvider: LlmProvider;
	preferredModel: string;
	ignorePatterns: string[];
	includeFileExtensions: string[];
	maxFileSizeKb: number;
	autoGenerateStories: boolean;
	minEffortEstimate: number;
	maxEffortEstimate: number;
	defaultStoryType: StoryType;
	notifyOnNewStories: boolean;
	notifyOnConflicts: boolean;
	createdAt: string;
	updatedAt: string;
}

// Form types for creating/updating entities
export interface CreateProjectForm {
	name: string;
	description?: string;
	rootPath: string;
	gitRepoUrl?: string;
	defaultBranch?: string;
}

export interface CreateStoryForm {
	title: string;
	description?: string;
	storyType: StoryType;
	priority: Priority;
	parentStoryId?: string;
	epicId?: string;
	estimatedHours?: number;
	tags: string[];
}

// Scan status for project scanning
export interface ScanStatus {
	status: 'idle' | 'scanning' | 'processing' | 'completed' | 'error';
	progress: number;
	message?: string;
	filesProcessed?: number;
	totalFiles?: number;
	startedAt?: string;
	estimatedCompletion?: string;
}
