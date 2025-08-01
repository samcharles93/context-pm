package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/pgvector/pgvector-go"
)

type StoryType string

const (
	StoryTypeFeature       StoryType = "feature"
	StoryTypeBug           StoryType = "bug"
	StoryTypeRefactor      StoryType = "refactor"
	StoryTypeExploration   StoryType = "exploration"
	StoryTypeChore         StoryType = "chore"
	StoryTypeDocumentation StoryType = "documentation"
)

type StoryPriority string

const (
	StoryPriorityLow    StoryPriority = "low"
	StoryPriorityMedium StoryPriority = "medium"
	StoryPriorityHigh   StoryPriority = "high"
	StoryPriorityUrgent StoryPriority = "urgent"
)

type StoryStatus string

const (
	StoryStatusDiscovered StoryStatus = "discovered"
	StoryStatusPlanned    StoryStatus = "planned"
	StoryStatusActive     StoryStatus = "active"
	StoryStatusBlocked    StoryStatus = "blocked"
	StoryStatusReview     StoryStatus = "review"
	StoryStatusCompleted  StoryStatus = "completed"
	StoryStatusObsolete   StoryStatus = "obsolete"
)

type Story struct {
	ID                     uuid.UUID        `json:"id" db:"id"`
	ProjectID              uuid.UUID        `json:"project_id" db:"project_id"`
	Title                  string           `json:"title" db:"title"`
	Description            *string          `json:"description" db:"description"`
	StoryType              StoryType        `json:"story_type" db:"story_type"`
	Priority               StoryPriority    `json:"priority" db:"priority"`
	Status                 StoryStatus      `json:"status" db:"status"`
	ContextFingerprint     *string          `json:"context_fingerprint" db:"context_fingerprint"`
	Embedding              *pgvector.Vector `json:"embedding" db:"embedding"`
	EffortEstimate         *int             `json:"effort_estimate" db:"effort_estimate"`
	ConfidenceScore        float64          `json:"confidence_score" db:"confidence_score"`
	ParentStoryID          *uuid.UUID       `json:"parent_story_id" db:"parent_story_id"`
	EpicID                 *uuid.UUID       `json:"epic_id" db:"epic_id"`
	CreatedAt              time.Time        `json:"created_at" db:"created_at"`
	UpdatedAt              time.Time        `json:"updated_at" db:"updated_at"`
	StartedAt              *time.Time       `json:"started_at" db:"started_at"`
	CompletedAt            *time.Time       `json:"completed_at" db:"completed_at"`
	EstimatedHours         *float64         `json:"estimated_hours" db:"estimated_hours"`
	ActualHours            *float64         `json:"actual_hours" db:"actual_hours"`
	GeneratedByLLM         bool             `json:"generated_by_llm" db:"generated_by_llm"`
	LLMProvider            *string          `json:"llm_provider" db:"llm_provider"`
	GenerationPromptHash   *string          `json:"generation_prompt_hash" db:"generation_prompt_hash"`
	Tags                   []string         `json:"tags" db:"tags"`
}

type RelationshipType string

const (
	RelationshipTypeModifies   RelationshipType = "modifies"
	RelationshipTypeDependsOn  RelationshipType = "depends_on"
	RelationshipTypeTests      RelationshipType = "tests"
	RelationshipTypeDocuments  RelationshipType = "documents"
	RelationshipTypeConfigures RelationshipType = "configures"
)

type StoryFile struct {
	ID               uuid.UUID        `json:"id" db:"id"`
	StoryID          uuid.UUID        `json:"story_id" db:"story_id"`
	FilePath         string           `json:"file_path" db:"file_path"`
	SnapshotID       *uuid.UUID       `json:"snapshot_id" db:"snapshot_id"`
	RelationshipType RelationshipType `json:"relationship_type" db:"relationship_type"`
	Confidence       float64          `json:"confidence" db:"confidence"`
	CreatedAt        time.Time        `json:"created_at" db:"created_at"`
}

type StoryRelationshipType string

const (
	StoryRelationshipBlocks     StoryRelationshipType = "blocks"
	StoryRelationshipEnables    StoryRelationshipType = "enables"
	StoryRelationshipConflicts  StoryRelationshipType = "conflicts"
	StoryRelationshipSimilar    StoryRelationshipType = "similar"
	StoryRelationshipDependsOn  StoryRelationshipType = "depends_on"
	StoryRelationshipDuplicates StoryRelationshipType = "duplicates"
)

type StoryRelationship struct {
	ID               uuid.UUID             `json:"id" db:"id"`
	FromStoryID      uuid.UUID             `json:"from_story_id" db:"from_story_id"`
	ToStoryID        uuid.UUID             `json:"to_story_id" db:"to_story_id"`
	RelationshipType StoryRelationshipType `json:"relationship_type" db:"relationship_type"`
	Confidence       float64               `json:"confidence" db:"confidence"`
	IsBidirectional  bool                  `json:"is_bidirectional" db:"is_bidirectional"`
	CreatedAt        time.Time             `json:"created_at" db:"created_at"`
	CreatedBy        string                `json:"created_by" db:"created_by"`
	Notes            *string               `json:"notes" db:"notes"`
}
