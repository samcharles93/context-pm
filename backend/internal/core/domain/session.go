package domain

import (
	"time"

	"github.com/google/uuid"
)

type DetectionMethod string

const (
	DetectionMethodFileWatcher DetectionMethod = "file_watcher"
	DetectionMethodGitCommits  DetectionMethod = "git_commits"
	DetectionMethodManual      DetectionMethod = "manual"
)

type WorkSession struct {
	ID                      uuid.UUID       `json:"id" db:"id"`
	StoryID                 uuid.UUID       `json:"story_id" db:"story_id"`
	StartedAt               time.Time       `json:"started_at" db:"started_at"`
	EndedAt                 *time.Time      `json:"ended_at" db:"ended_at"`
	DurationMinutes         *int            `json:"duration_minutes" db:"duration_minutes"`
	FilesChanged            []string        `json:"files_changed" db:"files_changed"`
	Commits                 []string        `json:"commits" db:"commits"`
	Notes                   *string         `json:"notes" db:"notes"`
	DetectedAutomatically   bool            `json:"detected_automatically" db:"detected_automatically"`
	DetectionMethod         DetectionMethod `json:"detection_method" db:"detection_method"`
	IDEProjectPath          *string         `json:"ide_project_path" db:"ide_project_path"`
	ActiveFiles             []string        `json:"active_files" db:"active_files"`
}
