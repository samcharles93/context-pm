package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/samcharles93/context-pm/internal/adapters/database/postgres"
	"github.com/samcharles93/context-pm/internal/adapters/llm"
	"github.com/samcharles93/context-pm/internal/api/handlers"
	"github.com/samcharles93/context-pm/internal/api/middleware"
	"github.com/samcharles93/context-pm/internal/config"
	"github.com/samcharles93/context-pm/internal/core/services"
	"github.com/samcharles93/context-pm/internal/logger"
)

type Router struct {
	config *config.Config
	db     *sql.DB
	logger *logger.Logger
	mux    *http.ServeMux

	// Handler instances
	projectHandler  *handlers.ProjectHandler
	storyHandler    *handlers.StoryHandler
	llmHandler      *handlers.LLMHandler
	analysisHandler *handlers.AnalysisHandler
	settingsHandler *handlers.SettingsHandler
}

func NewRouter(cfg *config.Config, db *sql.DB, logger *logger.Logger) *Router {
	// Initialize LLM client with providers
	llmClient := llm.NewClient()

	// Register Ollama provider
	ollamaProvider := llm.NewOllamaProvider("http://localhost:11434")
	llmClient.RegisterProvider(ollamaProvider)

	// Register Gemini provider (will be configured with API key later)
	geminiProvider, err := llm.NewGeminiProvider("")
	if err == nil {
		llmClient.RegisterProvider(geminiProvider)
	}

	// Register OpenRouter provider (will be configured with API key later)
	openrouterProvider := llm.NewOpenRouterProvider("")
	llmClient.RegisterProvider(openrouterProvider)

	// Initialize repositories
	projectRepo := postgres.NewProjectRepo(db)
	storyRepo := postgres.NewStoryRepo(db)
	vectorRepo := postgres.NewVectorRepo(db)

	// Initialize services
	projectSvc := services.NewProjectService(projectRepo)
	storySvc := services.NewStoryService(storyRepo)
	_ = vectorRepo // reserved for vectorSvc wiring in future usage
	vectorSvc := services.NewVectorService(vectorRepo)
	_ = vectorSvc

	r := &Router{
		config: cfg,
		db:     db,
		logger: logger,
		mux:    http.NewServeMux(),

		projectHandler:  handlers.NewProjectHandler(cfg, projectSvc, logger),
		storyHandler:    handlers.NewStoryHandler(cfg, storySvc, logger),
		llmHandler:      handlers.NewLLMHandler(cfg, db, logger),
		analysisHandler: handlers.NewAnalysisHandler(cfg, db, logger),
		settingsHandler: handlers.NewSettingsHandler(cfg, db, logger, llmClient),
	}

	r.setupRoutes()
	return r
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	// Apply middleware chain
	loggingMiddleware := middleware.LoggingMiddleware(r.logger)
	handler := r.corsMiddleware(
		loggingMiddleware(
			r.jsonMiddleware(r.mux),
		),
	)

	handler.ServeHTTP(w, req)
}

