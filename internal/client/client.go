package client

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

// ProviderClient is a generic HTTP client wrapper for any LLM provider
type ProviderClient struct {
	client     *http.Client
	baseURL    string
	apiKey     string
	timeout    time.Duration
	headers    map[string]string
	logger     *log.Logger
	userAgent  string
}

// NewProviderClient creates a new provider client
func NewProviderClient(baseURL, apiKey string, timeout time.Duration) *ProviderClient {
	return &ProviderClient{
		client: &http.Client{
			Timeout: timeout,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     90 * time.Second,
				DisableCompression:  false,
			},
		},
		baseURL:   baseURL,
		apiKey:    apiKey,
		timeout:   timeout,
		headers:   make(map[string]string),
		logger:    log.New(os.Stdout, "[client] ", log.LstdFlags),
		userAgent: "llm-dialect-proxy/1.0",
	}
}

// SetHeader sets a default header for all requests
func (c *ProviderClient) SetHeader(key, value string) {
	c.headers[key] = value
}

// SetUserAgent sets the User-Agent header
func (c *ProviderClient) SetUserAgent(userAgent string) {
	c.userAgent = userAgent
}

// SendRequest sends a non-streaming HTTP request to the provider
func (c *ProviderClient) SendRequest(
	ctx context.Context,
	endpoint string,
	body []byte,
	headers map[string]string,
) (*http.Response, error) {
	// Build the full URL
	url := c.baseURL
	if endpoint != "" {
		if url[len(url)-1:] == "/" {
			url += endpoint[1:]
		} else {
			url += "/" + endpoint
		}
	}

	// Create request
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	c.setRequestHeaders(req, headers)

	// Log request (without sensitive data)
	c.logger.Printf("Sending request to %s (endpoint: %s)", c.baseURL, endpoint)

	// Send request
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}

	// Check for non-2xx status codes
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer resp.Body.Close()

		// Read error body for logging
		errorBody, _ := io.ReadAll(resp.Body)
		c.logger.Printf("Request failed with status %d: %s", resp.StatusCode, string(errorBody))

		return nil, fmt.Errorf("provider returned status %d: %s", resp.StatusCode, string(errorBody))
	}

	c.logger.Printf("Request successful: status %d", resp.StatusCode)
	return resp, nil
}

// SendStreamRequest sends a streaming HTTP request to the provider
func (c *ProviderClient) SendStreamRequest(
	ctx context.Context,
	endpoint string,
	body []byte,
	headers map[string]string,
) (io.ReadCloser, error) {
	// Build the full URL
	url := c.baseURL
	if endpoint != "" {
		if url[len(url)-1:] == "/" {
			url += endpoint[1:]
		} else {
			url += "/" + endpoint
		}
	}

	// Create request
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create streaming request: %w", err)
	}

	// Set headers
	c.setRequestHeaders(req, headers)

	// Log request
	c.logger.Printf("Sending streaming request to %s (endpoint: %s)", c.baseURL, endpoint)

	// Send request
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send streaming request: %w", err)
	}

	// Check for non-2xx status codes
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer resp.Body.Close()

		errorBody, _ := io.ReadAll(resp.Body)
		c.logger.Printf("Streaming request failed with status %d: %s", resp.StatusCode, string(errorBody))

		return nil, fmt.Errorf("provider returned status %d: %s", resp.StatusCode, string(errorBody))
	}

	c.logger.Printf("Streaming request successful: status %d", resp.StatusCode)
	return resp.Body, nil
}

// SendGetRequest sends a GET request (useful for model lists, health checks, etc.)
func (c *ProviderClient) SendGetRequest(
	ctx context.Context,
	endpoint string,
	headers map[string]string,
) (*http.Response, error) {
	// Build the full URL
	url := c.baseURL
	if endpoint != "" {
		if url[len(url)-1:] == "/" {
			url += endpoint[1:]
		} else {
			url += "/" + endpoint
		}
	}

	// Create request
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create GET request: %w", err)
	}

	// Set headers
	c.setRequestHeaders(req, headers)

	// Log request
	c.logger.Printf("Sending GET request to %s (endpoint: %s)", c.baseURL, endpoint)

	// Send request
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send GET request: %w", err)
	}

	// Check for non-2xx status codes
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer resp.Body.Close()

		errorBody, _ := io.ReadAll(resp.Body)
		c.logger.Printf("GET request failed with status %d: %s", resp.StatusCode, string(errorBody))

		return nil, fmt.Errorf("provider returned status %d: %s", resp.StatusCode, string(errorBody))
	}

	c.logger.Printf("GET request successful: status %d", resp.StatusCode)
	return resp, nil
}

