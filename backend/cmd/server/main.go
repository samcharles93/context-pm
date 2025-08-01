package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/samcharles93/context-pm/internal/adapters/database"
	"github.com/samcharles93/context-pm/internal/adapters/database/postgres"
	"github.com/samcharles93/context-pm/internal/api"
	"github.com/samcharles93/context-pm/internal/config"
	"github.com/samcharles93/context-pm/internal/logger"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Setup project logger wrapper using internal logger.NewLogger(level, filePath)
	level := "info"
	if cfg.IsDevelopment {
		level = "debug"
	}
	appLogger, err := logger.NewLogger(level, "")
	if err != nil {
		log.Fatalf("Failed to init logger: %v", err)
	}
	_ = appLogger.Info("Starting Context PM server", map[string]any{
		"port": cfg.Port,
		"environment": func() string {
			if cfg.IsDevelopment {
				return "development"
			}
			return "production"
		}(),
	})

	// Initialize database
	db, err := database.NewPostgresConnection(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := postgres.RunMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	_ = appLogger.Info("Database connected and migrations completed", nil)

	// Initialize repositories and services
	// TODO: We'll add these as we build them

	// Setup API routes
	router := api.NewRouter(cfg, db, appLogger)

	// Create server
	server := &http.Server{
		Addr:         fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
		Handler:      router, // router already includes CORS middleware
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Start server in goroutine
	go func() {
		_ = appLogger.Info("Server starting", map[string]any{"address": server.Addr})
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	_ = appLogger.Info("Server shutting down...", nil)

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	_ = appLogger.Info("Server exited", nil)
}
