package proxy

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/llm-dialect-proxy/internal/client"
	"github.com/llm-dialect-proxy/internal/config"
	"github.com/llm-dialect-proxy/internal/converter"
)

// Server represents the proxy server
type Server struct {
	config     *config.Config
	clients    map[string]*client.ProviderClient  // One client per destination URL
	converter  *converter.UniversalConverter      // Universal format converter
	logger     *log.Logger
	httpServer *http.Server
	// Note: No in-memory state for horizontal scaling
}

// NewServer creates a new proxy server instance
func NewServer(cfg *config.Config) (*Server, error) {
	server := &Server{
		config:    cfg,
		clients:   make(map[string]*client.ProviderClient),
		converter: converter.NewUniversalConverter(),
		logger:    log.New(os.Stdout, "[server] ", log.LstdFlags),
	}

	// Initialize provider clients for each unique destination
	clientMap := make(map[string]bool)
	for _, route := range cfg.Routes {
		if !clientMap[route.DestinationURL] {
			providerClient := client.NewProviderClient(
				route.DestinationURL,
				route.APIKey,
				cfg.Server.ReadTimeout,
			)
			server.clients[route.DestinationURL] = providerClient
			clientMap[route.DestinationURL] = true
			server.logger.Printf("Created client for destination: %s", route.DestinationURL)
		}
	}

	server.logger.Printf("Initialized %d provider clients", len(server.clients))
	return server, nil
}

// Start starts the HTTP server
func (s *Server) Start(ctx context.Context) error {
	// Create router
	mux := http.NewServeMux()

	// Register handlers
	mux.HandleFunc("/", s.handleUniversal)
	mux.HandleFunc("/v1/chat/completions", s.handleMessages)
	mux.HandleFunc("/v1/completions", s.handleMessages)
	mux.HandleFunc("/v1/models", s.handleModels)
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/ready", s.handleReady)

	// Apply middleware
	handler := s.applyMiddleware(mux)

	// Create HTTP server
	s.httpServer = &http.Server{
		Addr:         fmt.Sprintf("%s:%d", s.config.Server.Host, s.config.Server.Port),
		Handler:      handler,
		ReadTimeout:  s.config.Server.ReadTimeout,
		WriteTimeout: s.config.Server.WriteTimeout,
	}

	s.logger.Printf("Starting server on %s:%d", s.config.Server.Host, s.config.Server.Port)

	// Start server in a goroutine
	errChan := make(chan error, 1)
	go func() {
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errChan <- err
		}
	}()

	// Wait for context cancellation or server error
	select {
	case <-ctx.Done():
		s.logger.Println("Server shutdown requested")
		return s.Stop(ctx)
	case err := <-errChan:
		return fmt.Errorf("server failed: %w", err)
	}
}

// Stop stops the HTTP server gracefully
func (s *Server) Stop(ctx context.Context) error {
	if s.httpServer == nil {
		return nil
	}

	s.logger.Println("Stopping server...")

	// Create shutdown context with timeout
	shutdownCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// Shutdown server
	if err := s.httpServer.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("server shutdown failed: %w", err)
	}

	s.logger.Println("Server stopped successfully")
	return nil
}

// findRoute finds the appropriate route for a model based on pattern matching
func (s *Server) findRoute(model string) (*config.RouteConfig, error) {
	// First try exact model matches
	for _, route := range s.config.Routes {
		if route.ModelPattern == model {
			return &route, nil
		}
	}

	// Then try pattern matches
	for _, route := range s.config.Routes {
		if matched, _ := filepath.Match(route.ModelPattern, model); matched {
			return &route, nil
		}
	}

	// Return default route (wildcard)
	for _, route := range s.config.Routes {
		if route.ModelPattern == "*" {
			return &route, nil
		}
	}

	return nil, fmt.Errorf("no matching route found for model: %s", model)
}

// transformModel transforms the model name based on mapping template
func (s *Server) transformModel(model string, mapping string, route *config.RouteConfig) string {
	// Simple template variable replacement
	result := mapping
	result = strings.ReplaceAll(result, "{model}", model)

	// Extract base model name (without pattern)
	if route != nil {
		pattern := strings.TrimSuffix(route.ModelPattern, "*")
		if strings.HasPrefix(model, pattern) {
			baseModel := strings.TrimPrefix(model, pattern)
			result = strings.ReplaceAll(result, "{model_base}", baseModel)
		}
	}

	return result
}

// resolveAPIKey resolves the API key (passthrough or fixed)
func (s *Server) resolveAPIKey(route *config.RouteConfig, incomingKey string) string {
	switch route.APIKey {
	case "passthrough":
		return incomingKey
	case "ignored":
		return ""
	case "":
		return incomingKey
	default:
		// Check if it's an environment variable
		if strings.HasPrefix(route.APIKey, "${") && strings.HasSuffix(route.APIKey, "}") {
			envVar := strings.TrimPrefix(strings.TrimSuffix(route.APIKey, "}"), "${")
			return os.Getenv(envVar)
		}
		// Fixed API key
		return route.APIKey
	}
}

