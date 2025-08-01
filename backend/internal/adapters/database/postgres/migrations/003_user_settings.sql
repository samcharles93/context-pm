-- User settings for global configuration (single user setup)
CREATE TABLE user_settings (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    llm_providers JSONB DEFAULT '{}', -- JSON object with provider_name -> api_key/config
    default_provider TEXT DEFAULT 'ollama',
    default_model TEXT DEFAULT 'llama2',
    ollama_base_url TEXT DEFAULT 'http://localhost:11434',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Ensure only one user settings record exists (single user system)
CREATE UNIQUE INDEX idx_user_settings_singleton ON user_settings ((true));

-- Insert default settings
INSERT INTO user_settings (llm_providers, default_provider, default_model, ollama_base_url) 
VALUES ('{}', 'ollama', 'llama2', 'http://localhost:11434');

-- Add trigger for updated_at
CREATE TRIGGER update_user_settings_updated_at 
BEFORE UPDATE ON user_settings 
FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();