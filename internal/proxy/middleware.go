package proxy

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
	"time"
)

// applyMiddleware applies all middleware to the handler
func (s *Server) applyMiddleware(handler http.Handler) http.Handler {
	// Apply middleware in order (last wraps first)
	handler = s.basicLoggingMiddleware(handler)
	handler = s.recoveryMiddleware(handler)
	handler = s.requestSizeLimitMiddleware(handler) // Apply after recovery but before logging

	// Optional middleware (build tags could be used here)
	// handler = s.corsMiddleware(handler)
	// handler = s.metricsMiddleware(handler)
	// handler = s.requestIDMiddleware(handler)

	return handler
}

// recoveryMiddleware recovers from panics and logs them
func (s *Server) recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				s.logger.Printf("Panic recovered: %v\n%s", err, debug.Stack())
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// requestSizeLimitMiddleware limits the size of request bodies to prevent DoS attacks
func (s *Server) requestSizeLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Skip size limit for health endpoints
		if r.URL.Path == "/health" || r.URL.Path == "/ready" {
			next.ServeHTTP(w, r)
			return
		}

		// Check Content-Length header if present
		if contentLength := r.Header.Get("Content-Length"); contentLength != "" {
			if length, err := strconv.ParseInt(contentLength, 10, 64); err == nil {
				if length > s.config.Server.MaxBodySize {
					s.logger.Printf("Request too large: Content-Length=%d, MaxBodySize=%d, Client=%s",
						length, s.config.Server.MaxBodySize, getClientIP(r))
					http.Error(w, "Request Entity Too Large", http.StatusRequestEntityTooLarge)
					return
				}
			}
		}

		// For requests without Content-Length, limit the body during reading
		if r.Body != nil {
			// Create a limited reader
			r.Body = http.MaxBytesReader(w, r.Body, s.config.Server.MaxBodySize)
		}

		next.ServeHTTP(w, r)
	})
}

// basicLoggingMiddleware logs basic request information
func (s *Server) basicLoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Create a response writer wrapper to capture status code
		wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		// Process request
		next.ServeHTTP(wrapped, r)

		// Log request completion
		duration := time.Since(start)
		s.logger.Printf("%s %s %d %v %s",
			r.Method,
			r.URL.Path,
			wrapped.statusCode,
			duration,
			r.RemoteAddr,
		)
	})
}

// corsMiddleware handles CORS headers
// This could be conditionally compiled with build tags
func (s *Server) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Set CORS headers
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")

		// Handle preflight requests
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// requestIDMiddleware adds a unique request ID to each request
// This could be conditionally compiled with build tags
func (s *Server) requestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Generate or extract request ID
		requestID := r.Header.Get("X-Request-ID")
		if requestID == "" {
			requestID = generateRequestID()
		}

		// Add to context
		ctx := context.WithValue(r.Context(), "requestID", requestID)

		// Add to response headers
		w.Header().Set("X-Request-ID", requestID)

		// Continue with modified context
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// metricsMiddleware collects request metrics
// This could be conditionally compiled with build tags
func (s *Server) metricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Create response writer wrapper
		wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		// Process request
		next.ServeHTTP(wrapped, r)

		// Record metrics (this would integrate with a metrics system)
		duration := time.Since(start)
		recordMetrics(r.Method, r.URL.Path, wrapped.statusCode, duration)

		next.ServeHTTP(w, r)
	})
}

// rateLimitMiddleware implements basic rate limiting
// This could be conditionally compiled with build tags
func (s *Server) rateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Implement rate limiting logic here
		// This is a placeholder for actual rate limiting implementation

		// For now, just pass through
		next.ServeHTTP(w, r)
	})
}

// authenticationMiddleware handles API key authentication
// This could be conditionally compiled with build tags
func (s *Server) authenticationMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Skip authentication for health endpoints
		if r.URL.Path == "/health" || r.URL.Path == "/ready" {
			next.ServeHTTP(w, r)
			return
		}

		// Check for API key in header
		apiKey := r.Header.Get("Authorization")
		if apiKey == "" {
			// Check for API key in query parameter
			apiKey = r.URL.Query().Get("api_key")
		}

		// Validate API key (this is a placeholder for actual validation)
		if !isValidAPIKey(apiKey) {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		// Add authentication info to context
		ctx := context.WithValue(r.Context(), "authenticated", true)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// securityHeadersMiddleware adds security headers
func (s *Server) securityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Add security headers
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-XSS-Protection", "1; mode=block")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")

		// Don't add HSTS in development or when not using HTTPS
		if r.URL.Scheme == "https" {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}

		next.ServeHTTP(w, r)
	})
}

// responseWriter is a wrapper around http.ResponseWriter that captures status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// Helper functions

// generateRequestID generates a unique request ID
func generateRequestID() string {
	// Simple implementation - in production, use a proper UUID library
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

// recordMetrics records request metrics (placeholder for actual metrics collection)
func recordMetrics(method, path string, statusCode int, duration time.Duration) {
	// This would integrate with a metrics system like Prometheus
	// For now, just log to console
	logger := log.New(os.Stdout, "[metrics] ", log.LstdFlags)
	logger.Printf("%s %s %d %v", method, path, statusCode, duration)
}

// isValidAPIKey validates an API key (placeholder for actual validation)
func isValidAPIKey(apiKey string) bool {
	// This is a placeholder for actual API key validation
	// In a real implementation, you would:
	// 1. Check against a database of valid keys
	// 2. Validate key format and expiration
	// 3. Check rate limits and quotas
	return true
}

// getClientIP extracts the real client IP from request
func getClientIP(r *http.Request) string {
	// Check for forwarded headers
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		// X-Forwarded-For can contain multiple IPs, take the first one
		ips := strings.Split(xff, ",")
		return strings.TrimSpace(ips[0])
	}

	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}

	// Fall back to remote address
	return strings.Split(r.RemoteAddr, ":")[0]
}

// getUserAgent extracts and cleans user agent string
func getUserAgent(r *http.Request) string {
	userAgent := r.Header.Get("User-Agent")
	if userAgent == "" {
		return "Unknown"
	}

	// Truncate very long user agents
	if len(userAgent) > 200 {
		userAgent = userAgent[:200] + "..."
	}

	return userAgent
}