// parseIncomingRequest parses an incoming request based on detected or configured format
func (s *Server) parseIncomingRequest(body []byte, format string, destinationURL string) (interface{}, error) {
	if format == "auto" {
		detectedFormat, err := s.converter.DetectFormat(body)
		if err != nil {
			// Default to OpenAI format if detection fails
			s.logger.Printf("Failed to detect format, defaulting to OpenAI: %v", err)
			format = "openai"
		} else {
			format = detectedFormat
			s.logger.Printf("Auto-detected format: %s", format)
		}
	}

	// Get converter
	sourceConverter, err := s.converter.GetRegistry().GetConverter(format)
	if err != nil {
		return nil, fmt.Errorf("unsupported format: %s", format)
	}

	return sourceConverter.ParseRequest(body)
}

// convertToUpstreamFormat converts a request to upstream format if needed
func (s *Server) convertToUpstreamFormat(
	request interface{},
	fromFormat string,
	toFormat string,
) (interface{}, error) {
	// If formats are the same, no conversion needed
	if fromFormat == toFormat {
		s.logger.Printf("No conversion needed: %s -> %s", fromFormat, toFormat)
		return request, nil
	}

	s.logger.Printf("Converting request from %s to %s", fromFormat, toFormat)
	return s.converter.Convert(request, fromFormat, toFormat)
}

// convertFromUpstreamFormat converts a response from upstream format
func (s *Server) convertFromUpstreamFormat(
	response interface{},
	fromFormat string,
	toFormat string,
) (interface{}, error) {
	// If formats are the same, no conversion needed
	if fromFormat == toFormat {
		s.logger.Printf("No response conversion needed: %s -> %s", fromFormat, toFormat)
		return response, nil
	}

	s.logger.Printf("Converting response from %s to %s", fromFormat, toFormat)
	return s.converter.ConvertResponse(response, fromFormat, toFormat)
}

// extractModelFromBody extracts the model name from request body
func (s *Server) extractModelFromBody(body []byte) (string, error) {
	var req struct {
		Model string `json:"model"`
	}

	if err := json.Unmarshal(body, &req); err != nil {
		// Try to extract from other common field names
		var altReq struct {
			Prompt string `json:"prompt"`
		}
		if err := json.Unmarshal(body, &altReq); err == nil && altReq.Prompt != "" {
			return "generic", nil
		}
		return "", fmt.Errorf("failed to extract model from request body: %w", err)
	}

	return req.Model, nil
}

// extractModelFromMessages extracts model from messages array if not in root
func (s *Server) extractModelFromMessages(body []byte) string {
	var req struct {
		Messages []json.RawMessage `json:"messages"`
	}

	if err := json.Unmarshal(body, &req); err != nil {
		return ""
	}

	// Look for model in messages (some providers put it there)
	for _, msg := range req.Messages {
		var msgStruct struct {
			Model string `json:"model"`
		}
		if json.Unmarshal(msg, &msgStruct) == nil && msgStruct.Model != "" {
			return msgStruct.Model
		}
	}

	return ""
}

// detectFormatFromHeaders detects the request format from headers
func (s *Server) detectFormatFromHeaders(r *http.Request) string {
	// Check content type
	contentType := r.Header.Get("Content-Type")
	if strings.Contains(contentType, "application/json") {
		// Default to OpenAI for JSON
		return "openai"
	}

	// Check User-Agent for provider-specific patterns
	userAgent := r.Header.Get("User-Agent")
	if strings.Contains(userAgent, "anthropic") {
		return "anthropic"
	} else if strings.Contains(userAgent, "openai") {
		return "openai"
	} else if strings.Contains(userAgent, "gemini") || strings.Contains(userAgent, "google") {
		return "gemini"
	} else if strings.Contains(userAgent, "cohere") {
		return "cohere"
	}

	// Default to OpenAI
	return "openai"
}

// formatResponse converts response to JSON with proper headers
func (s *Server) formatResponse(w http.ResponseWriter, response interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if response != nil {
		if err := json.NewEncoder(w).Encode(response); err != nil {
			s.logger.Printf("Failed to encode response: %v", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
	}
}

// handleUniversal is a catch-all handler that routes to appropriate endpoints
func (s *Server) handleUniversal(w http.ResponseWriter, r *http.Request) {
	// Route based on path
	switch r.URL.Path {
	case "/v1/chat/completions", "/v1/completions":
		s.handleMessages(w, r)
	case "/v1/models":
		s.handleModels(w, r)
	case "/health":
		s.handleHealth(w, r)
	case "/ready":
		s.handleReady(w, r)
	default:
		// For unknown paths, try to handle as messages
		if r.Method == "POST" {
			s.handleMessages(w, r)
		} else {
			http.NotFound(w, r)
		}
	}
}