# Phase 1 Plan — Context PM

Goal
Deliver a functional MVP of the backend and foundational frontend integration focused on core CRUD, scanning, LLM generation, basic analysis, and operational middleware, aligned with user preferences:
- Auth: Minimal JWT-based authentication
- LLM Providers: Ollama and Gemini
- Analysis: Include git mining and simple hotspots (plus basic dependency/complexity)
- Dev setup: Frontend runs separately in development

Scope Overview
- Implement repository interfaces and Postgres repositories aligned to existing migrations
- Implement service layer and wire injection from main and handlers
- Implement JWT auth and CORS middleware
- Implement Project and Story handlers (CRUD, relationships, sessions)
- Implement LLM endpoints for story generation, effort estimation, code context, relationship detection (Ollama + Gemini)
- Implement analysis endpoints for file context, dependency graph, complexity basics, git mining, hotspots
- Implement WS hub for basic broadcast (scan progress, story updates)
- Docs and tests scaffolding; cleanup of legacy schema

Architecture Reference
- Router and middleware: [backend/internal/api/routes.go](backend/internal/api/routes.go:1)
- Domain models: [backend/internal/core/domain/project.go](backend/internal/core/domain/project.go:1), [backend/internal/core/domain/story.go](backend/internal/core/domain/story.go:1), [backend/internal/core/domain/session.go](backend/internal/core/domain/session.go:1)
- Ports: [backend/internal/core/ports/llm.go](backend/internal/core/ports/llm.go:1), repositories/analyser placeholders
- LLM client/providers: [backend/internal/adapters/llm/client.go](backend/internal/adapters/llm/client.go:1), [backend/internal/adapters/llm/ollama.go](backend/internal/adapters/llm/ollama.go:1)
- DB/migrations: [backend/internal/adapters/database/postgres/migrate.go](backend/internal/adapters/database/postgres/migrate.go:1), [backend/internal/adapters/database/postgres/migrations/001_initial.sql](backend/internal/adapters/database/postgres/migrations/001_initial.sql:1), [002_vector_extension.sql](backend/internal/adapters/database/postgres/migrations/002_vector_extension.sql:1), [003_user_settings.sql](backend/internal/adapters/database/postgres/migrations/003_user_settings.sql:1)
- Configuration: [backend/internal/config/config.go](backend/internal/config/config.go:1)
- Logger: [backend/internal/logger/logger.go](backend/internal/logger/logger.go:1)
- Frontend API client: [frontend/src/lib/api/client.ts](frontend/src/lib/api/client.ts:1), [frontend/src/lib/api/projects.ts](frontend/src/lib/api/projects.ts:1), [frontend/src/lib/api/stories.ts](frontend/src/lib/api/stories.ts:1), [frontend/src/lib/api/settings.ts](frontend/src/lib/api/settings.ts:1)

Mermaid: High-level Flow
```mermaid
flowchart LR
  FE[Frontend] -- REST --> API[HTTP Handlers]
  FE -- WS --> HUB[WebSocket Hub]
  API --> MW[JWT + CORS]
  API --> SVC[Services]
  SVC --> REPO[Repositories]
  REPO --> DB[(Postgres + pgvector)]
  SVC --> LLM[LLM Client]
  LLM --> OLL[Ollama]
  LLM --> GEM[Gemini]
  SVC --> ANALYSE[Analyser + Git]
  ANALYSE --> DB
  HUB --> FE
```

Detailed Tasks

1) Repository Contracts and Implementations
- Define repository interfaces in ports:
  - File: [backend/internal/core/ports/repositories.go](backend/internal/core/ports/repositories.go:1)
  - Interfaces and representative methods:
    - ProjectRepository: Create, GetByID, GetByRootPath, List, Update, Delete
    - CodeSnapshotRepository: InsertBatch, ListByProject, ListByPaths, LatestByFile, CountByProject
    - StoryRepository: Create, Get, ListByProject, Update, Delete, SearchByTags
    - StoryRelationshipRepository: Create, ListForStory, Delete, Exists
    - WorkSessionRepository: Create, ListByProject, End, Get
    - ProjectSettingsRepository: Upsert, GetByProject
    - UserSettingsRepository: GetSingleton, UpdateSingleton
    - LLMInteractionRepository: LogInteraction, ListByProject
    - VectorRepository: UpsertProjectEmbedding, UpsertStoryEmbedding, FindSimilarStories
