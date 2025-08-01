package llm

import (
	"context"
	"fmt"
	"log"
	"sort"
	"strings"

	"github.com/samcharles93/context-pm/internal/core/ports"
	"google.golang.org/genai"
)

// PriceTier defines a pricing tier based on token count.
type PriceTier struct {
	UpToTokens int
	Price      float64
}

// ModelPricing holds the parsed pricing information for a single model.
type ModelPricing struct {
	ID                          string
	DisplayName                 string
	InputPricePerMillionTokens  []PriceTier
	OutputPricePerMillionTokens []PriceTier
}

// staticPricingData holds the hardcoded pricing for Gemini models.
var staticPricingData = map[string]ModelPricing{
	"gemini-2.5-pro": {
		ID:          "gemini-2.5-pro",
		DisplayName: "Gemini 2.5 Pro",
		InputPricePerMillionTokens: []PriceTier{
			{UpToTokens: 200000, Price: 1.25},
			{UpToTokens: 0, Price: 2.50},
		},
		OutputPricePerMillionTokens: []PriceTier{
			{UpToTokens: 200000, Price: 10.00},
			{UpToTokens: 0, Price: 15.00},
		},
	},
	"gemini-2.5-flash": {
		ID:                          "gemini-2.5-flash",
		DisplayName:                 "Gemini 2.5 Flash",
		InputPricePerMillionTokens:  []PriceTier{{UpToTokens: 0, Price: 0.30}},
		OutputPricePerMillionTokens: []PriceTier{{UpToTokens: 0, Price: 2.50}},
	},
	"gemini-2.5-flash-lite": {
		ID:                          "gemini-2.5-flash-lite",
		DisplayName:                 "Gemini 2.5 Flash Lite",
		InputPricePerMillionTokens:  []PriceTier{{UpToTokens: 0, Price: 0.10}},
		OutputPricePerMillionTokens: []PriceTier{{UpToTokens: 0, Price: 0.40}},
	},
	"gemma-3n-e4b-it": {
		ID:                          "gemma-3n-e4b-it",
		DisplayName:                 "Gemma 3N E4B",
		InputPricePerMillionTokens:  []PriceTier{{UpToTokens: 0, Price: 0.00}},
		OutputPricePerMillionTokens: []PriceTier{{UpToTokens: 0, Price: 0.00}},
	},
}

// GeminiProvider interacts with the Google Gemini API using the official Go SDK.
type GeminiProvider struct {
	client      *genai.Client
	apiKey      string
	pricingInfo map[string]ModelPricing
}

// NewGeminiProvider creates a new instance of the Gemini provider.
func NewGeminiProvider(apiKey string) (*GeminiProvider, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("Gemini API key is required")
	}
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{APIKey: apiKey})
	if err != nil {
		return nil, fmt.Errorf("failed to create Gemini client: %w", err)
	}
	return &GeminiProvider{
		client:      client,
		apiKey:      apiKey,
		pricingInfo: staticPricingData,
	}, nil
}

func (g *GeminiProvider) Name() string {
	return "gemini"
}

func (g *GeminiProvider) IsAvailable(ctx context.Context) error {
	// A simple check is to try getting a well-known model.
	if _, err := g.client.Models.Get(ctx, "gemini-pro", nil); err != nil {
		return fmt.Errorf("gemini not available: %w", err)
	}
	return nil
}

// SupportedModels returns a list of model IDs that support content generation.
func (g *GeminiProvider) SupportedModels() []string {
	ctx := context.Background()
	allModels := g.client.Models.All(ctx)
	var models []string
	for item, err := range allModels {
		if err != nil {
			log.Printf("Failed to list Gemini models: %v", err)
			return []string{}
		}
		for _, action := range item.SupportedActions {
			if action == "generateContent" {
				name := strings.TrimPrefix(item.Name, "models/")
				models = append(models, name)
				break
			}
		}
	}
	sort.Strings(models)
	return models
}

