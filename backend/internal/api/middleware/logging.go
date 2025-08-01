package middleware

import (
	"net/http"
	"strings"

	"github.com/samcharles93/context-pm/internal/logger"
)

func LoggingMiddleware(logger *logger.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			logger.WithFields(map[string]any{
				"method": req.Method,
				"path":   req.URL.Path,
				"ip":     GetClientIP(req),
			}).Info("Request received")

			next.ServeHTTP(w, req)
		})
	}
}

func GetClientIP(req *http.Request) string {
	if xff := req.Header.Get("X-Forwarded-For"); xff != "" {
		ips := strings.Split(xff, ",")
		return strings.TrimSpace(ips[0])
	}

	if xri := req.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}

	ip := req.RemoteAddr
	if idx := strings.LastIndex(ip, ":"); idx != -1 {
		ip = ip[:idx]
	}

	return ip
}
