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

type OpenAIProvider struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

type OpenAIRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Temperature float64   `json:"temperature,omitempty"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type OpenAIResponse struct {
	ID      string   `json:"id"`
	Object  string   `json:"object"`
	Created int64    `json:"created"`
	Model   string   `json:"model"`
	Choices []Choice `json:"choices"`
	Usage   Usage    `json:"usage"`
}

type Choice struct {
	Index        int     `json:"index"`
	Message      Message `json:"message"`
	FinishReason string  `json:"finish_reason"`
}

type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type OpenAIModelsResponse struct {
	Object string       `json:"object"`
	Data   []OpenAIModel `json:"data"`
}

type OpenAIModel struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	OwnedBy string `json:"owned_by"`
}

func NewOpenAIProvider(apiKey string) *OpenAIProvider {
	return &OpenAIProvider{
		apiKey:  apiKey,
		baseURL: "https://api.openai.com/v1",
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

func (o *OpenAIProvider) Name() string {
	return "openai"
}

func (o *OpenAIProvider) IsAvailable(ctx context.Context) bool {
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

func (o *OpenAIProvider) SupportedModels() []string {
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

	var modelsResp OpenAIModelsResponse
	if err := json.NewDecoder(resp.Body).Decode(&modelsResp); err != nil {
		return []string{}
	}

	// Filter to commonly used chat models
	supportedModels := []string{}
	commonModels := map[string]bool{
		"gpt-4o":               true,
		"gpt-4o-mini":          true,
		"gpt-4":                true,
		"gpt-4-turbo":          true,
		"gpt-3.5-turbo":        true,
		"gpt-3.5-turbo-16k":    true,
	}

	for _, model := range modelsResp.Data {
		if commonModels[model.ID] {
			supportedModels = append(supportedModels, model.ID)
		}
	}

	return supportedModels
}

func (o *OpenAIProvider) GenerateResponse(ctx context.Context, req *ports.LLMRequest) (*ports.LLMResponse, error) {
	if o.apiKey == "" {
		return nil, fmt.Errorf("OpenAI API key not configured")
	}

	openaiReq := OpenAIRequest{
		Model: req.Model,
		Messages: []Message{
			{
				Role:    "user",
				Content: req.Prompt,
			},
		},
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
	}

	jsonData, err := json.Marshal(openaiReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", o.baseURL+"/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Authorization", "Bearer "+o.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := o.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("OpenAI API error %d: %s", resp.StatusCode, string(body))
	}

	var openaiResp OpenAIResponse
	if err := json.NewDecoder(resp.Body).Decode(&openaiResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if len(openaiResp.Choices) == 0 {
		return nil, fmt.Errorf("no choices returned from OpenAI")
	}

	return &ports.LLMResponse{
		Content:      openaiResp.Choices[0].Message.Content,
		TokensUsed:   openaiResp.Usage.TotalTokens,
		CostEstimate: o.EstimateCost(req),
		Model:        openaiResp.Model,
		Provider:     "openai",
	}, nil
}

func (o *OpenAIProvider) EstimateCost(req *ports.LLMRequest) float64 {
	// Rough cost estimation based on OpenAI pricing (as of 2024)
	// These are approximations - actual costs may vary
	costPer1KTokens := map[string]float64{
		"gpt-4o":               0.005,  // $5 per 1M tokens
		"gpt-4o-mini":          0.0015, // $1.50 per 1M tokens
		"gpt-4":                0.03,   // $30 per 1M tokens
		"gpt-4-turbo":          0.01,   // $10 per 1M tokens
		"gpt-3.5-turbo":        0.002,  // $2 per 1M tokens
		"gpt-3.5-turbo-16k":    0.004,  // $4 per 1M tokens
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

func (o *OpenAIProvider) SetAPIKey(apiKey string) {
	o.apiKey = apiKey
}

func (o *OpenAIProvider) GetAPIKey() string {
	return o.apiKey
}
