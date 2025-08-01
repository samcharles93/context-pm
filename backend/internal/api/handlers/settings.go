package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/samcharles93/context-pm/internal/adapters/llm"
	"github.com/samcharles93/context-pm/internal/config"
	"github.com/samcharles93/context-pm/internal/core/domain"
	"github.com/samcharles93/context-pm/internal/logger"
)

type SettingsHandler struct {
	config    *config.Config
	db        *sql.DB
	logger    *logger.Logger
	llmClient *llm.Client
}

type UpdateSettingsRequest struct {
	LLMProviders    map[string]string `json:"llm_providers"`
	DefaultProvider string            `json:"default_provider"`
	DefaultModel    string            `json:"default_model"`
	OllamaBaseURL   *string           `json:"ollama_base_url"`
}

type ProviderInfo struct {
	Name            string   `json:"name"`
	IsAvailable     bool     `json:"is_available"`
	SupportedModels []string `json:"supported_models,omitempty"`
	RequiresAPIKey  bool     `json:"requires_api_key"`
	ConfigFields    []string `json:"config_fields,omitempty"`
}

func NewSettingsHandler(cfg *config.Config, db *sql.DB, logger *logger.Logger, llmClient *llm.Client) *SettingsHandler {
	return &SettingsHandler{
		config:    cfg,
		db:        db,
		logger:    logger,
		llmClient: llmClient,
	}
}

func (h *SettingsHandler) GetSettings(w http.ResponseWriter, req *http.Request) {
	query := `
		SELECT id, llm_providers, default_provider, default_model, ollama_base_url, created_at, updated_at
		FROM user_settings 
		LIMIT 1
	`

	var settings domain.UserSettings
	var llmProvidersJSON string

	err := h.db.QueryRow(query).Scan(
		&settings.ID,
		&llmProvidersJSON,
		&settings.DefaultProvider,
		&settings.DefaultModel,
		&settings.OllamaBaseURL,
		&settings.CreatedAt,
		&settings.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			writeError(w, http.StatusNotFound, "Settings not found")
			return
		}
		h.logger.Error("Failed to fetch settings", map[string]any{"error": err.Error()})
		writeError(w, http.StatusInternalServerError, "Failed to fetch settings")
		return
	}

	// Parse JSON providers
	if err := json.Unmarshal([]byte(llmProvidersJSON), &settings.LLMProviders); err != nil {
		h.logger.Error("Failed to parse LLM providers JSON", map[string]any{"error": err.Error()})
		settings.LLMProviders = make(map[string]string)
	}

	writeSuccess(w, settings)
}

func (h *SettingsHandler) UpdateSettings(w http.ResponseWriter, req *http.Request) {
	var updateReq UpdateSettingsRequest
	if err := json.NewDecoder(req.Body).Decode(&updateReq); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate provider exists
	if updateReq.DefaultProvider != "" {
		providers := h.llmClient.ListAllProviders()
		found := false
		for _, p := range providers {
			if p == updateReq.DefaultProvider {
				found = true
				break
			}
		}
		if !found {
			writeError(w, http.StatusBadRequest, "Invalid provider: "+updateReq.DefaultProvider)
			return
		}
	}

	// Validate Ollama URL if provided
	if updateReq.OllamaBaseURL != nil && *updateReq.OllamaBaseURL != "" {
		ollamaProvider, err := h.llmClient.GetProvider("ollama")
		if err == nil {
			if ollama, ok := ollamaProvider.(*llm.OllamaProvider); ok {
				if err := ollama.ValidateURL(*updateReq.OllamaBaseURL); err != nil {
					writeError(w, http.StatusBadRequest, "Invalid Ollama URL: "+err.Error())
					return
				}
			}
		}
	}

	providersJSON, err := json.Marshal(updateReq.LLMProviders)
	if err != nil {
		h.logger.Error("Failed to marshal LLM providers", map[string]any{"error": err.Error()})
		writeError(w, http.StatusInternalServerError, "Failed to process settings")
		return
	}

	query := `
		UPDATE user_settings SET 
			llm_providers = $1,
			default_provider = $2,
			default_model = $3,
			ollama_base_url = $4,
			updated_at = NOW()
		WHERE true
		RETURNING id, llm_providers, default_provider, default_model, ollama_base_url, created_at, updated_at
	`

	var settings domain.UserSettings
	var llmProvidersJSON string

	err = h.db.QueryRow(query,
		string(providersJSON),
		updateReq.DefaultProvider,
		updateReq.DefaultModel,
		updateReq.OllamaBaseURL,
	).Scan(
		&settings.ID,
		&llmProvidersJSON,
		&settings.DefaultProvider,
		&settings.DefaultModel,
		&settings.OllamaBaseURL,
		&settings.CreatedAt,
		&settings.UpdatedAt,
	)

	if err != nil {
		h.logger.Error("Failed to update settings", map[string]any{"error": err.Error()})
		writeError(w, http.StatusInternalServerError, "Failed to update settings")
		return
	}

	// Parse JSON providers
	if err := json.Unmarshal([]byte(llmProvidersJSON), &settings.LLMProviders); err != nil {
		h.logger.Error("Failed to parse LLM providers JSON", map[string]any{"error": err.Error()})
		settings.LLMProviders = make(map[string]string)
	}

	// Update provider settings in the LLM client
	if err := h.llmClient.UpdateProviderSettings(updateReq.LLMProviders, updateReq.OllamaBaseURL); err != nil {
		h.logger.Error("Failed to update provider settings", map[string]any{"error": err.Error()})
		writeError(w, http.StatusInternalServerError, "Failed to update provider settings")
		return
	}

	writeSuccess(w, settings)
}

func (h *SettingsHandler) GetProviders(w http.ResponseWriter, req *http.Request) {
	var providers []ProviderInfo

	// Get all registered providers
	allProviders := h.llmClient.ListAllProviders()

	for _, providerName := range allProviders {
		provider, err := h.llmClient.GetProvider(providerName)
		if err != nil {
			continue
		}

		if err := provider.IsAvailable(req.Context()); err != nil {
			// Skip unavailable providers
			continue
		}

		isAvailable := true

		info := ProviderInfo{
			Name:           providerName,
			IsAvailable:    isAvailable,
			RequiresAPIKey: providerName != "ollama",
		}

		if info.IsAvailable {
			info.SupportedModels = provider.SupportedModels()
		}

		// Add configuration fields for each provider
		switch providerName {
		case "ollama":
			info.ConfigFields = []string{"base_url"}
		case "openai":
			info.ConfigFields = []string{"api_key"}
		case "anthropic":
			info.ConfigFields = []string{"api_key"}
		case "gemini":
			info.ConfigFields = []string{"api_key"}
		case "openrouter":
			info.ConfigFields = []string{"api_key"}
		}

		providers = append(providers, info)
	}

	writeSuccess(w, providers)
}

func (h *SettingsHandler) TestProvider(w http.ResponseWriter, req *http.Request) {
	providerName := req.PathValue("provider")
	if providerName == "" {
		writeError(w, http.StatusBadRequest, "Provider name required")
		return
	}

	provider, err := h.llmClient.GetProvider(providerName)
	if err != nil {
		writeError(w, http.StatusNotFound, "Provider not found: "+providerName)
		return
	}

	var isAvailable bool
	if err := provider.IsAvailable(req.Context()); err != nil {
		isAvailable = false
	} else {
		isAvailable = true
	}

	models := provider.SupportedModels()

	response := map[string]interface{}{
		"provider":  providerName,
		"available": isAvailable,
		"models":    models,
	}

	writeSuccess(w, response)
}
