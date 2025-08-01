package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	// Server configuration
	Port     string
	Host     string
	LogLevel string

	// Database configuration
	DatabaseURL      string
	DatabaseHost     string
	DatabasePort     string
	DatabaseUser     string
	DatabasePassword string
	DatabaseName     string
	DatabaseSSLMode  string

	// LLM Provider configurations
	OpenAIAPIKey       string
	AnthropicAPIKey    string
	GeminiAPIKey       string
	OpenRouterAPIKey   string
	DefaultLLMProvider string
	DefaultModel       string

	// Application settings
	MaxFileSize      int64 // in bytes
	MaxConcurrentLLM int
	VectorDimensions int

	// File scanning settings
	DefaultIgnorePatterns []string
	DefaultFileExtensions []string
	MaxDirectoryDepth     int
	FileWatcherEnabled    bool

	// CORS settings
	AllowedOrigins []string

	// Development settings
	IsDevelopment bool
	EnableCORS    bool
}

func Load() (*Config, error) {
	// Load .env file if it exists
	_ = godotenv.Load()

	config := &Config{
		// Server defaults
		Port:     getEnv("PORT", "8080"),
		Host:     getEnv("HOST", "0.0.0.0"),
		LogLevel: getEnv("LOG_LEVEL", "info"),

		// Database
		DatabaseURL:      getEnv("DATABASE_URL", ""),
		DatabaseHost:     getEnv("DB_HOST", "localhost"),
		DatabasePort:     getEnv("DB_PORT", "5432"),
		DatabaseUser:     getEnv("DB_USER", "postgres"),
		DatabasePassword: getEnv("DB_PASSWORD", ""),
		DatabaseName:     getEnv("DB_NAME", "contextpm"),
		DatabaseSSLMode:  getEnv("DB_SSL_MODE", "disable"),

		// LLM APIs
		OpenAIAPIKey:       getEnv("OPENAI_API_KEY", ""),
		AnthropicAPIKey:    getEnv("ANTHROPIC_API_KEY", ""),
		GeminiAPIKey:       getEnv("GEMINI_API_KEY", ""),
		OpenRouterAPIKey:   getEnv("OPENROUTER_API_KEY", ""),
		DefaultLLMProvider: getEnv("DEFAULT_LLM_PROVIDER", "openai"),
		DefaultModel:       getEnv("DEFAULT_MODEL", "gpt-4"),

		// Application
		MaxFileSize:      getEnvAsInt64("MAX_FILE_SIZE", 1024*1024), // 1MB default
		MaxConcurrentLLM: getEnvAsInt("MAX_CONCURRENT_LLM", 3),
		VectorDimensions: getEnvAsInt("VECTOR_DIMENSIONS", 1536),

		// File scanning
		DefaultIgnorePatterns: getEnvAsSlice("DEFAULT_IGNORE_PATTERNS",
			".git,node_modules,.env,*.log,dist,build,.next,target,*.exe,*.dll,*.so"),
		DefaultFileExtensions: getEnvAsSlice("DEFAULT_FILE_EXTENSIONS",
			".go,.js,.ts,.py,.java,.cpp,.rs,.php,.rb,.vue,.svelte,.jsx,.tsx,.css,.scss,.html,.md,.yaml,.yml,.json,.sql"),
		MaxDirectoryDepth:  getEnvAsInt("MAX_DIRECTORY_DEPTH", 10),
		FileWatcherEnabled: getEnvAsBool("FILE_WATCHER_ENABLED", true),

		// CORS
		AllowedOrigins: getEnvAsSlice("ALLOWED_ORIGINS", "http://localhost:5173,http://localhost:3000"),

		// Development
		IsDevelopment: getEnvAsBool("IS_DEVELOPMENT", true),
		EnableCORS:    getEnvAsBool("ENABLE_CORS", true),
	}

	// Build DATABASE_URL if not provided
	if config.DatabaseURL == "" {
		config.DatabaseURL = fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
			config.DatabaseUser,
			config.DatabasePassword,
			config.DatabaseHost,
			config.DatabasePort,
			config.DatabaseName,
			config.DatabaseSSLMode,
		)
	}

	return config, nil
}

// Helper functions
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvAsInt64(key string, defaultValue int64) int64 {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.ParseInt(value, 10, 64); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvAsBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}

func getEnvAsSlice(key, defaultValue string) []string {
	value := getEnv(key, defaultValue)
	return strings.Split(value, ",")
}
