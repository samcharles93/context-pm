# API Contracts — Phase 1

Purpose
Define exact request/response contracts for Phase 1 endpoints, aligned with the existing router map in [backend/internal/api/routes.go](backend/internal/api/routes.go:76) and the ApiResponse envelope used by the frontend client [frontend/src/lib/api/client.ts](frontend/src/lib/api/client.ts:11). All JSON responses will use:
- success: boolean
- data: any (optional)
- error: string (optional)
- message: string (optional)

Envelope examples
Success
{
  "success": true,
  "data": { ... }
}

Error
{
  "success": false,
  "error": "Human-readable error"
}

Common error codes
- 400 Bad Request — invalid input, parsing errors
- 401 Unauthorized — JWT required for mutating actions
- 403 Forbidden — insufficient scope (future)
- 404 Not Found — entity does not exist
- 409 Conflict — unique/index constraint conflicts
- 500 Internal Server Error — unexpected errors

Auth and CORS
- CORS: Allowed origins per config
- Auth: Minimal JWT (Bearer) required for POST/PUT/DELETE endpoints. GET endpoints public in dev by default.

Projects

Model (subset)
- Project
  - id: string (uuid)
  - name: string
  - description?: string
  - root_path: string
  - git_repo_url?: string
  - default_branch: string
  - language_primary?: string
  - framework_detected?: string
  - created_at: string (ISO 8601)
  - updated_at: string (ISO 8601)
  - last_scanned_at?: string (ISO 8601)
  - is_active: boolean

GET /api/v1/projects
Query: ?limit=number&offset=number
Response 200
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "name": "My Project",
      "description": "desc",
      "root_path": "/path/to/project",
      "git_repo_url": "https://github.com/...",
      "default_branch": "main",
      "language_primary": "go",
      "framework_detected": "sveltekit",
      "created_at": "2025-08-01T00:00:00Z",
      "updated_at": "2025-08-01T00:00:00Z",
      "last_scanned_at": "2025-08-01T00:00:00Z",
      "is_active": true
    }
  ]
}

POST /api/v1/projects
Auth: Bearer JWT
Body
{
  "name": "My Project",
  "description": "desc",
  "root_path": "/abs/path/to/project",
  "git_repo_url": "https://github.com/acme/repo"
}
Response 200
{
  "success": true,
  "data": {
    "id": "uuid",
    "name": "My Project",
    "description": "desc",
    "root_path": "/abs/path/to/project",
    "git_repo_url": "https://github.com/acme/repo",
    "default_branch": "main",
    "created_at": "...",
    "updated_at": "...",
    "is_active": true
  }
}
Errors
- 400 name and root_path required
- 409 root_path unique constraint

GET /api/v1/projects/{id}
Response 200
{
  "success": true,
  "data": { Project }
}
Errors
- 404 not found

PUT /api/v1/projects/{id}
Auth: Bearer JWT
Body (partial update)
{
  "name": "New Name",
  "description": "Updated",
  "git_repo_url": "https://...",
  "default_branch": "develop",
  "language_primary": "go",
  "framework_detected": "sveltekit",
  "is_active": true
}
Response 200
{
  "success": true,
  "data": { Project }
}
Errors
- 400 invalid body
- 404 not found

DELETE /api/v1/projects/{id}
Auth: Bearer JWT
Response 200
{
  "success": true,
  "data": { "message": "deleted" }
}
Errors
- 404 not found

POST /api/v1/projects/{id}/scan
Auth: Bearer JWT
Behavior: Starts a scan (placeholder). Returns immediately.
Response 200
{
  "success": true,
  "data": { "message": "scan started" }
}
Errors
- 404 project not found
- 500 failed to start scan

GET /api/v1/projects/{id}/scan/status
Response 200
{
  "success": true,
  "data": {
    "status": "idle|running|completed|error",
    "progress": 0
  }
}

GET /api/v1/projects/{projectId}/files
Response 200
{
  "success": true,
  "data": [
    "path/to/file.go",
    "frontend/src/routes/+page.svelte"
  ]
}

Stories

Model (subset)
- Story
  - id: string (uuid)
  - project_id: string (uuid)
  - title: string
  - description?: string
  - story_type: enum ["feature","bug","refactor","exploration","chore","documentation"]
  - priority: enum ["low","medium","high","urgent"]
  - status: enum ["discovered","planned","active","blocked","review","completed","obsolete"]
  - tags: string[]
  - created_at, updated_at: string
  - … other fields per schema

GET /api/v1/projects/{projectId}/stories
Query: ?limit&offset
Response 200
{
  "success": true,
  "data": [ Story, ... ]
}
Errors
- 400 invalid projectId

POST /api/v1/projects/{projectId}/stories
Auth: Bearer JWT
Body
{
  "title": "Implement X",
  "description": "…",
  "story_type": "feature",
  "priority": "medium",
  "tags": ["backend","llm"]
}
Response 200
{
  "success": true,
  "data": { Story }
}
Errors
- 400 invalid payload

GET /api/v1/projects/{projectId}/stories/{id}
Response 200
{
  "success": true,
  "data": { Story }
}
Errors
- 404 not found

PUT /api/v1/projects/{projectId}/stories/{id}
Auth: Bearer JWT
Body (partial)
{
  "title": "Updated",
  "description": "…",
  "story_type": "bug",
  "priority": "high",
  "status": "active",
  "tags": ["bugfix"]
}
Response 200
{
  "success": true,
  "data": { Story }
}
Errors
- 404 not found

