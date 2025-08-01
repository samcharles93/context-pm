package postgres

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/pgvector/pgvector-go"
	"github.com/samcharles93/context-pm/internal/core/domain"
	"github.com/samcharles93/context-pm/internal/core/ports"
)

type ProjectRepo struct {
	db *sql.DB
}

func NewProjectRepo(db *sql.DB) *ProjectRepo {
	return &ProjectRepo{db: db}
}

var _ ports.ProjectRepository = (*ProjectRepo)(nil)

func (r *ProjectRepo) Create(ctx context.Context, p *domain.Project) (*domain.Project, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()

	q := `
		INSERT INTO projects (name, description, root_path, context_embedding, git_repo_url, default_branch, language_primary, framework_detected, is_active)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		RETURNING id, created_at, updated_at
	`
	var id uuid.UUID
	var createdAt, updatedAt time.Time
	var emb any
	if p.ContextEmbedding != nil {
		emb = p.ContextEmbedding
	}
	err := r.db.QueryRowContext(ctx, q,
		p.Name, p.Description, p.RootPath, emb, p.GitRepoURL, p.DefaultBranch, p.LanguagePrimary, p.FrameworkDetected, p.IsActive,
	).Scan(&id, &createdAt, &updatedAt)
	if err != nil {
		if strings.Contains(err.Error(), "unique") {
			return nil, ErrConflict
		}
		return nil, err
	}
	p.ID = id
	p.CreatedAt = createdAt
	p.UpdatedAt = updatedAt
	return p, nil
}

