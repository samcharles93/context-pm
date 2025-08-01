package services

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/samcharles93/context-pm/internal/core/domain"
	"github.com/samcharles93/context-pm/internal/core/ports"
)

type StoryService interface {
	Create(ctx context.Context, s *domain.Story) (*domain.Story, error)
	Get(ctx context.Context, id uuid.UUID) (*domain.Story, error)
	ListByProject(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]*domain.Story, error)
	Update(ctx context.Context, s *domain.Story) (*domain.Story, error)
	Delete(ctx context.Context, id uuid.UUID) error

	AddStoryFile(ctx context.Context, sf *domain.StoryFile) (*domain.StoryFile, error)
	ListStoryFiles(ctx context.Context, storyID uuid.UUID) ([]*domain.StoryFile, error)
	RemoveStoryFile(ctx context.Context, id uuid.UUID) error

	CreateRelationship(ctx context.Context, r *domain.StoryRelationship) (*domain.StoryRelationship, error)
	ListRelationships(ctx context.Context, storyID uuid.UUID) ([]*domain.StoryRelationship, error)
	DeleteRelationship(ctx context.Context, id uuid.UUID) error
}

type storyService struct {
	stories ports.StoryRepository
}

func NewStoryService(stories ports.StoryRepository) StoryService {
	return &storyService{stories: stories}
}

func (s *storyService) Create(ctx context.Context, st *domain.Story) (*domain.Story, error) {
	if st.ProjectID == uuid.Nil || st.Title == "" {
		return nil, errors.New("project_id and title are required")
	}
	if st.Status == "" {
		st.Status = domain.StoryStatusDiscovered
	}
	if st.Priority == "" {
		st.Priority = domain.StoryPriorityMedium
	}
	return s.stories.Create(ctx, st)
}

func (s *storyService) Get(ctx context.Context, id uuid.UUID) (*domain.Story, error) {
	return s.stories.Get(ctx, id)
}

func (s *storyService) ListByProject(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]*domain.Story, error) {
	if limit <= 0 || limit > 1000 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	return s.stories.ListByProject(ctx, projectID, limit, offset)
}

func (s *storyService) Update(ctx context.Context, st *domain.Story) (*domain.Story, error) {
	if st.ID == uuid.Nil {
		return nil, errors.New("id is required")
	}
	return s.stories.Update(ctx, st)
}

func (s *storyService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.stories.Delete(ctx, id)
}

func (s *storyService) AddStoryFile(ctx context.Context, sf *domain.StoryFile) (*domain.StoryFile, error) {
	if sf.StoryID == uuid.Nil || sf.FilePath == "" {
		return nil, errors.New("story_id and file_path are required")
	}
	return s.stories.AddStoryFile(ctx, sf)
}

func (s *storyService) ListStoryFiles(ctx context.Context, storyID uuid.UUID) ([]*domain.StoryFile, error) {
	return s.stories.ListStoryFiles(ctx, storyID)
}

func (s *storyService) RemoveStoryFile(ctx context.Context, id uuid.UUID) error {
	return s.stories.RemoveStoryFile(ctx, id)
}

func (s *storyService) CreateRelationship(ctx context.Context, r *domain.StoryRelationship) (*domain.StoryRelationship, error) {
	if r.FromStoryID == uuid.Nil || r.ToStoryID == uuid.Nil {
		return nil, errors.New("from_story_id and to_story_id are required")
	}
	if r.FromStoryID == r.ToStoryID {
		return nil, errors.New("cannot create relationship to itself")
	}
	exists, err := s.stories.RelationshipExists(ctx, r.FromStoryID, r.ToStoryID, r.RelationshipType)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("relationship already exists")
	}
	return s.stories.CreateRelationship(ctx, r)
}

func (s *storyService) ListRelationships(ctx context.Context, storyID uuid.UUID) ([]*domain.StoryRelationship, error) {
	return s.stories.ListRelationships(ctx, storyID)
}

func (s *storyService) DeleteRelationship(ctx context.Context, id uuid.UUID) error {
	return s.stories.DeleteRelationship(ctx, id)
}
