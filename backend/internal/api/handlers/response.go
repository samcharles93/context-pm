package handlers

import (
	"encoding/json"
	"net/http"
)

// APIResponse represents a standard API response structure
type APIResponse[T any] struct {
	Data    T      `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
}

// writeSuccess writes a successful response
func writeSuccess[T any](w http.ResponseWriter, data T) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(APIResponse[T]{
		Data:    data,
		Success: true,
	})
}

func writeError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(APIResponse[any]{
		Error:   message,
		Success: false,
	})
}
