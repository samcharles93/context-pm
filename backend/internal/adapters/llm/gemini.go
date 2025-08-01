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

type GeminiProvider struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

type GeminiRequest struct {
	Contents []GeminiContent `json:"contents"`
}

type GeminiContent struct {
	Parts []GeminiPart `json:"parts"`
}

type GeminiPart struct {
	Text string `json:"text"`
}

type GeminiResponse struct {
	Candidates []GeminiCandidate `json:"candidates"`
	UsageMetadata GeminiUsage    `json:"usageMetadata,omitempty"`
}

type GeminiCandidate struct {
	Content GeminiContent `json:"content"`
}

type GeminiUsage struct {
	PromptTokenCount     int `json:"promptTokenCount"`
	CandidatesTokenCount int `json:"candidatesTokenCount"`
	TotalTokenCount      int `json:"totalTokenCount"`
}

type GeminiModelsResponse struct {
	Models []GeminiModel `json:"models"`
}

type GeminiModel struct {
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
}

func NewGeminiProvider(apiKey string) *GeminiProvider {
	return &GeminiProvider{
		apiKey:  apiKey,
		baseURL: "https://generativelanguage.googleapis.com/v1beta",
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

func (g *GeminiProvider) Name() string {
	return "gemini"
}

func (g *GeminiProvider) IsAvailable(ctx context.Context) bool {
	if g.apiKey == "" {
		return false
	}

	req, err := http.NewRequestWithContext(ctx, "GET", g.baseURL+"/models?key="+g.apiKey, nil)
	if err != nil {
		return false
	}

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK
}

func (g *GeminiProvider) SupportedModels() []string {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if !g.IsAvailable(ctx) {
		return []string{}
	}

	req, err := http.NewRequestWithContext(ctx, "GET", g.baseURL+"/models?key="+g.apiKey, nil)
	if err != nil {
		return []string{}
	}

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return []string{}
	}
	defer resp.Body.Close()

	var modelsResp GeminiModelsResponse
	if err := json.NewDecoder(resp.Body).Decode(&modelsResp); err != nil {
		return []string{}
	}

	// Filter to commonly used models and extract model names
	supportedModels := []string{}
	for _, model := range modelsResp.Models {
		// Gemini model names come with "models/" prefix
		// Extract just the model name (e.g., "gemini-1.5-pro")
		if len(model.Name) > 7 && model.Name[:7] == "models/" {
			modelName := model.Name[7:]
			// Filter to common generative models
			if isGenerativeModel(modelName) {
				supportedModels = append(supportedModels, modelName)
			}
		}
	}

	return supportedModels
}

func isGenerativeModel(name string) bool {
	generativeModels := map[string]bool{
		"gemini-1.5-pro":           true,
		"gemini-1.5-flash":         true,
		"gemini-1.0-pro":           true,
		"gemini-pro":               true,
		"gemini-pro-vision":        true,
	}
	return generativeModels[name]
}

func (g *GeminiProvider) GenerateResponse(ctx context.Context, req *ports.LLMRequest) (*ports.LLMResponse, error) {
	if g.apiKey == "" {
		return nil, fmt.Errorf("Gemini API key not configured")
	}

	geminiReq := GeminiRequest{
		Contents: []GeminiContent{
			{
				Parts: []GeminiPart{
					{
						Text: req.Prompt,
					},
				},
			},
		},
	}

	jsonData, err := json.Marshal(geminiReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	url := fmt.Sprintf("%s/models/%s:generateContent?key=%s", g.baseURL, req.Model, g.apiKey)
	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := g.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Gemini API error %d: %s", resp.StatusCode, string(body))
	}

	var geminiResp GeminiResponse
	if err := json.NewDecoder(resp.Body).Decode(&geminiResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if len(geminiResp.Candidates) == 0 || len(geminiResp.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("no content returned from Gemini")
	}

	tokensUsed := 0
	if geminiResp.UsageMetadata.TotalTokenCount > 0 {
		tokensUsed = geminiResp.UsageMetadata.TotalTokenCount
	}

	return &ports.LLMResponse{
		Content:      geminiResp.Candidates[0].Content.Parts[0].Text,
		TokensUsed:   tokensUsed,
		CostEstimate: g.EstimateCost(req),
		Model:        req.Model,
		Provider:     "gemini",
	}, nil
}

func (g *GeminiProvider) EstimateCost(req *ports.LLMRequest) float64 {
	// Gemini pricing (as of 2024)
	costPer1KTokens := map[string]float64{
		"gemini-1.5-pro":     0.00125, // $1.25 per 1M input tokens, $5 per 1M output
		"gemini-1.5-flash":   0.000075, // $0.075 per 1M input tokens, $0.30 per 1M output
		"gemini-1.0-pro":     0.0005,  // $0.50 per 1M input tokens, $1.50 per 1M output
		"gemini-pro":         0.0005,  // Same as gemini-1.0-pro
		"gemini-pro-vision":  0.00025, // $0.25 per 1M input tokens, $0.50 per 1M output
	}

	rate, exists := costPer1KTokens[req.Model]
	if !exists {
		rate = 0.0005 // Default fallback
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

func (g *GeminiProvider) SetAPIKey(apiKey string) {
	g.apiKey = apiKey
}

func (g *GeminiProvider) GetAPIKey() string {
	return g.apiKey
}
