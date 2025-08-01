package ports

import (
	"context"

	"github.com/google/uuid"
	"github.com/samcharles93/context-pm/internal/core/domain"
)

// ProjectRepository defines persistence for projects and their settings/snapshots.
type ProjectRepository interface {
	Create(ctx context.Context, p *domain.Project) (*domain.Project, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Project, error)
	GetByRootPath(ctx context.Context, rootPath string) (*domain.Project, error)
	List(ctx context.Context, limit, offset int) ([]*domain.Project, error)
	Update(ctx context.Context, p *domain.Project) (*domain.Project, error)
	Delete(ctx context.Context, id uuid.UUID) error

	// Code snapshots
	InsertSnapshots(ctx context.Context, projectID uuid.UUID, snaps []*domain.CodeSnapshot) error
	ListSnapshotsByProject(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]*domain.CodeSnapshot, error)
	ListSnapshotPathsByProject(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]string, error)
	LatestSnapshotForFile(ctx context.Context, projectID uuid.UUID, filePath string) (*domain.CodeSnapshot, error)

	// Project settings
	UpsertProjectSettings(ctx context.Context, s *domain.ProjectSettings) (*domain.ProjectSettings, error)
	GetProjectSettings(ctx context.Context, projectID uuid.UUID) (*domain.ProjectSettings, error)
}

// StoryRepository defines persistence for stories and associated records.
type StoryRepository interface {
	Create(ctx context.Context, s *domain.Story) (*domain.Story, error)
	Get(ctx context.Context, id uuid.UUID) (*domain.Story, error)
	ListByProject(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]*domain.Story, error)
	Update(ctx context.Context, s *domain.Story) (*domain.Story, error)
	Delete(ctx context.Context, id uuid.UUID) error

	// Files related to story
	AddStoryFile(ctx context.Context, sf *domain.StoryFile) (*domain.StoryFile, error)
	ListStoryFiles(ctx context.Context, storyID uuid.UUID) ([]*domain.StoryFile, error)
	RemoveStoryFile(ctx context.Context, id uuid.UUID) error

	// Story relationships
	CreateRelationship(ctx context.Context, r *domain.StoryRelationship) (*domain.StoryRelationship, error)
	ListRelationships(ctx context.Context, storyID uuid.UUID) ([]*domain.StoryRelationship, error)
	DeleteRelationship(ctx context.Context, id uuid.UUID) error
	RelationshipExists(ctx context.Context, fromID, toID uuid.UUID, relType domain.StoryRelationshipType) (bool, error)
}

// WorkSessionRepository defines persistence for work sessions.
type WorkSessionRepository interface {
	Create(ctx context.Context, ws *domain.WorkSession) (*domain.WorkSession, error)
	Get(ctx context.Context, id uuid.UUID) (*domain.WorkSession, error)
	ListByProject(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]*domain.WorkSession, error)
	EndSession(ctx context.Context, id uuid.UUID) (*domain.WorkSession, error)
}

// UserSettingsRepository handles global settings (singleton row).
type UserSettingsRepository interface {
	Get(ctx context.Context) (*domain.UserSettings, error)
	EnsureDefault(ctx context.Context) (*domain.UserSettings, error)
	Update(ctx context.Context, s *domain.UserSettings) (*domain.UserSettings, error)
}

// LLMInteractionRepository stores model interactions for auditing.
type LLMInteractionRepository interface {
	Log(ctx context.Context, projectID uuid.UUID, storyID *uuid.UUID, provider, model, interactionType, promptText, promptHash string, responseText *string, tokensUsed *int, costEstimate *float64, success bool, errMsg *string, responseTimeMs *int) error
	ListByProject(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]map[string]any, error)
}

// VectorRepository encapsulates vector operations.
type VectorRepository interface {
	UpdateProjectEmbedding(ctx context.Context, projectID uuid.UUID, vec []float32) error
	UpdateStoryEmbedding(ctx context.Context, storyID uuid.UUID, vec []float32) error
	FindSimilarStories(ctx context.Context, projectID *uuid.UUID, embedding []float32, similarityThreshold float64, limit int) ([]struct {
		StoryID    uuid.UUID
		Title      string
		Similarity float64
	}, error)
}
