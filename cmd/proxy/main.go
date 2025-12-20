package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/llm-dialect-proxy/internal/config"
	"github.com/llm-dialect-proxy/internal/proxy"
)

// Version and build information
var (
	Version   = "1.0.0"
	BuildTime = "unknown"
	GitCommit = "unknown"
)

func main() {
	// Parse command line flags
	var (
		configFile = flag.String("config", "", "Path to configuration file (optional)")
		version    = flag.Bool("version", false, "Show version information and exit")
		help       = flag.Bool("help", false, "Show help information and exit")
	)
	flag.Parse()

	if *help {
		showHelp()
		return
	}

	if *version {
		showVersion()
		return
	}

	// Setup logging
	logger := log.New(os.Stdout, "[llm-proxy] ", log.LstdFlags)

	logger.Printf("Starting LLM Dialect Proxy v%s (commit: %s, built: %s)",
		Version, GitCommit, BuildTime)

	// Load configuration
	cfg, err := loadConfiguration(*configFile)
	if err != nil {
		logger.Fatalf("Failed to load configuration: %v", err)
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		logger.Fatalf("Invalid configuration: %v", err)
	}

	logger.Printf("Configuration loaded successfully")
	logger.Printf("Server will listen on %s:%d", cfg.Server.Host, cfg.Server.Port)
	logger.Printf("Configured %d routing rules", len(cfg.Routes))

	// Create proxy server
	server, err := proxy.NewServer(cfg)
	if err != nil {
		logger.Fatalf("Failed to create server: %v", err)
	}

	// Setup graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start server in a goroutine
	errChan := make(chan error, 1)
	go func() {
		logger.Println("Starting server...")
		if err := server.Start(ctx); err != nil {
			errChan <- err
		}
	}()

	// Wait for signal or error
	select {
	case sig := <-sigChan:
		logger.Printf("Received signal: %v", sig)
		logger.Println("Shutting down gracefully...")

		// Cancel context to trigger shutdown
		cancel()

		// Wait for server to stop
		if err := server.Stop(context.Background()); err != nil {
			logger.Printf("Error during shutdown: %v", err)
		}

		logger.Println("Server stopped")

	case err := <-errChan:
		logger.Fatalf("Server failed: %v", err)
	}
}

// loadConfiguration loads configuration from file or environment
func loadConfiguration(configFile string) (*config.Config, error) {
	// Check if CONFIG_FILE environment variable is set
	if configFile == "" {
		configFile = os.Getenv("CONFIG_FILE")
	}

	if configFile != "" {
		// Load from file
		return config.LoadConfigFromFile(configFile)
	}

	// Load from environment variables
	return config.LoadConfig(), nil
}

// showHelp displays help information
func showHelp() {
	fmt.Printf(`LLM Dialect Proxy v%s

A universal proxy that translates between different LLM API formats.

USAGE:
    proxy [OPTIONS]

OPTIONS:
    -config string    Path to configuration file (optional)
    -version          Show version information and exit
    -help             Show this help message and exit

ENVIRONMENT VARIABLES:
    PROXY_HOST         Server host (default: 0.0.0.0)
    PROXY_PORT         Server port (default: 8080)
    PROXY_READ_TIMEOUT  Request read timeout (default: 30s)
    PROXY_WRITE_TIMEOUT Request write timeout (default: 30s)
    ROUTES            Routing configuration (see below)

ROUTES FORMAT:
    ROUTES="pattern1::url1::key1::mapping1::upstream1::downstream1;pattern2::url2::..."

    Fields:
    - pattern: Model pattern (e.g., "gpt-*", "claude-*", "*")
    - url: Destination URL (e.g., "https://api.openai.com/v1")
    - key: API key handling ("passthrough", "ignored", or actual key)
    - mapping: Model name mapping (e.g., "{model}", "gpt-4", "claude-3-sonnet")
    - upstream: Target format (openai, anthropic, gemini, cohere, generic)
    - downstream: Source format (openai, anthropic, gemini, cohere, generic, auto)

EXAMPLES:
    # Simple OpenRouter proxy
    export ROUTES="*::https://openrouter.ai/api/v1::passthrough::{model}::openai::openai"
    proxy

    # Multi-provider routing
    export ROUTES="gpt-*::https://api.openai.com/v1::${OPENAI_API_KEY}::{model}::openai::openai;claude-*::https://api.anthropic.com/v1::${ANTHROPIC_API_KEY}::{model}::anthropic::anthropic"
    proxy

    # Format conversion (OpenAI format to Anthropic)
    export ROUTES="claude-*::https://api.anthropic.com/v1::${ANTHROPIC_API_KEY}::claude-3-sonnet::anthropic::openai"
    proxy

ENDPOINTS:
    /v1/chat/completions    Chat completion endpoint
    /v1/completions        Text completion endpoint
    /v1/models            List available models
    /health               Health check
    /ready                Readiness check

FEATURES:
    - Universal format translation between any LLM APIs
    - Pattern-based routing to multiple providers
    - Streaming support
    - Stateless design for horizontal scaling
    - Automatic format detection
    - Environment-based configuration
    - Graceful shutdown

For more information, visit: https://github.com/your-org/llm-dialect-proxy
`, Version)
}

// showVersion displays version information
func showVersion() {
	fmt.Printf("LLM Dialect Proxy %s\n", Version)
	fmt.Printf("Git Commit: %s\n", GitCommit)
	fmt.Printf("Built: %s\n", BuildTime)
}