- Implement Postgres repositories
  - Files:
    - [backend/internal/adapters/database/postgres/project_repository.go](backend/internal/adapters/database/postgres/project_repository.go:1)
    - [backend/internal/adapters/database/postgres/story_repository.go](backend/internal/adapters/database/postgres/story_repository.go:1)
    - [backend/internal/adapters/database/postgres/vector_repository.go](backend/internal/adapters/database/postgres/vector_repository.go:1)
    - Add scanners/helpers in [backend/internal/adapters/database/postgres/connection.go](backend/internal/adapters/database/postgres/connection.go:1)
- Acceptance Criteria
  - CRUD implemented and exercised against a test DB
  - Unique constraints and FK errors handled with clear error types
  - Vector similarity query implemented using ivfflat and cosine ops

2) Services and Dependency Injection
- Implement services with constructors and interfaces where needed:
  - ProjectService: CRUD, ScanProject(root_path/git_repo_url), GetScanStatus
  - StoryService: CRUD, status transitions, tag updates
  - RelationshipService: create/list/delete with invariants
  - SessionService: create/get/end with duration calculation
  - VectorService: embedding upserts, similarity search (initially stubbed embedding, ready for real embedder later)
  - LLMService: provider selection, prompts, story generation, effort estimation, relationship detection, interaction logging
  - AnalysisService: file context, dependency graph, complexity basics, git mining, hotspots
- Wire in main and handlers
  - Update [backend/cmd/server/main.go](backend/cmd/server/main.go:60) to construct repositories/services and inject into handlers
  - Update handler constructors in:
    - [backend/internal/api/handlers/projects.go](backend/internal/api/handlers/projects.go:17)
    - [backend/internal/api/handlers/stories.go](backend/internal/api/handlers/stories.go:17)
    - [backend/internal/api/handlers/analysis.go](backend/internal/api/handlers/analysis.go:17)
    - [backend/internal/api/handlers/llm.go](backend/internal/api/handlers/llm.go:17)
    - [backend/internal/api/handlers/settings.go](backend/internal/api/handlers/settings.go:36) (adapt only if reading user settings through repo)
- Acceptance Criteria
  - Server boots with no TODOs in main
  - Handlers depend on services, not raw *sql.DB
  - Settings GET auto-creates default row if missing

3) Middleware: JWT and CORS
- CORS
  - Implement in [backend/internal/api/middleware/cors.go](backend/internal/api/middleware/cors.go:1)
  - Use config.AllowedOrigins, handle OPTIONS
- JWT
  - Implement in [backend/internal/api/middleware/auth.go](backend/internal/api/middleware/auth.go:1)
  - Validate Bearer JWT via HS256 secret from env (e.g., AUTH_JWT_SECRET)
  - Attach user claims in request context
  - Apply to mutating routes (POST/PUT/DELETE) in [backend/internal/api/routes.go](backend/internal/api/routes.go:76)
- Acceptance Criteria
  - Preflight requests succeed
  - Unauthorized mutating requests receive 401/403
  - GET endpoints remain accessible (unless otherwise required)

4) Handlers: Projects, Stories, Sessions, Relationships
- Projects: Implement all endpoints in [backend/internal/api/handlers/projects.go](backend/internal/api/handlers/projects.go:25)
  - GET /projects, POST /projects, GET/PUT/DELETE /projects/{id}
  - POST /projects/{id}/scan — trigger scan job; return 202
  - GET /projects/{id}/scan/status — return progress
  - GET /projects/{projectId}/files — list known files via code_snapshots
- Stories: Implement in [backend/internal/api/handlers/stories.go](backend/internal/api/handlers/stories.go:25)
  - CRUD for stories
  - Relationships: GET/POST stories/{id}/relationships (validate invariants; enforce uniqueness)
  - Markdown import: POST stories/from-markdown
  - Sessions: GET/POST /sessions, PUT /sessions/{id}/end
- Acceptance Criteria
  - Endpoints return ApiResponse envelope consistently (helpers in [backend/internal/api/routes.go](backend/internal/api/routes.go:185))
  - Validation errors return 400; not-found returns 404

5) LLM Endpoints: Ollama + Gemini
- Providers
  - Ensure Ollama provider as-is; implement Gemini provider [backend/internal/adapters/llm/gemini.go](backend/internal/adapters/llm/gemini.go:1) with API key from settings
  - Register providers through LLM client; use user_settings for default provider/model
- Endpoints in [backend/internal/api/handlers/llm.go](backend/internal/api/handlers/llm.go:25)
  - POST /generate-stories: aggregate snapshot context, prompt provider, persist stories, log llm_interactions
  - POST /stories/{storyId}/estimate: prompt effort estimation and persist
  - POST /detect-relationships: combine similarity + model confirmation; persist StoryRelationships
  - POST /analyze-context: summarize files/relationships for a given selection
