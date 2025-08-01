package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"github.com/samcharles93/context-pm/internal/core/ports"
)

type VectorRepo struct {
	db *sql.DB
}

func NewVectorRepo(db *sql.DB) *VectorRepo {
	return &VectorRepo{db: db}
}

var _ ports.VectorRepository = (*VectorRepo)(nil)

func (r *VectorRepo) UpdateProjectEmbedding(ctx context.Context, projectID uuid.UUID, vec []float32) error {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	q := `UPDATE projects SET context_embedding = $1, updated_at = NOW() WHERE id=$2`
	res, err := r.db.ExecContext(ctx, q, vec, projectID)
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

func (r *VectorRepo) UpdateStoryEmbedding(ctx context.Context, storyID uuid.UUID, vec []float32) error {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	q := `UPDATE stories SET embedding = $1, updated_at = NOW() WHERE id=$2`
	res, err := r.db.ExecContext(ctx, q, vec, storyID)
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

func (r *VectorRepo) FindSimilarStories(ctx context.Context, projectID *uuid.UUID, embedding []float32, similarityThreshold float64, limit int) ([]struct {
	StoryID    uuid.UUID
	Title      string
	Similarity float64
}, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()

	// Prefer using the SQL function if available
	q := `
		SELECT story_id, title, similarity_score
		FROM find_similar_stories($1, $2, $3, $4)
	`
	rows, err := r.db.QueryContext(ctx, q, embedding, projectID, similarityThreshold, limit)
	if err != nil {
		// Fallback to manual query if function not present
		if !errors.Is(err, sql.ErrNoRows) {
			// try manual approach
			q2 := `
				SELECT id, title, 1 - (embedding <=> $1) AS similarity
				FROM stories
				WHERE embedding IS NOT NULL
				` + projectFilter(projectID) + `
				ORDER BY embedding <=> $1
				LIMIT $2
			`
			var rows2 *sql.Rows
			if projectID != nil {
				rows2, err = r.db.QueryContext(ctx, q2, embedding, limit, *projectID)
			} else {
				rows2, err = r.db.QueryContext(ctx, q2, embedding, limit)
			}
			if err != nil {
				return nil, err
			}
			defer rows2.Close()
			var out []struct {
				StoryID    uuid.UUID
				Title      string
				Similarity float64
			}
			for rows2.Next() {
				var item struct {
					StoryID    uuid.UUID
					Title      string
					Similarity float64
				}
				if err := rows2.Scan(&item.StoryID, &item.Title, &item.Similarity); err != nil {
					return nil, err
				}
				out = append(out, item)
			}
			return out, rows2.Err()
		}
		// if ErrNoRows just continue to return empty
		return []struct {
			StoryID    uuid.UUID
			Title      string
			Similarity float64
		}{}, nil
	}
	defer rows.Close()

	var result []struct {
		StoryID    uuid.UUID
		Title      string
		Similarity float64
	}
	for rows.Next() {
		var item struct {
			StoryID    uuid.UUID
			Title      string
			Similarity float64
		}
		if err := rows.Scan(&item.StoryID, &item.Title, &item.Similarity); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func projectFilter(projectID *uuid.UUID) string {
	if projectID == nil {
		return ""
	}
	return "AND project_id = $3"
}
