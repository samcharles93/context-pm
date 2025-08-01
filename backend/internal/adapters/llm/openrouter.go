package llm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/samcharles93/context-pm/internal/core/ports"
)

type OpenRouterProvider struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

type OpenRouterRequest struct {
	Model       string              `json:"model"`
	Messages    []OpenRouterMessage `json:"messages"`
	Temperature float64             `json:"temperature,omitempty"`
	MaxTokens   int                 `json:"max_tokens,omitempty"`
	Stream      bool                `json:"stream"`
	Metadata    OpenRouterMetadata  `json:"metadata,omitempty"`
}

type OpenRouterMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type OpenRouterMetadata struct {
	AppName string `json:"app_name,omitempty"`
}

type OpenRouterResponse struct {
	ID      string             `json:"id"`
	Object  string             `json:"object"`
	Created int64              `json:"created"`
	Model   string             `json:"model"`
	Choices []OpenRouterChoice `json:"choices"`
	Usage   OpenRouterUsage    `json:"usage"`
}

type OpenRouterChoice struct {
	Index        int                `json:"index"`
	Message      *OpenRouterMessage `json:"message,omitempty"`
	Delta        *OpenRouterMessage `json:"delta,omitempty"`
	FinishReason *string            `json:"finish_reason,omitempty"`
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

func (o *OpenRouterProvider) IsAvailable(ctx context.Context) error {
	if o.apiKey == "" {
		return fmt.Errorf("missing API key")
	}

	req, err := http.NewRequestWithContext(ctx, "GET", o.baseURL+"/models", nil)
	if err != nil {
		return fmt.Errorf("create request failed: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+o.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := o.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("openrouter not available: status %d: %s", resp.StatusCode, string(body))
	}
	return nil
}

func (o *OpenRouterProvider) SupportedModels() []string {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := o.IsAvailable(ctx); err != nil {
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
		"openai/gpt-4o":                     true,
		"openai/gpt-4o-mini":                true,
		"anthropic/claude-3.5-sonnet":       true,
		"anthropic/claude-3-haiku":          true,
		"google/gemini-pro-1.5":             true,
		"meta-llama/llama-3.1-70b-instruct": true,
		"mistralai/mixtral-8x7b-instruct":   true,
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
		Stream:      true,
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
	httpReq.Header.Set("HTTP-Referer", "https://context-pm.app")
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

	// Handle streaming response
	return o.handleStreamingResponse(ctx, resp, req)
}

func (o *OpenRouterProvider) handleStreamingResponse(ctx context.Context, resp *http.Response, req *ports.LLMRequest) (*ports.LLMResponse, error) {
	var fullContent strings.Builder
	var totalTokens int
	var modelName string

	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, ":") {
			continue
		}

		// Process SSE data lines
		if strings.HasPrefix(line, "data: ") {
			data := strings.TrimPrefix(line, "data: ")
			if data == "[DONE]" {
				break
			}

			var streamResp OpenRouterResponse
			if err := json.Unmarshal([]byte(data), &streamResp); err != nil {
				continue // Skip malformed JSON
			}

			if len(streamResp.Choices) > 0 {
				choice := streamResp.Choices[0]
				if choice.Delta != nil && choice.Delta.Content != "" {
					fullContent.WriteString(choice.Delta.Content)
				}

				// Update model name and token usage
				if streamResp.Model != "" {
					modelName = streamResp.Model
				}
				if streamResp.Usage.TotalTokens > 0 {
					totalTokens = streamResp.Usage.TotalTokens
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading streaming response: %w", err)
	}

	cost, _ := o.EstimateCost(ctx, req)

	return &ports.LLMResponse{
		Content:      fullContent.String(),
		TokensUsed:   totalTokens,
		CostEstimate: cost,
		Model:        modelName,
		Provider:     "openrouter",
	}, nil
}

func (o *OpenRouterProvider) EstimateCost(ctx context.Context, req *ports.LLMRequest) (float64, error) {
	// OpenRouter pricing varies by model - these are rough estimates
	// In practice, you'd want to fetch real-time pricing from their API
	costPer1MTokens := map[string]float64{
		"openai/gpt-4o":                     0.005,   // $5 per 1M tokens
		"openai/gpt-4o-mini":                0.0015,  // $1.50 per 1M tokens
		"anthropic/claude-3.5-sonnet":       0.003,   // $3 per 1M input tokens
		"anthropic/claude-3-haiku":          0.00025, // $0.25 per 1M input tokens
		"google/gemini-pro-1.5":             0.00125, // $1.25 per 1M tokens
		"meta-llama/llama-3.1-70b-instruct": 0.0009,  // $0.90 per 1M tokens
		"mistralai/mixtral-8x7b-instruct":   0.0006,  // $0.60 per 1M tokens
	}

	rate, exists := costPer1MTokens[req.Model]
	if !exists {
		rate = 0.002 // Default fallback
	}

	// Rough token estimation: ~4 characters per token
	estimatedTokens := float64(len(req.Prompt)) / 4.0
	if req.MaxTokens > 0 {
		estimatedTokens += float64(req.MaxTokens)
	} else {
		estimatedTokens += 100
	}

	return (estimatedTokens / 1000.0) * rate, nil
}

func (o *OpenRouterProvider) SetAPIKey(apiKey string) {
	o.apiKey = apiKey
}

func (o *OpenRouterProvider) GetAPIKey() string {
	return o.apiKey
}
