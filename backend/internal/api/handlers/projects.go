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

type ProjectHandler struct {
	config  *config.Config
	logger  *logger.Logger
	service services.ProjectService
}

func NewProjectHandler(cfg *config.Config, svc services.ProjectService, logger *logger.Logger) *ProjectHandler {
	return &ProjectHandler{
		config:  cfg,
		service: svc,
		logger:  logger,
	}
}

func (h *ProjectHandler) GetProjects(w http.ResponseWriter, req *http.Request) {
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
	projects, err := h.service.List(req.Context(), limit, offset)
	if err != nil {
		h.logger.Error("GetProjects failed", map[string]any{"error": err.Error()})
		writeError(w, http.StatusInternalServerError, "Failed to fetch projects")
		return
	}
	writeSuccess(w, projects)
}

func (h *ProjectHandler) CreateProject(w http.ResponseWriter, req *http.Request) {
	var payload struct {
		Name        string  `json:"name"`
		Description *string `json:"description"`
		RootPath    string  `json:"root_path"`
		GitRepoURL  *string `json:"git_repo_url"`
	}
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	p := &domain.Project{
		Name:        payload.Name,
		Description: payload.Description,
		RootPath:    payload.RootPath,
		GitRepoURL:  payload.GitRepoURL,
	}
	out, err := h.service.Create(req.Context(), p)
	if err != nil {
		h.logger.Error("CreateProject failed", map[string]any{"error": err.Error()})
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeSuccess(w, out)
}

func (h *ProjectHandler) GetProject(w http.ResponseWriter, req *http.Request) {
	idStr := req.PathValue("id")
	if idStr == "" {
		writeError(w, http.StatusBadRequest, "Project ID required")
		return
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid project ID")
		return
	}
	p, err := h.service.GetByID(req.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "Project not found")
		return
	}
	writeSuccess(w, p)
}

func (h *ProjectHandler) UpdateProject(w http.ResponseWriter, req *http.Request) {
	id := req.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "Project ID required")
		return
	}

	// TODO: Implement project update
	writeError(w, http.StatusNotImplemented, "Project update not yet implemented")
}

func (h *ProjectHandler) DeleteProject(w http.ResponseWriter, req *http.Request) {
	id := req.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "Project ID required")
		return
	}

	// TODO: Implement project deletion
	writeError(w, http.StatusNotImplemented, "Project deletion not yet implemented")
}

func (h *ProjectHandler) ScanProject(w http.ResponseWriter, req *http.Request) {
	id := req.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "Project ID required")
		return
	}

	// TODO: Implement project scanning
	writeError(w, http.StatusNotImplemented, "Project scanning not yet implemented")
}

func (h *ProjectHandler) GetScanStatus(w http.ResponseWriter, req *http.Request) {
	id := req.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "Project ID required")
		return
	}

	// TODO: Implement scan status check
	writeSuccess(w, map[string]interface{}{
		"status":   "idle",
		"progress": 0,
	})
}

func (h *ProjectHandler) GetProjectFiles(w http.ResponseWriter, req *http.Request) {
	projectId := req.PathValue("projectId")
	if projectId == "" {
		writeError(w, http.StatusBadRequest, "Project ID required")
		return
	}

	// TODO: Implement file listing
	writeSuccess(w, []interface{}{})
}
