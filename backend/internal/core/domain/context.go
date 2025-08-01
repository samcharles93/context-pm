package domain

import (
	"time"

	"github.com/google/uuid"
)

type InteractionType string

const (
	InteractionTypeStoryGeneration      InteractionType = "story_generation"
	InteractionTypeAnalysis             InteractionType = "analysis"
	InteractionTypeRelationshipDetection InteractionType = "relationship_detection"
	InteractionTypeEffortEstimation     InteractionType = "effort_estimation"
)

type LLMInteraction struct {
	ID               uuid.UUID       `json:"id" db:"id"`
	ProjectID        uuid.UUID       `json:"project_id" db:"project_id"`
	StoryID          *uuid.UUID      `json:"story_id" db:"story_id"`
	Provider         string          `json:"provider" db:"provider"`
	Model            string          `json:"model" db:"model"`
	InteractionType  InteractionType `json:"interaction_type" db:"interaction_type"`
	PromptText       string          `json:"prompt_text" db:"prompt_text"`
	PromptHash       string          `json:"prompt_hash" db:"prompt_hash"`
	ResponseText     *string         `json:"response_text" db:"response_text"`
	TokensUsed       *int            `json:"tokens_used" db:"tokens_used"`
	CostEstimate     *float64        `json:"cost_estimate" db:"cost_estimate"`
	Success          bool            `json:"success" db:"success"`
	ErrorMessage     *string         `json:"error_message" db:"error_message"`
	ResponseTimeMs   *int            `json:"response_time_ms" db:"response_time_ms"`
	CreatedAt        time.Time       `json:"created_at" db:"created_at"`
}
