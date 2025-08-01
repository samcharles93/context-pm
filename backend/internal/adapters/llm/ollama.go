package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/samcharles93/context-pm/internal/core/ports"
)

type OllamaProvider struct {
	baseURL    string
	httpClient *http.Client
}

type OllamaRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

type OllamaResponse struct {
	Model     string    `json:"model"`
	CreatedAt time.Time `json:"created_at"`
	Response  string    `json:"response"`
	Done      bool      `json:"done"`
}

type OllamaListResponse struct {
	Models []OllamaModel `json:"models"`
}

type OllamaModel struct {
	Name       string    `json:"name"`
	ModifiedAt time.Time `json:"modified_at"`
	Size       int64     `json:"size"`
}

func NewOllamaProvider(baseURL string) *OllamaProvider {
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}

	return &OllamaProvider{
		baseURL: strings.TrimSuffix(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

func (o *OllamaProvider) Name() string {
	return "ollama"
}

func (o *OllamaProvider) IsAvailable(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, "GET", o.baseURL+"/api/tags", nil)
	if err != nil {
		return fmt.Errorf("create request failed: %w", err)
	}

	resp, err := o.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("ollama not available: status %d: %s", resp.StatusCode, string(body))
	}
	return nil
}

func (o *OllamaProvider) SupportedModels() []string {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := o.IsAvailable(ctx); err != nil {
		return []string{}
	}

	req, err := http.NewRequestWithContext(ctx, "GET", o.baseURL+"/api/tags", nil)
	if err != nil {
		return []string{}
	}

	resp, err := o.httpClient.Do(req)
	if err != nil {
		return []string{}
	}
	defer resp.Body.Close()

	var listResp OllamaListResponse
	if err := json.NewDecoder(resp.Body).Decode(&listResp); err != nil {
		return []string{}
	}

	models := make([]string, len(listResp.Models))
	for i, model := range listResp.Models {
		models[i] = model.Name
	}

	return models
}

func (o *OllamaProvider) GenerateResponse(ctx context.Context, req *ports.LLMRequest) (*ports.LLMResponse, error) {
	ollamaReq := OllamaRequest{
		Model:  req.Model,
		Prompt: req.Prompt,
		Stream: false,
	}

	jsonData, err := json.Marshal(ollamaReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", o.baseURL+"/api/generate", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := o.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("ollama API error %d: %s", resp.StatusCode, string(body))
	}

	var ollamaResp OllamaResponse
	if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &ports.LLMResponse{
		Content:      ollamaResp.Response,
		TokensUsed:   len(strings.Fields(ollamaResp.Response)), // Rough approximation
		CostEstimate: 0.0,                                      // Ollama is free
		Model:        ollamaResp.Model,
		Provider:     "ollama",
	}, nil
}

func (o *OllamaProvider) EstimateCost(ctx context.Context, req *ports.LLMRequest) (float64, error) {
	return 0.0, nil // Ollama is free
}

func (o *OllamaProvider) SetBaseURL(baseURL string) {
	if baseURL != "" {
		o.baseURL = strings.TrimSuffix(baseURL, "/")
	}
}

func (o *OllamaProvider) GetBaseURL() string {
	return o.baseURL
}

func (o *OllamaProvider) ValidateURL(baseURL string) error {
	if baseURL == "" {
		return fmt.Errorf("base URL cannot be empty")
	}

	parsed, err := url.Parse(baseURL)
	if err != nil {
		return fmt.Errorf("invalid URL format: %w", err)
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("URL must use http or https scheme")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tempProvider := NewOllamaProvider(baseURL)
	if err := tempProvider.IsAvailable(ctx); err != nil {
		return fmt.Errorf("unable to connect to Ollama at %s: %w", baseURL, err)
	}

	return nil
}

func (o *OllamaProvider) SetAPIKey(apiKey string) {
	// Ollama doesn't use API keys, but we need this for the interface
}

func (o *OllamaProvider) GetAPIKey() string {
	// Ollama doesn't use API keys
	return ""
}