func (r *ProjectRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Project, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()

	q := `
		SELECT id, name, description, root_path, context_embedding, git_repo_url, default_branch, language_primary, framework_detected, created_at, updated_at, last_scanned_at, is_active
		FROM projects WHERE id = $1
	`
	var p domain.Project
	var emb *pgvector.Vector
	err := r.db.QueryRowContext(ctx, q, id).Scan(
		&p.ID, &p.Name, &p.Description, &p.RootPath, &emb, &p.GitRepoURL, &p.DefaultBranch, &p.LanguagePrimary, &p.FrameworkDetected, &p.CreatedAt, &p.UpdatedAt, &p.LastScannedAt, &p.IsActive,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	p.ContextEmbedding = emb
	return &p, nil
}

func (r *ProjectRepo) GetByRootPath(ctx context.Context, rootPath string) (*domain.Project, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	q := `
		SELECT id, name, description, root_path, context_embedding, git_repo_url, default_branch, language_primary, framework_detected, created_at, updated_at, last_scanned_at, is_active
		FROM projects WHERE root_path = $1
	`
	var p domain.Project
	var emb *pgvector.Vector
	err := r.db.QueryRowContext(ctx, q, rootPath).Scan(
		&p.ID, &p.Name, &p.Description, &p.RootPath, &emb, &p.GitRepoURL, &p.DefaultBranch, &p.LanguagePrimary, &p.FrameworkDetected, &p.CreatedAt, &p.UpdatedAt, &p.LastScannedAt, &p.IsActive,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	p.ContextEmbedding = emb
	return &p, nil
}

func (r *ProjectRepo) List(ctx context.Context, limit, offset int) ([]*domain.Project, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	q := `
		SELECT id, name, description, root_path, git_repo_url, default_branch, language_primary, framework_detected, created_at, updated_at, last_scanned_at, is_active
		FROM projects
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.db.QueryContext(ctx, q, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*domain.Project
	for rows.Next() {
		var p domain.Project
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.RootPath, &p.GitRepoURL, &p.DefaultBranch, &p.LanguagePrimary, &p.FrameworkDetected, &p.CreatedAt, &p.UpdatedAt, &p.LastScannedAt, &p.IsActive); err != nil {
			return nil, err
		}
		list = append(list, &p)
	}
	return list, rows.Err()
}

func (r *ProjectRepo) Update(ctx context.Context, p *domain.Project) (*domain.Project, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	q := `
		UPDATE projects
		SET name=$1, description=$2, git_repo_url=$3, default_branch=$4, language_primary=$5, framework_detected=$6, is_active=$7, updated_at=NOW()
		WHERE id=$8
		RETURNING updated_at
	`
	var updatedAt time.Time
	res := r.db.QueryRowContext(ctx, q, p.Name, p.Description, p.GitRepoURL, p.DefaultBranch, p.LanguagePrimary, p.FrameworkDetected, p.IsActive, p.ID)
	if err := res.Scan(&updatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	p.UpdatedAt = updatedAt
	return p, nil
}

func (r *ProjectRepo) Delete(ctx context.Context, id uuid.UUID) error {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	q := `DELETE FROM projects WHERE id=$1`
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

// Snapshots

func (r *ProjectRepo) InsertSnapshots(ctx context.Context, projectID uuid.UUID, snaps []*domain.CodeSnapshot) error {
	ctx, cancel := withTimeout(ctx)
	defer cancel()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	q := `
		INSERT INTO code_snapshots (project_id, file_path, content_hash, content, file_size, language)
		VALUES ($1,$2,$3,$4,$5,$6)
		ON CONFLICT (project_id, file_path, content_hash) DO NOTHING
	`
	stmt, err := tx.PrepareContext(ctx, q)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, s := range snaps {
		if _, err := stmt.ExecContext(ctx, projectID, s.FilePath, s.ContentHash, s.Content, s.FileSize, s.Language); err != nil {
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

func (r *ProjectRepo) ListSnapshotsByProject(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]*domain.CodeSnapshot, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	q := `
		SELECT id, project_id, file_path, content_hash, content, file_size, language, created_at
		FROM code_snapshots
		WHERE project_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := r.db.QueryContext(ctx, q, projectID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*domain.CodeSnapshot
	for rows.Next() {
		var s domain.CodeSnapshot
		if err := rows.Scan(&s.ID, &s.ProjectID, &s.FilePath, &s.ContentHash, &s.Content, &s.FileSize, &s.Language, &s.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, &s)
	}
	return list, rows.Err()
}

func (r *ProjectRepo) ListSnapshotPathsByProject(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]string, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	q := `
		SELECT DISTINCT file_path
		FROM code_snapshots
		WHERE project_id = $1
		ORDER BY file_path
		LIMIT $2 OFFSET $3
	`
	rows, err := r.db.QueryContext(ctx, q, projectID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var paths []string
	for rows.Next() {
		var fp string
		if err := rows.Scan(&fp); err != nil {
			return nil, err
		}
		paths = append(paths, fp)
	}
	return paths, rows.Err()
}

func (r *ProjectRepo) LatestSnapshotForFile(ctx context.Context, projectID uuid.UUID, filePath string) (*domain.CodeSnapshot, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	q := `
		SELECT id, project_id, file_path, content_hash, content, file_size, language, created_at
		FROM code_snapshots
		WHERE project_id = $1 AND file_path = $2
		ORDER BY created_at DESC
		LIMIT 1
	`
	var s domain.CodeSnapshot
	err := r.db.QueryRowContext(ctx, q, projectID, filePath).Scan(
		&s.ID, &s.ProjectID, &s.FilePath, &s.ContentHash, &s.Content, &s.FileSize, &s.Language, &s.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &s, nil
}

// Project settings

func (r *ProjectRepo) UpsertProjectSettings(ctx context.Context, s *domain.ProjectSettings) (*domain.ProjectSettings, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	q := `
		INSERT INTO project_settings (project_id, preferred_llm_provider, preferred_model, ignore_patterns, include_file_extensions, max_file_size_kb, auto_generate_stories, min_effort_estimate, max_effort_estimate, default_story_type, notify_on_new_stories, notify_on_conflicts)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		ON CONFLICT (project_id) DO UPDATE SET
			preferred_llm_provider = EXCLUDED.preferred_llm_provider,
			preferred_model = EXCLUDED.preferred_model,
			ignore_patterns = EXCLUDED.ignore_patterns,
			include_file_extensions = EXCLUDED.include_file_extensions,
			max_file_size_kb = EXCLUDED.max_file_size_kb,
			auto_generate_stories = EXCLUDED.auto_generate_stories,
			min_effort_estimate = EXCLUDED.min_effort_estimate,
			max_effort_estimate = EXCLUDED.max_effort_estimate,
			default_story_type = EXCLUDED.default_story_type,
			notify_on_new_stories = EXCLUDED.notify_on_new_stories,
			notify_on_conflicts = EXCLUDED.notify_on_conflicts,
			updated_at = NOW()
		RETURNING id, created_at, updated_at
	`
	var id uuid.UUID
	var createdAt, updatedAt time.Time
	err := r.db.QueryRowContext(ctx, q,
		s.ProjectID, s.PreferredLLMProvider, s.PreferredModel, pqStringArray(s.IgnorePatterns), pqStringArray(s.IncludeFileExtensions), s.MaxFileSizeKB,
		s.AutoGenerateStories, s.MinEffortEstimate, s.MaxEffortEstimate, s.DefaultStoryType, s.NotifyOnNewStories, s.NotifyOnConflicts,
	).Scan(&id, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}
	s.ID = id
	s.CreatedAt = createdAt
	s.UpdatedAt = updatedAt
	return s, nil
}

func (r *ProjectRepo) GetProjectSettings(ctx context.Context, projectID uuid.UUID) (*domain.ProjectSettings, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	q := `
		SELECT id, project_id, preferred_llm_provider, preferred_model, ignore_patterns, include_file_extensions, max_file_size_kb, auto_generate_stories, min_effort_estimate, max_effort_estimate, default_story_type, notify_on_new_stories, notify_on_conflicts, created_at, updated_at
		FROM project_settings
		WHERE project_id = $1
	`
	var s domain.ProjectSettings
	err := r.db.QueryRowContext(ctx, q, projectID).Scan(
		&s.ID, &s.ProjectID, &s.PreferredLLMProvider, &s.PreferredModel, (*StringArray)(&s.IgnorePatterns), (*StringArray)(&s.IncludeFileExtensions),
		&s.MaxFileSizeKB, &s.AutoGenerateStories, &s.MinEffortEstimate, &s.MaxEffortEstimate, &s.DefaultStoryType, &s.NotifyOnNewStories, &s.NotifyOnConflicts, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &s, nil
}

// helpers for text[] bindings

type StringArray []string

func (a *StringArray) Scan(src any) error {
	switch v := src.(type) {
	case []byte:
		// expects format {"a","b"}
		s := string(v)
		s = strings.Trim(s, "{}")
		if s == "" {
			*a = []string{}
			return nil
		}
		parts := strings.Split(s, ",")
		out := make([]string, 0, len(parts))
		for _, p := range parts {
			out = append(out, strings.Trim(p, `"`))
		}
		*a = out
		return nil
	default:
		return nil
	}
}

func pqStringArray(arr []string) any {
	if arr == nil {
		return "{}"
	}
	parts := make([]string, 0, len(arr))
	for _, s := range arr {
		parts = append(parts, `"`+strings.ReplaceAll(s, `"`, `\"`)+`"`)
	}
	return "{" + strings.Join(parts, ",") + "}"
}
