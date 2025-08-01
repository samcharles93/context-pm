# Makefile for Context PM

# Variables
BACKEND_DIR := backend
FRONTEND_DIR := frontend
APP_NAME := context-pm
DOCKER_COMPOSE := docker-compose

# Default target
.DEFAULT_GOAL := help

# Targets
.PHONY: help build run dev stop logs test clean

help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@echo "  help          Show this help message"
	@echo "  build         Build the backend binary"
	@echo "  run           Run the backend server"
	@echo "  dev           Run the frontend and backend in development mode"
	@echo "  stop          Stop the running Docker containers"
	@echo "  logs          View the logs of the running Docker containers"
	@echo "  test          Run the tests for the backend and frontend"
	@echo "  clean         Remove the backend binary"

build:
	@echo "Building backend..."
	@cd $(BACKEND_DIR) && go build -o ../$(APP_NAME) ./cmd/server

run:
	@echo "Running backend..."
	@./$(APP_NAME)

dev:
	@echo "Starting development environment..."
	@$(DOCKER_COMPOSE) up --build

stop:
	@echo "Stopping development environment..."
	@$(DOCKER_COMPOSE) down

logs:
	@echo "Viewing logs..."
	@$(DOCKER_COMPOSE) logs -f

test:
	@echo "Running backend tests..."
	@cd $(BACKEND_DIR) && go test ./...
	@echo "Running frontend tests..."
	@cd $(FRONTEND_DIR) && npm test

clean:
	@echo "Cleaning up..."
	@rm -f $(APP_NAME)