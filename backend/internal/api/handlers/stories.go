package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/samcharles93/context-pm/internal/config"
	"github.com/samcharles93/context-pm/internal/core/domain"
	"github.com/samcharles93/context-pm/internal/core/services"
	"github.com/samcharles93/context-pm/internal/logger"
)

type StoryHandler struct {
	config  *config.Config
	logger  *logger.Logger
	service services.StoryService
}

func NewStoryHandler(cfg *config.Config, svc services.StoryService, logger *logger.Logger) *StoryHandler {
	return &StoryHandler{
		config:  cfg,
		service: svc,
		logger:  logger,
	}
}

func (h *StoryHandler) GetStories(w http.ResponseWriter, req *http.Request) {
	projectId := req.PathValue("projectId")
	if projectId == "" {
		writeError(w, http.StatusBadRequest, "Project ID required")
		return
	}
	pid, err := uuid.Parse(projectId)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid project ID")
		return
	}
	limit := 100
	offset := 0
	if v := req.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = n
		}
	}
	if v := req.URL.Query().Get("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			offset = n
		}
	}
	stories, err := h.service.ListByProject(req.Context(), pid, limit, offset)
	if err != nil {
		h.logger.Error("GetStories failed", map[string]any{"error": err.Error()})
		writeError(w, http.StatusInternalServerError, "Failed to fetch stories")
		return
	}
	writeSuccess(w, stories)
}

func (h *StoryHandler) CreateStory(w http.ResponseWriter, req *http.Request) {
	projectId := req.PathValue("projectId")
	if projectId == "" {
		writeError(w, http.StatusBadRequest, "Project ID required")
		return
	}
	pid, err := uuid.Parse(projectId)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid project ID")
		return
	}
	var payload struct {
		Title       string   `json:"title"`
		Description *string  `json:"description"`
		StoryType   string   `json:"story_type"`
		Priority    string   `json:"priority"`
		Tags        []string `json:"tags"`
	}
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	st := &domain.Story{
		ProjectID:   pid,
		Title:       payload.Title,
		Description: payload.Description,
		Tags:        payload.Tags,
	}
	if payload.StoryType != "" {
		st.StoryType = domain.StoryType(payload.StoryType)
	}
	if payload.Priority != "" {
		st.Priority = domain.StoryPriority(payload.Priority)
	}
	created, err := h.service.Create(req.Context(), st)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeSuccess(w, created)
}

func (h *StoryHandler) GetStory(w http.ResponseWriter, req *http.Request) {
	projectId := req.PathValue("projectId")
	id := req.PathValue("id")

	if projectId == "" || id == "" {
		writeError(w, http.StatusBadRequest, "Project ID and Story ID required")
		return
	}

	// TODO: Implement story retrieval by ID
	writeError(w, http.StatusNotImplemented, "Story retrieval not yet implemented")
}

func (h *StoryHandler) UpdateStory(w http.ResponseWriter, req *http.Request) {
	idStr := req.PathValue("id")
	if idStr == "" {
		writeError(w, http.StatusBadRequest, "Story ID required")
		return
	}
	sid, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid story ID")
		return
	}
	var payload map[string]any
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	st := &domain.Story{ID: sid}
	if v, ok := payload["title"].(string); ok {
		st.Title = v
	}
	if v, ok := payload["description"].(string); ok {
		st.Description = &v
	}
	if v, ok := payload["story_type"].(string); ok {
		st.StoryType = domain.StoryType(v)
	}
	if v, ok := payload["priority"].(string); ok {
		st.Priority = domain.StoryPriority(v)
	}
	if v, ok := payload["status"].(string); ok {
		st.Status = domain.StoryStatus(v)
	}
	if v, ok := payload["tags"].([]any); ok {
		tags := make([]string, 0, len(v))
		for _, t := range v {
			if s, ok := t.(string); ok {
				tags = append(tags, s)
			}
		}
		st.Tags = tags
	}
	out, err := h.service.Update(req.Context(), st)
	if err != nil {
		writeError(w, http.StatusNotFound, "Story not found")
		return
	}
	writeSuccess(w, out)
}

func (h *StoryHandler) DeleteStory(w http.ResponseWriter, req *http.Request) {
	projectId := req.PathValue("projectId")
	id := req.PathValue("id")

	if projectId == "" || id == "" {
		writeError(w, http.StatusBadRequest, "Project ID and Story ID required")
		return
	}

	// TODO: Implement story deletion
	writeError(w, http.StatusNotImplemented, "Story deletion not yet implemented")
}

func (h *StoryHandler) GetStoryRelationships(w http.ResponseWriter, req *http.Request) {
	projectId := req.PathValue("projectId")
	id := req.PathValue("id")

	if projectId == "" || id == "" {
		writeError(w, http.StatusBadRequest, "Project ID and Story ID required")
		return
	}

	// TODO: Implement relationship retrieval
	writeSuccess(w, []interface{}{})
}

func (h *StoryHandler) CreateStoryRelationship(w http.ResponseWriter, req *http.Request) {
	projectId := req.PathValue("projectId")
	id := req.PathValue("id")

	if projectId == "" || id == "" {
		writeError(w, http.StatusBadRequest, "Project ID and Story ID required")
		return
	}

	// TODO: Implement relationship creation
	writeError(w, http.StatusNotImplemented, "Relationship creation not yet implemented")
}

func (h *StoryHandler) CreateStoriesFromMarkdown(w http.ResponseWriter, req *http.Request) {
	projectId := req.PathValue("projectId")
	if projectId == "" {
		writeError(w, http.StatusBadRequest, "Project ID required")
		return
	}

	// TODO: Implement markdown story creation
	writeError(w, http.StatusNotImplemented, "Markdown story creation not yet implemented")
}

// Work session handlers
func (h *StoryHandler) GetWorkSessions(w http.ResponseWriter, req *http.Request) {
	projectId := req.PathValue("projectId")
	if projectId == "" {
		writeError(w, http.StatusBadRequest, "Project ID required")
		return
	}

	// TODO: Implement work session retrieval
	writeSuccess(w, []interface{}{})
}

func (h *StoryHandler) CreateWorkSession(w http.ResponseWriter, req *http.Request) {
	projectId := req.PathValue("projectId")
	if projectId == "" {
		writeError(w, http.StatusBadRequest, "Project ID required")
		return
	}

	// TODO: Implement work session creation
	writeError(w, http.StatusNotImplemented, "Work session creation not yet implemented")
}

func (h *StoryHandler) EndWorkSession(w http.ResponseWriter, req *http.Request) {
	projectId := req.PathValue("projectId")
	id := req.PathValue("id")

	if projectId == "" || id == "" {
		writeError(w, http.StatusBadRequest, "Project ID and Session ID required")
		return
	}

	// TODO: Implement work session ending
	writeError(w, http.StatusNotImplemented, "Work session ending not yet implemented")
}
