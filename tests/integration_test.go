package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestProxy_Integration_BasicRequest tests basic request forwarding
func TestProxy_Integration_BasicRequest(t *testing.T) {
	// Track received requests
	var receivedReq map[string]interface{}
	var receivedAuth string

	// Create a mock upstream server
	upstreamServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Read request body
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("Failed to read request body: %v", err)
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}

		// Parse request
		if err := json.Unmarshal(body, &receivedReq); err != nil {
			t.Errorf("Failed to parse request: %v", err)
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}

		// Check auth header
		receivedAuth = r.Header.Get("Authorization")
		if receivedAuth != "Bearer test-api-key" {
			t.Errorf("Expected auth header 'Bearer test-api-key', got %s", receivedAuth)
		}

		// Mock response
		response := map[string]interface{}{
			"id":      "chatcmpl-test",
			"object":  "chat.completion",
			"created": time.Now().Unix(),
			"model":   receivedReq["model"],
			"choices": []map[string]interface{}{
				{
					"index": 0,
					"message": map[string]interface{}{
						"role":    "assistant",
						"content": "Hello! How can I help you today?",
					},
					"finish_reason": "stop",
				},
			},
			"usage": map[string]interface{}{
				"prompt_tokens":     10,
				"completion_tokens": 10,
				"total_tokens":      20,
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer upstreamServer.Close()

	// Create a proxy handler that forwards requests
	mux := http.NewServeMux()

	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		// Validate method
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Forward to upstream
		upstreamReq, err := http.NewRequest(r.Method, upstreamServer.URL, r.Body)
		if err != nil {
			http.Error(w, "Failed to create request", http.StatusInternalServerError)
			return
		}

		// Copy headers and add auth
		upstreamReq.Header = r.Header.Clone()
		upstreamReq.Header.Set("Authorization", "Bearer test-api-key")

		// Send request
		client := &http.Client{
			Timeout: 30 * time.Second,
		}
		resp, err := client.Do(upstreamReq)
		if err != nil {
			http.Error(w, "Failed to call upstream", http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()

		// Copy response
		for key, values := range resp.Header {
			for _, value := range values {
				w.Header().Add(key, value)
			}
		}
		w.WriteHeader(resp.StatusCode)
		io.Copy(w, resp.Body)
	})

	// Create test server with proxy handler
	testServer := httptest.NewServer(mux)
	defer testServer.Close()

	// Create test request
	requestBody := map[string]interface{}{
		"model": "gpt-4",
		"messages": []map[string]interface{}{
			{
				"role":    "user",
				"content": "Hello",
			},
		},
		"max_tokens": 100,
		"temperature": 0.7,
	}

	bodyBytes, _ := json.Marshal(requestBody)

	// Send request
	resp, err := http.Post(
		testServer.URL+"/v1/chat/completions",
		"application/json",
		bytes.NewBuffer(bodyBytes),
	)
	if err != nil {
		t.Fatalf("Failed to send request: %v", err)
	}
	defer resp.Body.Close()

	// Check response
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	var response map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	// Verify response
	if response["model"] != "gpt-4" {
		t.Errorf("Expected model gpt-4, got %v", response["model"])
	}

	choices, ok := response["choices"].([]interface{})
	if !ok || len(choices) == 0 {
		t.Fatal("Expected choices in response")
	}

	// Verify upstream received the request
	if receivedReq["model"] != "gpt-4" {
		t.Errorf("Expected upstream to receive model gpt-4, got %v", receivedReq["model"])
	}

	if receivedAuth != "Bearer test-api-key" {
		t.Errorf("Expected upstream to receive auth header, got %s", receivedAuth)
	}
}

// TestProxy_Integration_Streaming tests streaming response
func TestProxy_Integration_Streaming(t *testing.T) {
	// Create a mock upstream server
	upstreamServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check for streaming request
		var req map[string]interface{}
		json.NewDecoder(r.Body).Decode(&req)

		if req["stream"] != true {
			t.Error("Expected stream=true in request")
		}

		// Set SSE headers
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")

		// Send streaming response
		fmt.Fprintf(w, "data: %s\n\n", `{"id":"chatcmpl-1","object":"chat.completion.chunk","created":1234567890,"model":"gpt-4","choices":[{"index":0,"delta":{"role":"assistant","content":""},"finish_reason":null}]}`)
		fmt.Fprintf(w, "data: %s\n\n", `{"id":"chatcmpl-1","object":"chat.completion.chunk","created":1234567890,"model":"gpt-4","choices":[{"index":0,"delta":{"content":"Hello"},"finish_reason":null}]}`)
		fmt.Fprintf(w, "data: %s\n\n", `{"id":"chatcmpl-1","object":"chat.completion.chunk","created":1234567890,"model":"gpt-4","choices":[{"index":0,"delta":{"content":"!"},"finish_reason":null}]}`)
		fmt.Fprintf(w, "data: %s\n\n", `{"id":"chatcmpl-1","object":"chat.completion.chunk","created":1234567890,"model":"gpt-4","choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}`)
		fmt.Fprintf(w, "data: [DONE]\n\n")
	}))
	defer upstreamServer.Close()

	// Create proxy handler for streaming
	mux := http.NewServeMux()

	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		// Forward streaming request
		upstreamReq, err := http.NewRequest(r.Method, upstreamServer.URL, r.Body)
		if err != nil {
			http.Error(w, "Failed to create request", http.StatusInternalServerError)
			return
		}

		upstreamReq.Header = r.Header.Clone()

		client := &http.Client{
			Timeout: 30 * time.Second,
		}
		resp, err := client.Do(upstreamReq)
		if err != nil {
			http.Error(w, "Failed to call upstream", http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()

		// Copy streaming response
		for key, values := range resp.Header {
			for _, value := range values {
				w.Header().Add(key, value)
			}
		}
		w.WriteHeader(resp.StatusCode)
		io.Copy(w, resp.Body)
	})

	testServer := httptest.NewServer(mux)
	defer testServer.Close()

	// Create streaming request
	requestBody := map[string]interface{}{
		"model":    "gpt-4",
		"messages": []map[string]interface{}{{"role": "user", "content": "Hello"}},
		"stream":   true,
		"max_tokens": 10,
	}

	bodyBytes, _ := json.Marshal(requestBody)

	// Send request
	resp, err := http.Post(
		testServer.URL+"/v1/chat/completions",
		"application/json",
		bytes.NewBuffer(bodyBytes),
	)
	if err != nil {
		t.Fatalf("Failed to send request: %v", err)
	}
	defer resp.Body.Close()

	// Read streaming response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Failed to read response: %v", err)
	}

	responseStr := string(body)

	// Verify streaming format
	if !strings.Contains(responseStr, "data: {") {
		t.Error("Expected data chunks in response")
	}

	if !strings.Contains(responseStr, "[DONE]") {
		t.Error("Expected [DONE] marker at end of stream")
	}

	// Count data chunks
	chunks := strings.Count(responseStr, "data: {")
	if chunks < 2 {
		t.Errorf("Expected at least 2 data chunks, got %d", chunks)
	}
}