// GenerateResponse generates content by creating a temporary chat session.
func (g *GeminiProvider) GenerateResponse(ctx context.Context, req *ports.LLMRequest) (*ports.LLMResponse, error) {
	chat, err := g.client.Chats.Create(ctx, req.Model, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("gemini: failed to create chat: %w", err)
	}
	resp, err := chat.SendMessage(ctx, genai.Part{Text: req.Prompt})
	if err != nil {
		return nil, fmt.Errorf("gemini: failed to send message: %w", err)
	}
	if len(resp.Candidates) == 0 || resp.Candidates[0].Content == nil {
		return nil, fmt.Errorf("no content returned from Gemini")
	}
	var responseText strings.Builder
	for _, part := range resp.Candidates[0].Content.Parts {
		responseText.WriteString(part.Text)
	}
	promptTokens := int(resp.UsageMetadata.PromptTokenCount)
	candidatesTokens := int(resp.UsageMetadata.CandidatesTokenCount)
	totalTokens := int(resp.UsageMetadata.TotalTokenCount)
	cost, err := g.calculateCost(req.Model, promptTokens, candidatesTokens)
	if err != nil {
		log.Printf("Warning: could not calculate cost for model %s: %v", req.Model, err)
	}
	return &ports.LLMResponse{
		Content:      responseText.String(),
		TokensUsed:   totalTokens,
		CostEstimate: cost,
		Model:        req.Model,
		Provider:     g.Name(),
	}, nil
}

func (g *GeminiProvider) EstimateCost(ctx context.Context, req *ports.LLMRequest) (float64, error) {
	content := &genai.Content{
		Parts: []*genai.Part{
			{Text: req.Prompt},
		},
	}

	count, err := g.client.Models.CountTokens(ctx, req.Model, []*genai.Content{content}, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to count tokens for cost estimation: %w", err)
	}

	// For an estimate, we only have the input tokens. We assume zero output tokens.
	return g.calculateCost(req.Model, int(count.TotalTokens), 0)
}

// calculateCost computes the total cost based on token counts and static pricing data.
func (g *GeminiProvider) calculateCost(model string, inputTokens, outputTokens int) (float64, error) {
	pricing, exists := g.pricingInfo[model]
	if !exists {
		baseModel := model
		if idx := strings.LastIndex(model, "-"); idx > 0 {
			baseModel = model[:idx]
		}
		pricing, exists = g.pricingInfo[baseModel]
		if !exists {
			return 0, fmt.Errorf("pricing information not found for model: %s", model)
		}
	}
	promptTokenCount := inputTokens
	getPriceForTier := func(tiers []PriceTier, tokenCount int) float64 {
		sort.Slice(tiers, func(i, j int) bool {
			if tiers[i].UpToTokens == 0 {
				return false
			}
			if tiers[j].UpToTokens == 0 {
				return true
			}
			return tiers[i].UpToTokens < tiers[j].UpToTokens
		})
		for _, tier := range tiers {
			if tier.UpToTokens == 0 || tokenCount <= tier.UpToTokens {
				return tier.Price
			}
		}
		return 0.0
	}
	inputRate := getPriceForTier(pricing.InputPricePerMillionTokens, promptTokenCount)
	outputRate := getPriceForTier(pricing.OutputPricePerMillionTokens, promptTokenCount)
	inputCost := (float64(inputTokens) / 1_000_000.0) * inputRate
	outputCost := (float64(outputTokens) / 1_000_000.0) * outputRate
	return inputCost + outputCost, nil
}

func (g *GeminiProvider) SetAPIKey(apiKey string) {
	if newProvider, err := NewGeminiProvider(apiKey); err == nil {
		g.client = newProvider.client
		g.apiKey = newProvider.apiKey
	}
}

func (g *GeminiProvider) GetAPIKey() string {
	return g.apiKey
}