// setRequestHeaders sets all necessary headers for the request
func (c *ProviderClient) setRequestHeaders(req *http.Request, customHeaders map[string]string) {
	// Set default headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Accept-Encoding", "gzip, deflate")

	// Set API key if provided
	if c.apiKey != "" {
		// Try different auth header patterns based on common provider patterns
		if c.isOpenAIStyle() {
			req.Header.Set("Authorization", "Bearer "+c.apiKey)
		} else if c.isAnthropicStyle() {
			req.Header.Set("x-api-key", c.apiKey)
			req.Header.Set("anthropic-version", "2023-06-01")
		} else if c.isGeminiStyle() {
			req.Header.Set("x-goog-api-key", c.apiKey)
		} else {
			// Default to Bearer token
			req.Header.Set("Authorization", "Bearer "+c.apiKey)
		}
	}

	// Set provider-specific default headers
	c.setProviderSpecificHeaders(req)

	// Override with custom headers
	for key, value := range customHeaders {
		req.Header.Set(key, value)
	}

	// Set global default headers (lowest priority)
	for key, value := range c.headers {
		if _, exists := req.Header[key]; !exists {
			req.Header.Set(key, value)
		}
	}
}

// setProviderSpecificHeaders sets headers specific to certain providers
func (c *ProviderClient) setProviderSpecificHeaders(req *http.Request) {
	// OpenAI-specific headers
	if c.isOpenAIStyle() {
		req.Header.Set("OpenAI-Organization", "")
	}

	// Anthropic-specific headers already set in API key section

	// Gemini-specific headers
	if c.isGeminiStyle() {
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
	}

	// Cohere-specific headers
	if c.isCohereStyle() {
		req.Header.Set("Cohere-Version", "2022-12-06")
	}
}

// isOpenAIStyle checks if the client is configured for OpenAI-style APIs
func (c *ProviderClient) isOpenAIStyle() bool {
	return containsString(c.baseURL, "openai.com") ||
		containsString(c.baseURL, "openrouter.ai") ||
		containsString(c.baseURL, "api.openai.com")
}

// isAnthropicStyle checks if the client is configured for Anthropic APIs
func (c *ProviderClient) isAnthropicStyle() bool {
	return containsString(c.baseURL, "anthropic.com") ||
		containsString(c.baseURL, "api.anthropic.com")
}

// isGeminiStyle checks if the client is configured for Gemini APIs
func (c *ProviderClient) isGeminiStyle() bool {
	return containsString(c.baseURL, "generativelanguage.googleapis.com") ||
		containsString(c.baseURL, "googleapis.com")
}

// isCohereStyle checks if the client is configured for Cohere APIs
func (c *ProviderClient) isCohereStyle() bool {
	return containsString(c.baseURL, "cohere.com") ||
		containsString(c.baseURL, "api.cohere.ai")
}

// GetTimeout returns the configured timeout
func (c *ProviderClient) GetTimeout() time.Duration {
	return c.timeout
}

// GetBaseURL returns the configured base URL
func (c *ProviderClient) GetBaseURL() string {
	return c.baseURL
}

// HasAPIKey checks if an API key is configured
func (c *ProviderClient) HasAPIKey() bool {
	return c.apiKey != ""
}

// SetTimeout updates the client timeout
func (c *ProviderClient) SetTimeout(timeout time.Duration) {
	c.timeout = timeout
	c.client.Timeout = timeout
}

// HealthCheck performs a simple health check against the provider
func (c *ProviderClient) HealthCheck(ctx context.Context) error {
	// Try a simple GET request to the base URL or models endpoint
	endpoint := "models"
	if c.isCohereStyle() {
		endpoint = "models"
	} else if c.isGeminiStyle() {
		endpoint = "models"
	} else if c.isAnthropicStyle() {
		// Anthropic doesn't have a public models endpoint, so we'll just check connectivity
		endpoint = ""
	}

	resp, err := c.SendGetRequest(ctx, endpoint, nil)
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}
	defer resp.Body.Close()

	c.logger.Printf("Health check successful for %s", c.baseURL)
	return nil
}

// containsString checks if a string contains a substring
func containsString(s, substr string) bool {
	return len(s) >= len(substr) &&
		(s == substr ||
		 (len(s) > len(substr) &&
		  (s[:len(substr)] == substr ||
		   s[len(s)-len(substr):] == substr ||
		   findSubstring(s, substr))))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}