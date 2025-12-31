package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Config holds the configuration for the proxy
type Config struct {
	Server ServerConfig   `json:"server"`
	Routes []RouteConfig  `json:"routes"`
}

// ServerConfig holds HTTP server configuration
type ServerConfig struct {
	Host         string        `json:"host"`
	Port         int           `json:"port"`
	ReadTimeout  time.Duration `json:"read_timeout"`
	WriteTimeout time.Duration `json:"write_timeout"`
	MaxBodySize  int64         `json:"max_body_size"`  // Maximum request body size in bytes
}

// RouteConfig holds routing configuration for different models
type RouteConfig struct {
	ModelPattern     string `json:"model_pattern"`      // Regex or wildcard (e.g., "gpt-*", "*")
	DestinationURL   string `json:"destination_url"`    // Target provider URL
	APIKey           string `json:"api_key"`            // "passthrough" or actual key
	ModelMapping     string `json:"model_mapping"`      // How to transform model name
	UpstreamFormat   string `json:"upstream_format"`    // Format of incoming requests
	DownstreamFormat string `json:"downstream_format"`  // Format to send to downstream
}

// LoadConfigFromFile loads configuration from a YAML or JSON file
func LoadConfigFromFile(configFile string) (*Config, error) {
	data, err := os.ReadFile(configFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config

	// Try YAML first
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		// If YAML fails, try JSON
		if jsonErr := json.Unmarshal(data, &cfg); jsonErr != nil {
			return nil, fmt.Errorf("failed to parse config file as YAML (%v) or JSON (%v)", err, jsonErr)
		}
	}

	return &cfg, nil
}

// LoadConfig loads configuration from environment variables and returns a Config
func LoadConfig() *Config {
	cfg := &Config{
		Server: ServerConfig{
			Host:         getEnvOrDefault("PROXY_HOST", "0.0.0.0"),
			Port:         getEnvIntOrDefault("PROXY_PORT", 8080),
			ReadTimeout:  getEnvDurationOrDefault("PROXY_READ_TIMEOUT", 30*time.Second),
			WriteTimeout: getEnvDurationOrDefault("PROXY_WRITE_TIMEOUT", 30*time.Second),
			MaxBodySize:  getEnvInt64OrDefault("PROXY_MAX_BODY_SIZE", 10*1024*1024), // Default 10MB
		},
		Routes: parseRoutesFromEnv(),
	}

	return cfg
}

// parseRoutesFromEnv parses routes from ROUTES environment variable
// Format: ROUTES="pattern1::url1::key1::mapping1::upstream1::downstream1;pattern2::url2::..."
func parseRoutesFromEnv() []RouteConfig {
	routesStr := os.Getenv("ROUTES")
	if routesStr == "" {
		// Default route for OpenRouter
		return []RouteConfig{
			{
				ModelPattern:     "*",
				DestinationURL:   "https://openrouter.ai/api/v1",
				APIKey:           "passthrough",
				ModelMapping:     "{model}",
				UpstreamFormat:   "openai",
				DownstreamFormat: "openai",
			},
		}
	}

	var routes []RouteConfig
	routeDefs := strings.Split(routesStr, ";")

	for _, routeDef := range routeDefs {
		if routeDef == "" {
			continue
		}

		parts := strings.Split(routeDef, "::")
		if len(parts) < 6 {
			continue
		}

		routes = append(routes, RouteConfig{
			ModelPattern:     parts[0],
			DestinationURL:   parts[1],
			APIKey:           parts[2],
			ModelMapping:     parts[3],
			UpstreamFormat:   parts[4],
			DownstreamFormat: parts[5],
		})
	}

	return routes
}

// getEnvOrDefault returns environment variable value or default
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvIntOrDefault returns environment variable as int or default
func getEnvIntOrDefault(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := parseInt(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// getEnvDurationOrDefault returns environment variable as duration or default
func getEnvDurationOrDefault(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}

// getEnvInt64OrDefault returns environment variable as int64 or default
func getEnvInt64OrDefault(key string, defaultValue int64) int64 {
	if value := os.Getenv(key); value != "" {
		if intValue, err := parseInt64(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// parseInt parses string to int with error handling
func parseInt(s string) (int, error) {
	var result int
	_, err := fmt.Sscanf(s, "%d", &result)
	return result, err
}

// parseInt64 parses string to int64 with error handling
func parseInt64(s string) (int64, error) {
	var result int64
	_, err := fmt.Sscanf(s, "%d", &result)
	return result, err
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("invalid port number: %d", c.Server.Port)
	}

	if c.Server.MaxBodySize < 0 {
		return fmt.Errorf("max body size cannot be negative: %d", c.Server.MaxBodySize)
	}

	if len(c.Routes) == 0 {
		return fmt.Errorf("at least one route must be configured")
	}

	for i, route := range c.Routes {
		if route.ModelPattern == "" {
			return fmt.Errorf("route %d: model pattern cannot be empty", i)
		}
		if route.DestinationURL == "" {
			return fmt.Errorf("route %d: destination URL cannot be empty", i)
		}
		if route.UpstreamFormat == "" {
			return fmt.Errorf("route %d: upstream format cannot be empty", i)
		}
		if route.DownstreamFormat == "" {
			return fmt.Errorf("route %d: downstream format cannot be empty", i)
		}
	}

	return nil
}