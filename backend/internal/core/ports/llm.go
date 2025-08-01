package ports

import (
	"context"

	"github.com/samcharles93/context-pm/internal/core/domain"
)

type LLMRequest struct {
	Prompt      string            `json:"prompt"`
	Model       string            `json:"model"`
	Temperature float64           `json:"temperature,omitempty"`
	MaxTokens   int               `json:"max_tokens,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

type LLMResponse struct {
	Content      string  `json:"content"`
	TokensUsed   int     `json:"tokens_used"`
	CostEstimate float64 `json:"cost_estimate"`
	Model        string  `json:"model"`
	Provider     string  `json:"provider"`
}

type LLMProvider interface {
	Name() string
	IsAvailable(ctx context.Context) error
	SupportedModels() []string
	GenerateResponse(ctx context.Context, req *LLMRequest) (*LLMResponse, error)
	EstimateCost(ctx context.Context, req *LLMRequest) (float64, error)
	SetAPIKey(apiKey string)
	GetAPIKey() string
}

type LLMService interface {
	GetAvailableProviders() []string
	GetProvider(name string) (LLMProvider, error)
	GenerateStories(ctx context.Context, projectID string) ([]*domain.Story, error)
	AnalyzeCodeContext(ctx context.Context, projectID string, filePaths []string) (*domain.LLMInteraction, error)
	EstimateEffort(ctx context.Context, storyID string) (int, error)
	DetectRelationships(ctx context.Context, projectID string) ([]*domain.StoryRelationship, error)
}
