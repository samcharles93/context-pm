-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Enable pgvector extension
CREATE EXTENSION IF NOT EXISTS vector;

-- Core projects table
CREATE TABLE projects (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name TEXT NOT NULL,
    description TEXT,
    root_path TEXT NOT NULL UNIQUE,
    context_embedding VECTOR(1536),
    git_repo_url TEXT,
    default_branch TEXT DEFAULT 'main',
    language_primary TEXT, -- Detected primary language
    framework_detected TEXT, -- Detected framework
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    last_scanned_at TIMESTAMP WITH TIME ZONE,
    is_active BOOLEAN DEFAULT true
);

-- Code snapshots for temporal tracking
CREATE TABLE code_snapshots (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    project_id UUID REFERENCES projects(id) ON DELETE CASCADE,
    file_path TEXT NOT NULL,
    content_hash TEXT NOT NULL,
    content TEXT,
    file_size INTEGER,
    language TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(project_id, file_path, content_hash)
);

-- Create index for faster lookups
CREATE INDEX idx_code_snapshots_project_file ON code_snapshots(project_id, file_path);
CREATE INDEX idx_code_snapshots_hash ON code_snapshots(content_hash);

-- Stories (the core entity)
CREATE TABLE stories (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    project_id UUID REFERENCES projects(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    description TEXT,
    story_type TEXT NOT NULL CHECK (story_type IN ('feature', 'bug', 'refactor', 'exploration', 'chore', 'documentation')),
    priority TEXT DEFAULT 'medium' CHECK (priority IN ('low', 'medium', 'high', 'urgent')),
    status TEXT DEFAULT 'discovered' CHECK (status IN ('discovered', 'planned', 'active', 'blocked', 'review', 'completed', 'obsolete')),
    
    -- Context and AI-generated fields
    context_fingerprint TEXT, -- Hash of all related files at creation
    embedding VECTOR(1536), -- Semantic understanding of the story
    effort_estimate INTEGER, -- 1-10 complexity score
    confidence_score FLOAT DEFAULT 0.0, -- LLM confidence in story generation
    
    -- Relationships
    parent_story_id UUID REFERENCES stories(id) ON DELETE SET NULL,
    epic_id UUID REFERENCES stories(id) ON DELETE SET NULL, -- For grouping large features
    
    -- Temporal tracking
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    started_at TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,
    estimated_hours FLOAT,
    actual_hours FLOAT,
    
    -- AI generation metadata
    generated_by_llm BOOLEAN DEFAULT false,
    llm_provider TEXT,
    generation_prompt_hash TEXT,
    
    -- Tags for flexible categorization
    tags TEXT[] DEFAULT '{}',
    
    CONSTRAINT valid_epic_relationship CHECK (
        epic_id IS NULL OR epic_id != id
    ),
    CONSTRAINT valid_parent_relationship CHECK (
        parent_story_id IS NULL OR parent_story_id != id
    )
);

-- Indexes for stories
CREATE INDEX idx_stories_project ON stories(project_id);
CREATE INDEX idx_stories_status ON stories(status);
CREATE INDEX idx_stories_type ON stories(story_type);
CREATE INDEX idx_stories_parent ON stories(parent_story_id);
CREATE INDEX idx_stories_embedding ON stories USING ivfflat (embedding vector_cosine_ops);
CREATE INDEX idx_stories_tags ON stories USING GIN(tags);

-- File associations with stories
CREATE TABLE story_files (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    story_id UUID REFERENCES stories(id) ON DELETE CASCADE,
    file_path TEXT NOT NULL,
    snapshot_id UUID REFERENCES code_snapshots(id) ON DELETE SET NULL,
    relationship_type TEXT NOT NULL CHECK (relationship_type IN ('modifies', 'depends_on', 'tests', 'documents', 'configures')),
    confidence FLOAT DEFAULT 1.0, -- How confident we are about this relationship
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(story_id, file_path, relationship_type)
);

CREATE INDEX idx_story_files_story ON story_files(story_id);
CREATE INDEX idx_story_files_path ON story_files(file_path);

-- Story relationships (the magic web of connections)
CREATE TABLE story_relationships (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    from_story_id UUID REFERENCES stories(id) ON DELETE CASCADE,
    to_story_id UUID REFERENCES stories(id) ON DELETE CASCADE,
    relationship_type TEXT NOT NULL CHECK (relationship_type IN ('blocks', 'enables', 'conflicts', 'similar', 'depends_on', 'duplicates')),
    confidence FLOAT DEFAULT 1.0, -- Auto-calculated by LLM or set manually
    is_bidirectional BOOLEAN DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by TEXT DEFAULT 'system', -- 'user', 'llm', 'system'
    notes TEXT,
    
    CONSTRAINT no_self_reference CHECK (from_story_id != to_story_id),
    UNIQUE(from_story_id, to_story_id, relationship_type)
);

CREATE INDEX idx_story_relationships_from ON story_relationships(from_story_id);
CREATE INDEX idx_story_relationships_to ON story_relationships(to_story_id);

-- Work sessions for contextual time tracking
CREATE TABLE work_sessions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    story_id UUID REFERENCES stories(id) ON DELETE CASCADE,
    started_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    ended_at TIMESTAMP WITH TIME ZONE,
    duration_minutes INTEGER, -- Calculated field
    
    -- Context capture
    files_changed TEXT[] DEFAULT '{}', -- Array of file paths
    commits TEXT[] DEFAULT '{}', -- Git commit hashes if available
    notes TEXT,
    
    -- Auto-detection metadata
    detected_automatically BOOLEAN DEFAULT false,
    detection_method TEXT, -- 'file_watcher', 'git_commits', 'manual'
    
    -- IDE integration (future)
    ide_project_path TEXT,
    active_files TEXT[] DEFAULT '{}' -- Files that were open/focused
);

