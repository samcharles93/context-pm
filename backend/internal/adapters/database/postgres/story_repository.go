package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/samcharles93/context-pm/internal/core/domain"
	"github.com/samcharles93/context-pm/internal/core/ports"
)

type StoryRepo struct {
	db *sql.DB
}

func NewStoryRepo(db *sql.DB) *StoryRepo {
	return &StoryRepo{db: db}
}

var _ ports.StoryRepository = (*StoryRepo)(nil)

func (r *StoryRepo) Create(ctx context.Context, s *domain.Story) (*domain.Story, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	q := `
		INSERT INTO stories (project_id, title, description, story_type, priority, status, context_fingerprint, effort_estimate, confidence_score, parent_story_id, epic_id, estimated_hours, actual_hours, generated_by_llm, llm_provider, generation_prompt_hash, tags)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17)
		RETURNING id, created_at, updated_at
	`
	var id uuid.UUID
	var createdAt, updatedAt time.Time
	err := r.db.QueryRowContext(ctx, q,
		s.ProjectID, s.Title, s.Description, s.StoryType, s.Priority, s.Status, s.ContextFingerprint, s.EffortEstimate, s.ConfidenceScore, s.ParentStoryID, s.EpicID, s.EstimatedHours, s.ActualHours, s.GeneratedByLLM, s.LLMProvider, s.GenerationPromptHash, pqStringArray(s.Tags),
	).Scan(&id, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}
	s.ID = id
	s.CreatedAt = createdAt
	s.UpdatedAt = updatedAt
	return s, nil
}

func (r *StoryRepo) Get(ctx context.Context, id uuid.UUID) (*domain.Story, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	q := `
		SELECT id, project_id, title, description, story_type, priority, status, context_fingerprint, effort_estimate, confidence_score, parent_story_id, epic_id, created_at, updated_at, started_at, completed_at, estimated_hours, actual_hours, generated_by_llm, llm_provider, generation_prompt_hash, tags
		FROM stories WHERE id=$1
	`
	var s domain.Story
	err := r.db.QueryRowContext(ctx, q, id).Scan(
		&s.ID, &s.ProjectID, &s.Title, &s.Description, &s.StoryType, &s.Priority, &s.Status, &s.ContextFingerprint, &s.EffortEstimate, &s.ConfidenceScore, &s.ParentStoryID, &s.EpicID,
		&s.CreatedAt, &s.UpdatedAt, &s.StartedAt, &s.CompletedAt, &s.EstimatedHours, &s.ActualHours, &s.GeneratedByLLM, &s.LLMProvider, &s.GenerationPromptHash, (*StringArray)(&s.Tags),
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &s, nil
}

func (r *StoryRepo) ListByProject(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]*domain.Story, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	q := `
		SELECT id, project_id, title, description, story_type, priority, status, created_at, updated_at
		FROM stories
		WHERE project_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := r.db.QueryContext(ctx, q, projectID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*domain.Story
	for rows.Next() {
		var s domain.Story
		if err := rows.Scan(&s.ID, &s.ProjectID, &s.Title, &s.Description, &s.StoryType, &s.Priority, &s.Status, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, &s)
	}
	return list, rows.Err()
}

func (r *StoryRepo) Update(ctx context.Context, s *domain.Story) (*domain.Story, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	q := `
		UPDATE stories
		SET title=$1, description=$2, story_type=$3, priority=$4, status=$5, context_fingerprint=$6, effort_estimate=$7, confidence_score=$8, parent_story_id=$9, epic_id=$10, estimated_hours=$11, actual_hours=$12, generated_by_llm=$13, llm_provider=$14, generation_prompt_hash=$15, tags=$16, updated_at=NOW()
		WHERE id=$17
		RETURNING updated_at
	`
	var updatedAt time.Time
	err := r.db.QueryRowContext(ctx, q,
		s.Title, s.Description, s.StoryType, s.Priority, s.Status, s.ContextFingerprint, s.EffortEstimate, s.ConfidenceScore, s.ParentStoryID, s.EpicID, s.EstimatedHours, s.ActualHours, s.GeneratedByLLM, s.LLMProvider, s.GenerationPromptHash, pqStringArray(s.Tags), s.ID,
	).Scan(&updatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	s.UpdatedAt = updatedAt
	return s, nil
}

func (r *StoryRepo) Delete(ctx context.Context, id uuid.UUID) error {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	q := `DELETE FROM stories WHERE id=$1`
	res, err := r.db.ExecContext(ctx, q, id)
	if err != nil {
		return err
	}
	affected, err := execResultRowsAffected(res)
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// Story files

func (r *StoryRepo) AddStoryFile(ctx context.Context, sf *domain.StoryFile) (*domain.StoryFile, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	q := `
		INSERT INTO story_files (story_id, file_path, snapshot_id, relationship_type, confidence)
		VALUES ($1,$2,$3,$4,$5)
		RETURNING id, created_at
	`
	var id uuid.UUID
	var createdAt time.Time
	err := r.db.QueryRowContext(ctx, q, sf.StoryID, sf.FilePath, sf.SnapshotID, sf.RelationshipType, sf.Confidence).Scan(&id, &createdAt)
	if err != nil {
		return nil, err
	}
	sf.ID = id
	sf.CreatedAt = createdAt
	return sf, nil
}

func (r *StoryRepo) ListStoryFiles(ctx context.Context, storyID uuid.UUID) ([]*domain.StoryFile, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	q := `
		SELECT id, story_id, file_path, snapshot_id, relationship_type, confidence, created_at
		FROM story_files WHERE story_id=$1 ORDER BY created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, q, storyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*domain.StoryFile
	for rows.Next() {
		var sf domain.StoryFile
		if err := rows.Scan(&sf.ID, &sf.StoryID, &sf.FilePath, &sf.SnapshotID, &sf.RelationshipType, &sf.Confidence, &sf.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, &sf)
	}
	return list, rows.Err()
}

