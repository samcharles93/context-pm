package services

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/samcharles93/context-pm/internal/core/domain"
	"github.com/samcharles93/context-pm/internal/core/ports"
)

type ProjectService interface {
	Create(ctx context.Context, p *domain.Project) (*domain.Project, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Project, error)
	List(ctx context.Context, limit, offset int) ([]*domain.Project, error)
	Update(ctx context.Context, p *domain.Project) (*domain.Project, error)
	Delete(ctx context.Context, id uuid.UUID) error

	// Snapshots/files
	ListFiles(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]string, error)

	// Scan orchestration (placeholder for now)
	StartScan(ctx context.Context, projectID uuid.UUID) error
	GetScanStatus(ctx context.Context, projectID uuid.UUID) (status string, progress int, err error)
}

type projectService struct {
	projects ports.ProjectRepository
}

func NewProjectService(projects ports.ProjectRepository) ProjectService {
	return &projectService{projects: projects}
}

func (s *projectService) Create(ctx context.Context, p *domain.Project) (*domain.Project, error) {
	if p.Name == "" || p.RootPath == "" {
		return nil, errors.New("name and root_path are required")
	}
	if p.DefaultBranch == "" {
		p.DefaultBranch = "main"
	}
	p.IsActive = true
	return s.projects.Create(ctx, p)
}

func (s *projectService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Project, error) {
	return s.projects.GetByID(ctx, id)
}

func (s *projectService) List(ctx context.Context, limit, offset int) ([]*domain.Project, error) {
	if limit <= 0 || limit > 1000 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	return s.projects.List(ctx, limit, offset)
}

func (s *projectService) Update(ctx context.Context, p *domain.Project) (*domain.Project, error) {
	if p.ID == uuid.Nil {
		return nil, errors.New("id is required")
	}
	return s.projects.Update(ctx, p)
}

func (s *projectService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.projects.Delete(ctx, id)
}

func (s *projectService) ListFiles(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]string, error) {
	if limit <= 0 || limit > 5000 {
		limit = 1000
	}
	if offset < 0 {
		offset = 0
	}
	return s.projects.ListSnapshotPathsByProject(ctx, projectID, limit, offset)
}

func (s *projectService) StartScan(ctx context.Context, projectID uuid.UUID) error {
	// Placeholder: record a scan "start" via settings or a status table (future).
	// For now, touch project's last_scanned_at by a no-op update through CRUD path.
	p, err := s.projects.GetByID(ctx, projectID)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	p.LastScannedAt = &now
	_, err = s.projects.Update(ctx, p)
	return err
}

func (s *projectService) GetScanStatus(ctx context.Context, projectID uuid.UUID) (string, int, error) {
	// Placeholder status: if last_scanned_at set within 1 minute, report "running"
	p, err := s.projects.GetByID(ctx, projectID)
	if err != nil {
		return "", 0, err
	}
	if p.LastScannedAt != nil && time.Since(*p.LastScannedAt) < time.Minute {
		return "running", 10, nil
	}
	return "idle", 0, nil
}
