package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/pgvector/pgvector-go"
)

type Project struct {
	ID                  uuid.UUID       `json:"id" db:"id"`
	Name                string          `json:"name" db:"name"`
	Description         *string         `json:"description" db:"description"`
	RootPath            string          `json:"root_path" db:"root_path"`
	ContextEmbedding    *pgvector.Vector `json:"context_embedding" db:"context_embedding"`
	GitRepoURL          *string         `json:"git_repo_url" db:"git_repo_url"`
	DefaultBranch       string          `json:"default_branch" db:"default_branch"`
	LanguagePrimary     *string         `json:"language_primary" db:"language_primary"`
	FrameworkDetected   *string         `json:"framework_detected" db:"framework_detected"`
	CreatedAt           time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt           time.Time       `json:"updated_at" db:"updated_at"`
	LastScannedAt       *time.Time      `json:"last_scanned_at" db:"last_scanned_at"`
	IsActive            bool            `json:"is_active" db:"is_active"`
}

type CodeSnapshot struct {
	ID          uuid.UUID `json:"id" db:"id"`
	ProjectID   uuid.UUID `json:"project_id" db:"project_id"`
	FilePath    string    `json:"file_path" db:"file_path"`
	ContentHash string    `json:"content_hash" db:"content_hash"`
	Content     *string   `json:"content" db:"content"`
	FileSize    *int      `json:"file_size" db:"file_size"`
	Language    *string   `json:"language" db:"language"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type ProjectSettings struct {
	ID                        uuid.UUID `json:"id" db:"id"`
	ProjectID                 uuid.UUID `json:"project_id" db:"project_id"`
	PreferredLLMProvider      string    `json:"preferred_llm_provider" db:"preferred_llm_provider"`
	PreferredModel            string    `json:"preferred_model" db:"preferred_model"`
	IgnorePatterns            []string  `json:"ignore_patterns" db:"ignore_patterns"`
	IncludeFileExtensions     []string  `json:"include_file_extensions" db:"include_file_extensions"`
	MaxFileSizeKB             int       `json:"max_file_size_kb" db:"max_file_size_kb"`
	AutoGenerateStories       bool      `json:"auto_generate_stories" db:"auto_generate_stories"`
	MinEffortEstimate         int       `json:"min_effort_estimate" db:"min_effort_estimate"`
	MaxEffortEstimate         int       `json:"max_effort_estimate" db:"max_effort_estimate"`
	DefaultStoryType          string    `json:"default_story_type" db:"default_story_type"`
	NotifyOnNewStories        bool      `json:"notify_on_new_stories" db:"notify_on_new_stories"`
	NotifyOnConflicts         bool      `json:"notify_on_conflicts" db:"notify_on_conflicts"`
	CreatedAt                 time.Time `json:"created_at" db:"created_at"`
	UpdatedAt                 time.Time `json:"updated_at" db:"updated_at"`
}

type UserSettings struct {
	ID             uuid.UUID         `json:"id" db:"id"`
	LLMProviders   map[string]string `json:"llm_providers" db:"llm_providers"`     // provider_name -> api_key
	DefaultProvider string           `json:"default_provider" db:"default_provider"`
	DefaultModel   string           `json:"default_model" db:"default_model"`
	OllamaBaseURL  *string          `json:"ollama_base_url" db:"ollama_base_url"`
	CreatedAt      time.Time        `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time        `json:"updated_at" db:"updated_at"`
}
