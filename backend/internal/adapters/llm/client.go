package llm

import (
	"context"
	"fmt"

	"github.com/samcharles93/context-pm/internal/core/ports"
)

type Client struct {
	providers map[string]ports.LLMProvider
}

func NewClient() *Client {
	return &Client{
		providers: make(map[string]ports.LLMProvider),
	}
}

func (c *Client) RegisterProvider(provider ports.LLMProvider) {
	c.providers[provider.Name()] = provider
}

func (c *Client) GetProvider(name string) (ports.LLMProvider, error) {
	provider, exists := c.providers[name]
	if !exists {
		return nil, fmt.Errorf("provider %s not found", name)
	}
	return provider, nil
}

func (c *Client) GetAvailableProviders() []string {
	ctx := context.Background()
	var available []string
	
	for name, provider := range c.providers {
		if provider.IsAvailable(ctx) {
			available = append(available, name)
		}
	}
	
	return available
}

func (c *Client) ListAllProviders() []string {
	var names []string
	for name := range c.providers {
		names = append(names, name)
	}
	return names
}

func (c *Client) UpdateProviderSettings(providerSettings map[string]string, ollamaBaseURL *string) error {
	// Update API keys for each provider
	for providerName, apiKey := range providerSettings {
		provider, exists := c.providers[providerName]
		if !exists {
			continue
		}

		switch p := provider.(type) {
		case *OpenAIProvider:
			p.SetAPIKey(apiKey)
		case *AnthropicProvider:
			p.SetAPIKey(apiKey)
		case *GeminiProvider:
			p.SetAPIKey(apiKey)
		case *OpenRouterProvider:
			p.SetAPIKey(apiKey)
		}
	}

	// Update Ollama base URL if provided
	if ollamaBaseURL != nil {
		if provider, exists := c.providers["ollama"]; exists {
			if ollama, ok := provider.(*OllamaProvider); ok {
				ollama.SetBaseURL(*ollamaBaseURL)
			}
		}
	}

	return nil
}
