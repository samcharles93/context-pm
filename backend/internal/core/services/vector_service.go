package services

import (
	"context"

	"github.com/google/uuid"
	"github.com/samcharles93/context-pm/internal/core/ports"
)

type VectorService interface {
	UpdateProjectEmbedding(ctx context.Context, projectID uuid.UUID, vec []float32) error
	UpdateStoryEmbedding(ctx context.Context, storyID uuid.UUID, vec []float32) error
	FindSimilarStories(ctx context.Context, projectID *uuid.UUID, embedding []float32, threshold float64, limit int) ([]struct {
		StoryID    uuid.UUID
		Title      string
		Similarity float64
	}, error)
}

type vectorService struct {
	vectors ports.VectorRepository
}

func NewVectorService(vectors ports.VectorRepository) VectorService {
	return &vectorService{vectors: vectors}
}

func (s *vectorService) UpdateProjectEmbedding(ctx context.Context, projectID uuid.UUID, vec []float32) error {
	return s.vectors.UpdateProjectEmbedding(ctx, projectID, vec)
}

func (s *vectorService) UpdateStoryEmbedding(ctx context.Context, storyID uuid.UUID, vec []float32) error {
	return s.vectors.UpdateStoryEmbedding(ctx, storyID, vec)
}

func (s *vectorService) FindSimilarStories(ctx context.Context, projectID *uuid.UUID, embedding []float32, threshold float64, limit int) ([]struct {
	StoryID    uuid.UUID
	Title      string
	Similarity float64
}, error) {
	return s.vectors.FindSimilarStories(ctx, projectID, embedding, threshold, limit)
}