- Acceptance Criteria
  - With valid keys and running Ollama, endpoints produce and persist results
  - llm_interactions populated with prompt_hash, tokens_used (approx) and provider/model

6) Analysis: File Context, Dependency Graph, Complexity, Git, Hotspots
- Implement adapters in [backend/internal/adapters/analyser/](backend/internal/adapters/analyser/)
  - Parsers by language (regex-based for imports/dependencies) in [parser/](backend/internal/adapters/analyser/parser/)
  - Git mining via CLI or library: commits, churn, recency
- Implement handlers in [backend/internal/api/handlers/analysis.go](backend/internal/api/handlers/analysis.go:25)
  - GET /files/context — file-level dependencies, related stories, basic metrics
  - GET /analysis/dependencies — nodes/edges graph
  - GET /analysis/complexity — LOC, function counts, rough cyclomatic (language-limited)
  - GET /analysis/git — summaries of contributors, commit counts, file churn
  - GET /analysis/hotspots — heuristic ranking combining churn and complexity
- Acceptance Criteria
  - Endpoints return non-empty structures for scanned projects
  - Git analysis available when repo path configured; endpoints degrade gracefully if unavailable

7) Realtime and SPA
- WebSocket hub
  - Implement in [backend/internal/api/routes.go](backend/internal/api/routes.go:153) plus internal hub type
  - Broadcast: scan progress, story CRUD, settings updates
- SPA serving
  - Dev: keep API-only; frontend runs on Vite
  - Prod: improve handleSPA to serve built assets or leave to reverse proxy (document choice)
- Acceptance Criteria
  - Clients can connect to /ws and receive a test broadcast and scan progress updates

8) Docs, Tests, Cleanup
- Documentation
  - Populate [docs/api.md](docs/api.md:1) with endpoints, request/response examples
  - Populate [docs/architecture.md](docs/architecture.md:1) with layers and data flow
  - Update or remove [shared/api-schema.json](shared/api-schema.json:1)
  - Mark root [schema.sql](schema.sql:1) deprecated or remove
- Tests
  - Backend: repository integration tests (with test DB), handler tests via httptest, core service unit tests
  - Frontend: API client and store/unit smoke tests (Phase 1 minimal)
- Acceptance Criteria
  - make test runs backend tests; CI-ready structure in-place
  - Docs accurately reflect implemented endpoints

Out of Scope (defer to Phase 2)
- Advanced static analysis and language servers integration
- Relationship auto-detection tuning with embeddings-only (beyond MVP heuristic)
- Production-grade job queue and background worker (scan as async goroutine is enough now)
- Multi-tenant auth and RBAC
- Full provider matrix beyond Ollama/Gemini

Execution Sequence and Milestones
1. Repos and ports implemented; compile and DB tests pass
2. Services and DI wired; server starts cleanly
3. JWT+CORS middleware active; mutating routes protected
4. Project and Story handlers functional; Stories relationships/sessions working
5. LLM endpoints functional with Ollama and Gemini; interactions logged
6. Analysis endpoints return data; git and hotspots operational where repo is configured
7. WebSocket broadcasts basic events; frontend can subscribe
8. Docs filled; tests in place; schema.sql deprecation noted

Dependencies and Config
- Env
  - AUTH_JWT_SECRET for JWT
  - GEMINI_API_KEY for Gemini (stored in user_settings via settings API or env wiring)
  - DB_* or DATABASE_URL for Postgres with pgvector
- Services
  - Ollama running at default or user-configured base URL
- Frontend
  - Runs separately in dev; expects backend at http://localhost:8080

Risks and Mitigations
- Vector embeddings provider TBD: use stub or lightweight approach initially; structure VectorService for easy replacement
- Git availability on host: detect absence, degrade gracefully with warnings
- Long-running scans: ensure goroutine and progress tracking safe; consider cancellation token in future

Sign-off Checklist for Phase 1
- [ ] All endpoints under /api/v1/projects and /api/v1/projects/{projectId}/stories operational
- [ ] JWT on mutating routes; CORS configured
- [ ] LLM endpoints for generate/estimate/analyze/detect work with Ollama and Gemini
- [ ] Analysis endpoints return meaningful data for scanned projects
- [ ] WebSocket broadcasts observable in a simple client
- [ ] docs/api.md and docs/architecture.md populated
- [ ] Backend tests pass; minimal frontend tests in place
- [ ] schema.sql deprecated/removed in favor of Postgres migrations