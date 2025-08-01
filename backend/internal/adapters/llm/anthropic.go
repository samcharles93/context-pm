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

type AnthropicProvider struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

type AnthropicRequest struct {
	Model     string `json:"model"`
	MaxTokens int    `json:"max_tokens"`
	Messages  []AnthropicMessage `json:"messages"`
}

type AnthropicMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type AnthropicResponse struct {
	ID      string              `json:"id"`
	Type    string              `json:"type"`
	Role    string              `json:"role"`
	Content []AnthropicContent  `json:"content"`
	Model   string              `json:"model"`
	Usage   AnthropicUsage      `json:"usage"`
}

type AnthropicContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type AnthropicUsage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

func NewAnthropicProvider(apiKey string) *AnthropicProvider {
	return &AnthropicProvider{
		apiKey:  apiKey,
		baseURL: "https://api.anthropic.com/v1",
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

func (a *AnthropicProvider) Name() string {
	return "anthropic"
}

func (a *AnthropicProvider) IsAvailable(ctx context.Context) bool {
	if a.apiKey == "" {
		return false
	}

	// Test with a simple request to messages endpoint
	testReq := AnthropicRequest{
		Model:     "claude-3-haiku-20240307",
		MaxTokens: 1,
		Messages: []AnthropicMessage{
			{
				Role:    "user",
				Content: "Hi",
			},
		},
	}

	jsonData, err := json.Marshal(testReq)
	if err != nil {
		return false
	}

	req, err := http.NewRequestWithContext(ctx, "POST", a.baseURL+"/messages", bytes.NewBuffer(jsonData))
	if err != nil {
		return false
	}

	req.Header.Set("x-api-key", a.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK
}

func (a *AnthropicProvider) SupportedModels() []string {
	// Anthropic doesn't have a models endpoint like OpenAI
	// Return known available models
	return []string{
		"claude-3-5-sonnet-20241022",
		"claude-3-5-haiku-20241022",
		"claude-3-opus-20240229",
		"claude-3-sonnet-20240229",
		"claude-3-haiku-20240307",
	}
}

func (a *AnthropicProvider) GenerateResponse(ctx context.Context, req *ports.LLMRequest) (*ports.LLMResponse, error) {
	if a.apiKey == "" {
		return nil, fmt.Errorf("Anthropic API key not configured")
	}

	maxTokens := req.MaxTokens
	if maxTokens == 0 {
		maxTokens = 1000 // Default max tokens
	}

	anthropicReq := AnthropicRequest{
		Model:     req.Model,
		MaxTokens: maxTokens,
		Messages: []AnthropicMessage{
			{
				Role:    "user",
				Content: req.Prompt,
			},
		},
	}

	jsonData, err := json.Marshal(anthropicReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", a.baseURL+"/messages", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("x-api-key", a.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("anthropic-version", "2023-06-01")

	resp, err := a.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Anthropic API error %d: %s", resp.StatusCode, string(body))
	}

	var anthropicResp AnthropicResponse
	if err := json.NewDecoder(resp.Body).Decode(&anthropicResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if len(anthropicResp.Content) == 0 {
		return nil, fmt.Errorf("no content returned from Anthropic")
	}

	return &ports.LLMResponse{
		Content:      anthropicResp.Content[0].Text,
		TokensUsed:   anthropicResp.Usage.InputTokens + anthropicResp.Usage.OutputTokens,
		CostEstimate: a.EstimateCost(req),
		Model:        anthropicResp.Model,
		Provider:     "anthropic",
	}, nil
}

func (a *AnthropicProvider) EstimateCost(req *ports.LLMRequest) float64 {
	// Anthropic pricing (as of 2024)
	inputCostPer1KTokens := map[string]float64{
		"claude-3-5-sonnet-20241022": 0.003,  // $3 per 1M input tokens
		"claude-3-5-haiku-20241022":  0.001,  // $1 per 1M input tokens
		"claude-3-opus-20240229":     0.015,  // $15 per 1M input tokens
		"claude-3-sonnet-20240229":   0.003,  // $3 per 1M input tokens
		"claude-3-haiku-20240307":    0.00025, // $0.25 per 1M input tokens
	}

	outputCostPer1KTokens := map[string]float64{
		"claude-3-5-sonnet-20241022": 0.015,  // $15 per 1M output tokens
		"claude-3-5-haiku-20241022":  0.005,  // $5 per 1M output tokens
		"claude-3-opus-20240229":     0.075,  // $75 per 1M output tokens
		"claude-3-sonnet-20240229":   0.015,  // $15 per 1M output tokens
		"claude-3-haiku-20240307":    0.00125, // $1.25 per 1M output tokens
	}

	inputRate, exists := inputCostPer1KTokens[req.Model]
	if !exists {
		inputRate = 0.003 // Default fallback
	}

	outputRate, exists := outputCostPer1KTokens[req.Model]
	if !exists {
		outputRate = 0.015 // Default fallback
	}

	// Rough token estimation: ~4 characters per token
	inputTokens := float64(len(req.Prompt)) / 4.0
	outputTokens := 100.0 // Default completion estimate
	if req.MaxTokens > 0 {
		outputTokens = float64(req.MaxTokens)
	}

	inputCost := (inputTokens / 1000.0) * inputRate
	outputCost := (outputTokens / 1000.0) * outputRate

	return inputCost + outputCost
}

func (a *AnthropicProvider) SetAPIKey(apiKey string) {
	a.apiKey = apiKey
}

func (a *AnthropicProvider) GetAPIKey() string {
	return a.apiKey
}
