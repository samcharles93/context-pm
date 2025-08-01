// Formatting utilities for the frontend
import type { StoryType, Priority, StoryStatus } from '../types/project';

// Date formatting
export function formatDate(dateString: string): string {
	const date = new Date(dateString);
	return new Intl.DateTimeFormat('en-AU', {
		year: 'numeric',
		month: 'short',
		day: 'numeric',
	}).format(date);
}

export function formatDateTime(dateString: string): string {
	const date = new Date(dateString);
	return new Intl.DateTimeFormat('en-AU', {
		year: 'numeric', 
		month: 'short',
		day: 'numeric',
		hour: '2-digit',
		minute: '2-digit',
	}).format(date);
}

export function formatRelativeTime(dateString: string): string {
	const date = new Date(dateString);
	const now = new Date();
	const diffMs = now.getTime() - date.getTime();
	
	const seconds = Math.floor(diffMs / 1000);
	const minutes = Math.floor(seconds / 60);
	const hours = Math.floor(minutes / 60);
	const days = Math.floor(hours / 24);
	const weeks = Math.floor(days / 7);
	const months = Math.floor(days / 30);
	
	if (seconds < 60) return 'just now';
	if (minutes < 60) return `${minutes}m ago`;
	if (hours < 24) return `${hours}h ago`;
	if (days < 7) return `${days}d ago`;
	if (weeks < 4) return `${weeks}w ago`;
	if (months < 12) return `${months}mo ago`;
	
	return formatDate(dateString);
}

// Duration formatting
export function formatDuration(minutes: number): string {
	if (minutes < 60) return `${minutes}m`;
	
	const hours = Math.floor(minutes / 60);
	const remainingMinutes = minutes % 60;
	
	if (hours < 24) {
		return remainingMinutes > 0 ? `${hours}h ${remainingMinutes}m` : `${hours}h`;
	}
	
	const days = Math.floor(hours / 24);
	const remainingHours = hours % 24;
	
	if (remainingHours > 0) {
		return `${days}d ${remainingHours}h`;
	}
	
	return `${days}d`;
}

// Story type formatting
export function getStoryTypeLabel(type: StoryType): string {
	const labels: Record<StoryType, string> = {
		feature: 'Feature',
		bug: 'Bug',
		refactor: 'Refactor',
		exploration: 'Exploration',
		chore: 'Chore',
		documentation: 'Documentation'
	};
	return labels[type];
}

export function getStoryTypeColour(type: StoryType): string {
	const colours: Record<StoryType, string> = {
		feature: 'var(--color-context-feature)',
		bug: 'var(--color-context-bug)',
		refactor: 'var(--color-context-refactor)',
		exploration: 'var(--color-context-exploration)',
		chore: 'var(--color-context-chore)',
		documentation: 'var(--color-context-documentation)'
	};
	return colours[type];
}

// Priority formatting
export function getPriorityLabel(priority: Priority): string {
	const labels: Record<Priority, string> = {
		low: 'Low',
		medium: 'Medium',
		high: 'High',
		urgent: 'Urgent'
	};
	return labels[priority];
}

export function getPriorityColour(priority: Priority): string {
	const colours: Record<Priority, string> = {
		low: '#6b7280',
		medium: '#3b82f6',
		high: '#f59e0b',
		urgent: '#ef4444'
	};
	return colours[priority];
}

// Status formatting
export function getStatusLabel(status: StoryStatus): string {
	const labels: Record<StoryStatus, string> = {
		discovered: 'Discovered',
		planned: 'Planned',
		active: 'Active',
		blocked: 'Blocked',
		review: 'In Review',
		completed: 'Completed',
		obsolete: 'Obsolete'
	};
	return labels[status];
}

export function getStatusColour(status: StoryStatus): string {
	const colours: Record<StoryStatus, string> = {
		discovered: 'var(--color-status-discovered)',
		planned: 'var(--color-status-planned)',
		active: 'var(--color-status-active)',
		blocked: 'var(--color-status-blocked)',
		review: 'var(--color-status-review)',
		completed: 'var(--color-status-completed)',
		obsolete: 'var(--color-status-obsolete)'
	};
	return colours[status];
}

// File size formatting
export function formatFileSize(bytes: number): string {
	if (bytes === 0) return '0 B';
	
	const k = 1024;
	const sizes = ['B', 'KB', 'MB', 'GB'];
	const i = Math.floor(Math.log(bytes) / Math.log(k));
	
	return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i];
}

// Text truncation
export function truncateText(text: string, maxLength: number): string {
	if (text.length <= maxLength) return text;
	return text.slice(0, maxLength - 3) + '...';
}

// Tag formatting
export function formatTags(tags: string[]): string {
	if (tags.length === 0) return '';
	if (tags.length === 1) return tags[0];
	if (tags.length <= 3) return tags.join(', ');
	return `${tags.slice(0, 2).join(', ')} +${tags.length - 2} more`;
}
