package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/samcharles93/context-pm/internal/core/ports"
)

type OpenRouterProvider struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

type OpenRouterRequest struct {
	Model       string                    `json:"model"`
	Messages    []OpenRouterMessage       `json:"messages"`
	Temperature float64                   `json:"temperature,omitempty"`
	MaxTokens   int                       `json:"max_tokens,omitempty"`
	Metadata    OpenRouterMetadata        `json:"metadata,omitempty"`
}

type OpenRouterMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type OpenRouterMetadata struct {
	AppName string `json:"app_name,omitempty"`
}

type OpenRouterResponse struct {
	ID      string                `json:"id"`
	Object  string                `json:"object"`
	Created int64                 `json:"created"`
	Model   string                `json:"model"`
	Choices []OpenRouterChoice    `json:"choices"`
	Usage   OpenRouterUsage       `json:"usage"`
}

type OpenRouterChoice struct {
	Index        int                 `json:"index"`
	Message      OpenRouterMessage   `json:"message"`
	FinishReason string              `json:"finish_reason"`
}

type OpenRouterUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type OpenRouterModelsResponse struct {
	Data []OpenRouterModel `json:"data"`
}

type OpenRouterModel struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Pricing     Pricing `json:"pricing"`
	Context     int     `json:"context_length"`
}

type Pricing struct {
	Prompt     string `json:"prompt"`
	Completion string `json:"completion"`
}

func NewOpenRouterProvider(apiKey string) *OpenRouterProvider {
	return &OpenRouterProvider{
		apiKey:  apiKey,
		baseURL: "https://openrouter.ai/api/v1",
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

func (o *OpenRouterProvider) Name() string {
	return "openrouter"
}

func (o *OpenRouterProvider) IsAvailable(ctx context.Context) bool {
	if o.apiKey == "" {
		return false
	}

	req, err := http.NewRequestWithContext(ctx, "GET", o.baseURL+"/models", nil)
	if err != nil {
		return false
	}

	req.Header.Set("Authorization", "Bearer "+o.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := o.httpClient.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK
}

func (o *OpenRouterProvider) SupportedModels() []string {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if !o.IsAvailable(ctx) {
		return []string{}
	}

	req, err := http.NewRequestWithContext(ctx, "GET", o.baseURL+"/models", nil)
	if err != nil {
		return []string{}
	}

	req.Header.Set("Authorization", "Bearer "+o.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := o.httpClient.Do(req)
	if err != nil {
		return []string{}
	}
	defer resp.Body.Close()

	var modelsResp OpenRouterModelsResponse
	if err := json.NewDecoder(resp.Body).Decode(&modelsResp); err != nil {
		return []string{}
	}

	// Return popular models or all models (OpenRouter has many)
	supportedModels := []string{}
	popularModels := map[string]bool{
		"openai/gpt-4o":                    true,
		"openai/gpt-4o-mini":               true,
		"anthropic/claude-3.5-sonnet":      true,
		"anthropic/claude-3-haiku":         true,
		"google/gemini-pro-1.5":            true,
		"meta-llama/llama-3.1-70b-instruct": true,
		"mistralai/mixtral-8x7b-instruct":  true,
	}

	for _, model := range modelsResp.Data {
		if popularModels[model.ID] || len(supportedModels) < 20 {
			supportedModels = append(supportedModels, model.ID)
		}
	}

	return supportedModels
}

func (o *OpenRouterProvider) GenerateResponse(ctx context.Context, req *ports.LLMRequest) (*ports.LLMResponse, error) {
	if o.apiKey == "" {
		return nil, fmt.Errorf("OpenRouter API key not configured")
	}

	openrouterReq := OpenRouterRequest{
		Model: req.Model,
		Messages: []OpenRouterMessage{
			{
				Role:    "user",
				Content: req.Prompt,
			},
		},
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
		Metadata: OpenRouterMetadata{
			AppName: "Context PM",
		},
	}

	jsonData, err := json.Marshal(openrouterReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", o.baseURL+"/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Authorization", "Bearer "+o.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("HTTP-Referer", "https://context-pm.app") // Required by OpenRouter
	httpReq.Header.Set("X-Title", "Context PM")

	resp, err := o.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("OpenRouter API error %d: %s", resp.StatusCode, string(body))
	}

	var openrouterResp OpenRouterResponse
	if err := json.NewDecoder(resp.Body).Decode(&openrouterResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if len(openrouterResp.Choices) == 0 {
		return nil, fmt.Errorf("no choices returned from OpenRouter")
	}

	return &ports.LLMResponse{
		Content:      openrouterResp.Choices[0].Message.Content,
		TokensUsed:   openrouterResp.Usage.TotalTokens,
		CostEstimate: o.EstimateCost(req),
		Model:        openrouterResp.Model,
		Provider:     "openrouter",
	}, nil
}

func (o *OpenRouterProvider) EstimateCost(req *ports.LLMRequest) float64 {
	// OpenRouter pricing varies by model - these are rough estimates
	// In practice, you'd want to fetch real-time pricing from their API
	costPer1KTokens := map[string]float64{
		"openai/gpt-4o":                    0.005,  // $5 per 1M tokens
		"openai/gpt-4o-mini":               0.0015, // $1.50 per 1M tokens
		"anthropic/claude-3.5-sonnet":      0.003,  // $3 per 1M input tokens
		"anthropic/claude-3-haiku":         0.00025, // $0.25 per 1M input tokens
		"google/gemini-pro-1.5":            0.00125, // $1.25 per 1M tokens
		"meta-llama/llama-3.1-70b-instruct": 0.0009,  // $0.90 per 1M tokens
		"mistralai/mixtral-8x7b-instruct":  0.0006,  // $0.60 per 1M tokens
	}

	rate, exists := costPer1KTokens[req.Model]
	if !exists {
		rate = 0.002 // Default fallback
	}

	// Rough token estimation: ~4 characters per token
	estimatedTokens := float64(len(req.Prompt)) / 4.0
	if req.MaxTokens > 0 {
		estimatedTokens += float64(req.MaxTokens) // Add expected completion tokens
	} else {
		estimatedTokens += 100 // Default completion estimate
	}

	return (estimatedTokens / 1000.0) * rate
}

func (o *OpenRouterProvider) SetAPIKey(apiKey string) {
	o.apiKey = apiKey
}

func (o *OpenRouterProvider) GetAPIKey() string {
	return o.apiKey
}