DELETE /api/v1/projects/{projectId}/stories/{id}
Auth: Bearer JWT
Response 200
{
  "success": true,
  "data": { "message": "deleted" }
}
Errors
- 404 not found

Relationships

GET /api/v1/projects/{projectId}/stories/{id}/relationships
Response 200
{
  "success": true,
  "data": [
    {
      "id":"uuid",
      "from_story_id":"uuid",
      "to_story_id":"uuid",
      "relationship_type":"depends_on",
      "confidence":0.9,
      "is_bidirectional":false,
      "created_at":"…",
      "created_by":"user",
      "notes":"…"
    }
  ]
}

POST /api/v1/projects/{projectId}/stories/{id}/relationships
Auth: Bearer JWT
Body
{
  "to_story_id":"uuid",
  "relationship_type":"depends_on",
  "confidence":0.8,
  "notes":"optional"
}
Response 200
{
  "success": true,
  "data": { StoryRelationship }
}
Errors
- 400 invalid payload
- 409 relationship exists

Work Sessions (Phase 1 placeholder)

GET /api/v1/projects/{projectId}/sessions
Response 200
{
  "success": true,
  "data": []
}

POST /api/v1/projects/{projectId}/sessions
Auth: Bearer JWT
Body
{
  "storyId":"uuid"
}
Response 501
{
  "success": false,
  "error": "Work session creation not yet implemented"
}

PUT /api/v1/projects/{projectId}/sessions/{id}/end
Auth: Bearer JWT
Response 501
{
  "success": false,
  "error": "Work session ending not yet implemented"
}

LLM

POST /api/v1/projects/{projectId}/generate-stories
Auth: Bearer JWT
Body
{
  "paths": ["path/a.go", "path/b.tsx"],
  "model": "gemini-1.5-pro",
  "provider": "gemini"
}
Response 200
{
  "success": true,
  "data": [ Story, ... ]
}
Errors
- 400 invalid payload or provider/model unavailable
- 500 generation failed

POST /api/v1/projects/{projectId}/analyze-context
Auth: Bearer JWT
Body
{
  "paths": ["a.go","b.ts"]
}
Response 200
{
  "success": true,
  "data": {
    "summary": "…",
    "files": [
      {"path":"a.go","metrics":{"loc":120}}
    ]
  }
}

POST /api/v1/projects/{projectId}/stories/{storyId}/estimate
Auth: Bearer JWT
Response 200
{
  "success": true,
  "data": { "effort_estimate": 5 }
}

POST /api/v1/projects/{projectId}/detect-relationships
Auth: Bearer JWT
Response 200
{
  "success": true,
  "data": [ StoryRelationship, ... ]
}

Settings

GET /api/v1/settings
Response 200
{
  "success": true,
  "data": {
    "id":"uuid",
    "llm_providers": { "gemini": "****", "ollama": "" },
    "default_provider": "gemini",
    "default_model": "gemini-1.5-pro",
    "ollama_base_url": "http://localhost:11434",
    "created_at":"...",
    "updated_at":"..."
  }
}

PUT /api/v1/settings
Auth: Bearer JWT
Body
{
  "llm_providers": { "gemini": "API_KEY", "ollama": "" },
  "default_provider": "gemini",
  "default_model": "gemini-1.5-pro",
  "ollama_base_url": "http://localhost:11434"
}
Response 200
{
  "success": true,
  "data": { UserSettings }
}

GET /api/v1/settings/providers
Response 200
{
  "success": true,
  "data": [
    {
      "name":"ollama",
      "is_available": true,
      "supported_models":[ "llama3:instruct" ],
      "requires_api_key": false,
      "config_fields": ["base_url"]
    }
  ]
}

GET /api/v1/settings/providers/{provider}/test
Response 200
{
  "success": true,
  "data": {
    "provider":"gemini",
    "available": true,
    "models": ["gemini-1.5-pro", "gemini-1.5-flash"]
  }
}

Analysis

GET /api/v1/projects/{projectId}/files/context
Query: ?file=path
Response 200
{
  "success": true,
  "data": {
    "file":"path",
    "context":"…",
    "dependencies": [],
    "stories": [],
    "complexity": 0
  }
}

GET /api/v1/projects/{projectId}/analysis/dependencies
Response 200
{
  "success": true,
  "data": {
    "nodes": [],
    "edges": []
  }
}

GET /api/v1/projects/{projectId}/analysis/complexity
Response 501
{
  "success": false,
  "error": "Complexity analysis not yet implemented"
}

GET /api/v1/projects/{projectId}/analysis/patterns
Response 501
{
  "success": false,
  "error": "Pattern detection not yet implemented"
}

GET /api/v1/projects/{projectId}/analysis/git
Response 501
{
  "success": false,
  "error": "Git analysis not yet implemented"
}

GET /api/v1/projects/{projectId}/analysis/hotspots
Response 200
{
  "success": true,
  "data": []
}

WebSocket

GET /ws
- Upgrade to websocket, broadcast messages
- Event types (Phase 1):
  - scan_progress: { project_id, progress, status }
  - story_changed: { project_id, story_id, event: "created|updated|deleted" }

Notes
- All timestamps are ISO 8601 (UTC).
- UUID strings must be valid v4.
- Mutating endpoints require Authorization: Bearer <token> when JWT is enabled.
- Admin-only or multi-tenant concerns are out of scope for Phase 1.

Change control
Any deviation in response shapes must be reflected here and in the frontend TS types before handler changes are applied.