CREATE INDEX idx_work_sessions_story ON work_sessions(story_id);
CREATE INDEX idx_work_sessions_date ON work_sessions(started_at);

-- LLM interaction history for learning and debugging
CREATE TABLE llm_interactions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    project_id UUID REFERENCES projects(id) ON DELETE CASCADE,
    story_id UUID REFERENCES stories(id) ON DELETE SET NULL,
    provider TEXT NOT NULL, -- 'openai', 'anthropic', 'gemini', 'openrouter'
    model TEXT NOT NULL,
    interaction_type TEXT NOT NULL CHECK (interaction_type IN ('story_generation', 'analysis', 'relationship_detection', 'effort_estimation')),
    
    -- Request/Response
    prompt_text TEXT NOT NULL,
    prompt_hash TEXT NOT NULL, -- For caching similar requests
    response_text TEXT,
    tokens_used INTEGER,
    cost_estimate DECIMAL(10,6), -- In USD
    
    -- Quality metrics
    success BOOLEAN DEFAULT true,
    error_message TEXT,
    response_time_ms INTEGER,
    
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX idx_llm_interactions_project ON llm_interactions(project_id);
CREATE INDEX idx_llm_interactions_type ON llm_interactions(interaction_type);
CREATE INDEX idx_llm_interactions_hash ON llm_interactions(prompt_hash);

-- Project configuration and preferences
CREATE TABLE project_settings (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    project_id UUID REFERENCES projects(id) ON DELETE CASCADE UNIQUE,
    
    -- LLM preferences
    preferred_llm_provider TEXT DEFAULT 'openai',
    preferred_model TEXT DEFAULT 'gpt-4',
    
    -- Scanning preferences
    ignore_patterns TEXT[] DEFAULT ARRAY['.git', 'node_modules', '.env', '*.log', 'dist', 'build', '.next', 'target'],
    include_file_extensions TEXT[] DEFAULT ARRAY['.go', '.js', '.ts', '.py', '.java', '.cpp', '.rs', '.php', '.rb'],
    max_file_size_kb INTEGER DEFAULT 1024, -- Skip files larger than this
    
    -- Story generation preferences
    auto_generate_stories BOOLEAN DEFAULT false,
    min_effort_estimate INTEGER DEFAULT 1,
    max_effort_estimate INTEGER DEFAULT 8,
    default_story_type TEXT DEFAULT 'feature',
    
    -- Notification preferences
    notify_on_new_stories BOOLEAN DEFAULT true,
    notify_on_conflicts BOOLEAN DEFAULT true,
    
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Triggers for updating timestamps
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_projects_updated_at BEFORE UPDATE ON projects FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_stories_updated_at BEFORE UPDATE ON stories FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_project_settings_updated_at BEFORE UPDATE ON project_settings FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