func (r *Router) setupRoutes() {
	// Health check
	r.mux.HandleFunc("GET /health", r.handleHealth)

	// Project routes
	r.mux.HandleFunc("GET /api/v1/projects", r.projectHandler.GetProjects)
	r.mux.HandleFunc("POST /api/v1/projects", r.projectHandler.CreateProject)
	r.mux.HandleFunc("GET /api/v1/projects/{id}", r.projectHandler.GetProject)
	r.mux.HandleFunc("PUT /api/v1/projects/{id}", r.projectHandler.UpdateProject)
	r.mux.HandleFunc("DELETE /api/v1/projects/{id}", r.projectHandler.DeleteProject)

	// Project scanning
	r.mux.HandleFunc("POST /api/v1/projects/{id}/scan", r.projectHandler.ScanProject)
	r.mux.HandleFunc("GET /api/v1/projects/{id}/scan/status", r.projectHandler.GetScanStatus)

	// Story routes
	r.mux.HandleFunc("GET /api/v1/projects/{projectId}/stories", r.storyHandler.GetStories)
	r.mux.HandleFunc("POST /api/v1/projects/{projectId}/stories", r.storyHandler.CreateStory)
	r.mux.HandleFunc("GET /api/v1/projects/{projectId}/stories/{id}", r.storyHandler.GetStory)
	r.mux.HandleFunc("PUT /api/v1/projects/{projectId}/stories/{id}", r.storyHandler.UpdateStory)
	r.mux.HandleFunc("DELETE /api/v1/projects/{projectId}/stories/{id}", r.storyHandler.DeleteStory)

	// Story relationships
	r.mux.HandleFunc("GET /api/v1/projects/{projectId}/stories/{id}/relationships", r.storyHandler.GetStoryRelationships)
	r.mux.HandleFunc("POST /api/v1/projects/{projectId}/stories/{id}/relationships", r.storyHandler.CreateStoryRelationship)

	// Work sessions
	r.mux.HandleFunc("GET /api/v1/projects/{projectId}/sessions", r.storyHandler.GetWorkSessions)
	r.mux.HandleFunc("POST /api/v1/projects/{projectId}/sessions", r.storyHandler.CreateWorkSession)
	r.mux.HandleFunc("PUT /api/v1/projects/{projectId}/sessions/{id}/end", r.storyHandler.EndWorkSession)

	// LLM integration routes
	r.mux.HandleFunc("POST /api/v1/projects/{projectId}/generate-stories", r.llmHandler.GenerateStories)
	r.mux.HandleFunc("POST /api/v1/projects/{projectId}/stories/from-markdown", r.storyHandler.CreateStoriesFromMarkdown)
	r.mux.HandleFunc("POST /api/v1/projects/{projectId}/analyze-context", r.llmHandler.AnalyzeCodeContext)
	r.mux.HandleFunc("POST /api/v1/projects/{projectId}/stories/{storyId}/estimate", r.llmHandler.EstimateEffort)
	r.mux.HandleFunc("POST /api/v1/projects/{projectId}/detect-relationships", r.llmHandler.DetectRelationships)
	r.mux.HandleFunc("GET /api/v1/projects/{projectId}/llm/history", r.llmHandler.GetInteractionHistory)
	r.mux.HandleFunc("PUT /api/v1/projects/{projectId}/llm/settings", r.llmHandler.UpdateLLMSettings)

	// Code analysis routes
	r.mux.HandleFunc("GET /api/v1/projects/{projectId}/files", r.projectHandler.GetProjectFiles)
	r.mux.HandleFunc("GET /api/v1/projects/{projectId}/files/context", r.analysisHandler.GetFileContext)
	r.mux.HandleFunc("GET /api/v1/projects/{projectId}/analysis/dependencies", r.analysisHandler.GetDependencyGraph)
	r.mux.HandleFunc("GET /api/v1/projects/{projectId}/analysis/complexity", r.analysisHandler.AnalyseComplexity)
	r.mux.HandleFunc("GET /api/v1/projects/{projectId}/analysis/patterns", r.analysisHandler.DetectPatterns)
	r.mux.HandleFunc("GET /api/v1/projects/{projectId}/analysis/git", r.analysisHandler.GetGitAnalysis)
	r.mux.HandleFunc("GET /api/v1/projects/{projectId}/analysis/hotspots", r.analysisHandler.GetHotspots)

	// File watcher routes
	r.mux.HandleFunc("POST /api/v1/projects/{projectId}/watcher/start", r.analysisHandler.StartFileWatcher)
	r.mux.HandleFunc("POST /api/v1/projects/{projectId}/watcher/stop", r.analysisHandler.StopFileWatcher)
	r.mux.HandleFunc("GET /api/v1/projects/{projectId}/watcher/status", r.analysisHandler.GetWatcherStatus)

	// Settings routes
	r.mux.HandleFunc("GET /api/v1/settings", r.settingsHandler.GetSettings)
	r.mux.HandleFunc("PUT /api/v1/settings", r.settingsHandler.UpdateSettings)
	r.mux.HandleFunc("GET /api/v1/settings/providers", r.settingsHandler.GetProviders)
	r.mux.HandleFunc("GET /api/v1/settings/providers/{provider}/test", r.settingsHandler.TestProvider)

	// WebSocket for real-time updates
	r.mux.HandleFunc("/ws", r.handleWebSocket)

	// Catch-all for SPA routing (serve frontend)
	r.mux.HandleFunc("/", r.handleSPA)
}

// Health check handler
func (r *Router) handleHealth(w http.ResponseWriter, req *http.Request) {
	writeSuccess(w, map[string]interface{}{
		"status":   "healthy",
		"service":  "context-pm",
		"version":  "0.1.0",
		"database": "connected", // TODO: Add actual DB health check
	})
}

// WebSocket handler
func (r *Router) handleWebSocket(w http.ResponseWriter, req *http.Request) {
	// TODO: Implement WebSocket for real-time updates
	writeError(w, http.StatusNotImplemented, "WebSocket support not yet implemented")
}

// SPA handler for serving the frontend
func (r *Router) handleSPA(w http.ResponseWriter, req *http.Request) {
	// In development, proxy to Vite dev server or serve static files in production
	// For now, just return a simple message
	if strings.HasPrefix(req.URL.Path, "/api/") {
		writeError(w, http.StatusNotFound, "API endpoint not found")
		return
	}

	// TODO: Serve the SvelteKit frontend
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`
<!DOCTYPE html>
<html>
<head>
    <title>Context PM</title>
</head>
<body>
    <h1>Context PM</h1>
    <p>Frontend coming soon...</p>
    <p>API is running at <a href="/health">/health</a></p>
</body>
</html>`))
}

// Response helpers
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Message string      `json:"message,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"success":false,"error":"Failed to encode response"}`))
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, APIResponse{
		Success: false,
		Error:   message,
	})
}

func writeSuccess(w http.ResponseWriter, data interface{}) {
	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data:    data,
	})
}
