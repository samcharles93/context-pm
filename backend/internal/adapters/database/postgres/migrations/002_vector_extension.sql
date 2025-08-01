-- Additional vector operations and optimizations
-- This migration adds more vector-specific functionality

-- Create indexes for better vector search performance
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_projects_context_embedding 
ON projects USING ivfflat (context_embedding vector_cosine_ops) 
WITH (lists = 100);

-- Add vector similarity functions if needed
CREATE OR REPLACE FUNCTION cosine_similarity(a vector, b vector)
RETURNS float AS $$
BEGIN
    RETURN 1 - (a <=> b);
END;
$$ LANGUAGE plpgsql IMMUTABLE STRICT PARALLEL SAFE;

-- Add a function to find similar stories
CREATE OR REPLACE FUNCTION find_similar_stories(
    target_embedding vector(1536),
    project_id_filter uuid DEFAULT NULL,
    similarity_threshold float DEFAULT 0.7,
    result_limit int DEFAULT 10
)
RETURNS TABLE (
    story_id uuid,
    title text,
    similarity_score float
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        s.id,
        s.title,
        cosine_similarity(s.embedding, target_embedding) as similarity
    FROM stories s
    WHERE 
        s.embedding IS NOT NULL
        AND (project_id_filter IS NULL OR s.project_id = project_id_filter)
        AND cosine_similarity(s.embedding, target_embedding) >= similarity_threshold
    ORDER BY similarity DESC
    LIMIT result_limit;
END;
$$ LANGUAGE plpgsql STABLE;