func (r *StoryRepo) RemoveStoryFile(ctx context.Context, id uuid.UUID) error {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	q := `DELETE FROM story_files WHERE id=$1`
	res, err := r.db.ExecContext(ctx, q, id)
	if err != nil {
		return err
	}
	affected, err := execResultRowsAffected(res)
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// Relationships

func (r *StoryRepo) CreateRelationship(ctx context.Context, rel *domain.StoryRelationship) (*domain.StoryRelationship, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	q := `
		INSERT INTO story_relationships (from_story_id, to_story_id, relationship_type, confidence, is_bidirectional, created_by, notes)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		RETURNING id, created_at
	`
	var id uuid.UUID
	var createdAt time.Time
	err := r.db.QueryRowContext(ctx, q, rel.FromStoryID, rel.ToStoryID, rel.RelationshipType, rel.Confidence, rel.IsBidirectional, rel.CreatedBy, rel.Notes).Scan(&id, &createdAt)
	if err != nil {
		return nil, err
	}
	rel.ID = id
	rel.CreatedAt = createdAt
	return rel, nil
}

func (r *StoryRepo) ListRelationships(ctx context.Context, storyID uuid.UUID) ([]*domain.StoryRelationship, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	q := `
		SELECT id, from_story_id, to_story_id, relationship_type, confidence, is_bidirectional, created_at, created_by, notes
		FROM story_relationships
		WHERE from_story_id=$1 OR to_story_id=$1
		ORDER BY created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, q, storyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*domain.StoryRelationship
	for rows.Next() {
		var rsh domain.StoryRelationship
		if err := rows.Scan(&rsh.ID, &rsh.FromStoryID, &rsh.ToStoryID, &rsh.RelationshipType, &rsh.Confidence, &rsh.IsBidirectional, &rsh.CreatedAt, &rsh.CreatedBy, &rsh.Notes); err != nil {
			return nil, err
		}
		list = append(list, &rsh)
	}
	return list, rows.Err()
}

func (r *StoryRepo) DeleteRelationship(ctx context.Context, id uuid.UUID) error {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	q := `DELETE FROM story_relationships WHERE id=$1`
	res, err := r.db.ExecContext(ctx, q, id)
	if err != nil {
		return err
	}
	affected, err := execResultRowsAffected(res)
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *StoryRepo) RelationshipExists(ctx context.Context, fromID, toID uuid.UUID, relType domain.StoryRelationshipType) (bool, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	q := `
		SELECT 1 FROM story_relationships WHERE from_story_id=$1 AND to_story_id=$2 AND relationship_type=$3 LIMIT 1
	`
	var one int
	err := r.db.QueryRowContext(ctx, q, fromID, toID, relType).Scan(&one)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
