// API response types matching the backend

export interface ApiResponse<T = unknown> {
	success: boolean;
	data?: T;
	error?: string;
	message?: string;
}

// Command palette types
export interface Command {
	id: string;
	label: string;
	description?: string;
	category: CommandCategory;
	action: () => void | Promise<void>;
	shortcut?: string[];
	icon?: string;
}

export type CommandCategory = 
	| 'project' 
	| 'story' 
	| 'navigation' 
	| 'search' 
	| 'llm' 
	| 'analysis';

// Workspace view types
export type WorkspaceView = 
	| 'file-first' 
	| 'story-flow' 
	| 'impact-map' 
	| 'focus-mode';

// Graph types for relationship visualisation
export interface GraphNode {
	id: string;
	label: string;
	type: 'story' | 'file' | 'project';
	storyType?: string;
	status?: string;
	x?: number;
	y?: number;
	fixed?: boolean;
}

export interface GraphEdge {
	id: string;
	source: string;
	target: string;
	type: string;
	confidence: number;
	label?: string;
}

export interface GraphData {
	nodes: GraphNode[];
	edges: GraphEdge[];
}

// File analysis types
export interface FileContext {
	file: string;
	context: string;
	dependencies: string[];
	stories: string[];
	complexity: number;
	language?: string;
	lastModified?: string;
}

export interface DependencyGraph {
	nodes: GraphNode[];
	edges: GraphEdge[];
}

// Scan status types
export interface ScanStatus {
	status: 'idle' | 'scanning' | 'processing' | 'completed' | 'error';
	progress: number;
	message?: string;
	filesProcessed?: number;
	totalFiles?: number;
	startedAt?: string;
	estimatedCompletion?: string;
}

// LLM generation request types
export interface GenerateStoriesRequest {
	projectId: string;
	directoryPath?: string;
	includePatterns?: string[];
	excludePatterns?: string[];
	maxStories?: number;
	storyTypes?: string[];
}

export interface CreateStoriesFromMarkdownRequest {
	projectId: string;
	markdown: string;
	defaultStoryType?: string;
	defaultPriority?: string;
}

// Real-time update types
export interface RealtimeMessage {
	type: 'story_updated' | 'project_scanned' | 'session_started' | 'session_ended';
	payload: unknown;
	timestamp: string;
}

// Notification types
export interface Notification {
	id: string;
	type: 'info' | 'success' | 'warning' | 'error';
	title: string;
	message?: string;
	action?: {
		label: string;
		handler: () => void;
	};
	timeout?: number;
	createdAt: string;
}

// Form types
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
	storyType: string;
	priority: string;
	parentStoryId?: string;
	epicId?: string;
	estimatedHours?: number;
	tags: string[];
}

// Filter and search types
export interface StoryFilters {
	storyTypes: string[];
	statuses: string[];
	priorities: string[];
	assignedToMe: boolean;
	hasEstimate: boolean;
	tags: string[];
	dateRange?: {
		start: string;
		end: string;
	};
}

export interface SearchOptions {
	query: string;
	filters: StoryFilters;
	sortBy: 'created' | 'updated' | 'priority' | 'estimate';
	sortOrder: 'asc' | 'desc';
	limit: number;
	offset: number;
}