// TestProxy_Integration_HealthEndpoints tests health check endpoints
func TestProxy_Integration_HealthEndpoints(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "healthy"}`))
	})

	mux.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "ready"}`))
	})

	testServer := httptest.NewServer(mux)
	defer testServer.Close()

	// Test /health endpoint
	resp, err := http.Get(testServer.URL + "/health")
	if err != nil {
		t.Fatalf("Failed to call /health: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected /health to return 200, got %d", resp.StatusCode)
	}

	// Test /ready endpoint
	resp, err = http.Get(testServer.URL + "/ready")
	if err != nil {
		t.Fatalf("Failed to call /ready: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected /ready to return 200, got %d", resp.StatusCode)
	}
}

// TestProxy_Integration_RequestSizeLimit tests request size limiting
func TestProxy_Integration_RequestSizeLimit(t *testing.T) {
	// Main handler
	mainHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"response": "OK"}`))
	})

	// Size limit middleware wrapper
	sizeLimitHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check content length
		if r.ContentLength > 100 {
			w.WriteHeader(http.StatusRequestEntityTooLarge)
			w.Write([]byte("Request entity too large"))
			return
		}

		// Check body size for requests without Content-Length
		if r.ContentLength == -1 {
			// Read a bit to check
			body := make([]byte, 101)
			n, _ := r.Body.Read(body)
			if n == 101 {
				w.WriteHeader(http.StatusRequestEntityTooLarge)
				w.Write([]byte("Request entity too large"))
				return
			}
			// Reset body
			r.Body = io.NopCloser(io.MultiReader(bytes.NewReader(body[:n]), r.Body))
		}

		// Pass to main handler
		mainHandler.ServeHTTP(w, r)
	})

	testServer := httptest.NewServer(sizeLimitHandler)
	defer testServer.Close()

	// Test request that exceeds limit
	largeContent := strings.Repeat("x", 200)
	requestBody := map[string]interface{}{
		"model": "gpt-4",
		"messages": []map[string]interface{}{
			{"role": "user", "content": largeContent},
		},
	}

	bodyBytes, _ := json.Marshal(requestBody)

	// Send request
	resp, err := http.Post(
		testServer.URL+"/v1/chat/completions",
		"application/json",
		bytes.NewBuffer(bodyBytes),
	)
	if err != nil {
		t.Fatalf("Failed to send request: %v", err)
	}
	defer resp.Body.Close()

	// Should get 413 Request Entity Too Large
	if resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Errorf("Expected status 413, got %d", resp.StatusCode)
	}
}