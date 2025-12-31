package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/llm-dialect-proxy/internal/circuitbreaker"
)

// TestProxy_Integration_ErrorHandling tests error propagation and handling
func TestProxy_Integration_ErrorHandling(t *testing.T) {
	// Create a mock upstream server that returns errors
	upstreamServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Simulate different error scenarios
		switch r.URL.Query().Get("error") {
		case "bad_request":
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "Bad request",
			})
		case "timeout":
			// Simulate timeout by delaying response
			time.Sleep(100 * time.Millisecond)
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]string{"response": "slow"})
		case "server_error":
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "Internal server error",
			})
		default:
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]string{"response": "OK"})
		}
	}))
	defer upstreamServer.Close()

	// Create proxy handler
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		// Forward to upstream
		upstreamReq, err := http.NewRequestWithContext(r.Context(), r.Method, upstreamServer.URL, r.Body)
		if err != nil {
			http.Error(w, "Failed to create request", http.StatusInternalServerError)
			return
		}

		// Copy headers
		upstreamReq.Header = r.Header.Clone()

		// Copy query params
		upstreamReq.URL.RawQuery = r.URL.RawQuery

		client := &http.Client{Timeout: 50 * time.Millisecond}
		resp, err := client.Do(upstreamReq)
		if err != nil {
			// Handle timeout and other errors
			if err == context.DeadlineExceeded {
				http.Error(w, "Upstream timeout", http.StatusGatewayTimeout)
				return
			}
			http.Error(w, "Failed to call upstream", http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()

		// Copy response back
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

	tests := []struct {
		name           string
		queryParam     string
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "Normal request",
			queryParam:     "",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Bad request from upstream",
			queryParam:     "error=bad_request",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Server error from upstream",
			queryParam:     "error=server_error",
			expectedStatus: http.StatusInternalServerError,
		},
		{
			name:           "Upstream timeout",
			queryParam:     "error=timeout",
			expectedStatus: http.StatusBadGateway, // Client timeout results in BadGateway
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := testServer.URL + "/v1/chat/completions"
			if tt.queryParam != "" {
				url += "?" + tt.queryParam
			}

			req, _ := http.NewRequest("POST", url, bytes.NewBufferString(`{"model":"test"}`))
			req.Header.Set("Content-Type", "application/json")

			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatalf("Request failed: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, resp.StatusCode)
			}
		})
	}
}

// TestProxy_Integration_CircuitBreaker tests circuit breaker integration
func TestProxy_Integration_CircuitBreaker(t *testing.T) {
	// Track request count
	requestCount := 0

	// Create a mock upstream server
	upstreamServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		// Fail first 3 requests
		if requestCount <= 3 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		// Succeed after
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"response": "success"})
	}))
	defer upstreamServer.Close()

	// Create circuit breaker
	cb := circuitbreaker.NewCircuitBreaker("test", circuitbreaker.Config{
		MaxRequests: 1,
		Interval:    0,
		Timeout:     100 * time.Millisecond,
		ReadyToTrip: func(counts circuitbreaker.Counts) bool {
			return counts.ConsecutiveFailures >= 2
		},
	})

	// Create proxy handler with circuit breaker
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		// Execute request through circuit breaker
		_, err := cb.Execute(func() (interface{}, error) {
			resp, err := http.Post(upstreamServer.URL, "application/json", r.Body)
			if err != nil {
				return nil, err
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

			return nil, nil
		})

		if err != nil {
			if err == circuitbreaker.ErrOpenState {
				http.Error(w, "Circuit breaker is open", http.StatusServiceUnavailable)
			} else {
				http.Error(w, "Request failed", http.StatusBadGateway)
			}
		}
	})

	testServer := httptest.NewServer(mux)
	defer testServer.Close()

	// Send requests
	var failures int
	for i := 0; i < 5; i++ {
		resp, err := http.Post(testServer.URL+"/v1/chat/completions", "application/json",
			bytes.NewBufferString(`{"model":"test"}`))
		if err != nil {
			t.Fatalf("Request %d failed: %v", i, err)
		}
		resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			failures++
		}
		time.Sleep(10 * time.Millisecond)
	}

	// Should have failures due to circuit breaker opening
	if failures < 2 {
		t.Errorf("Expected at least 2 failures due to circuit breaker, got %d", failures)
	}

	// Wait for circuit breaker to half-open
	time.Sleep(120 * time.Millisecond)

	// Should succeed now
	resp, err := http.Post(testServer.URL+"/v1/chat/completions", "application/json",
		bytes.NewBufferString(`{"model":"test"}`))
	if err != nil {
		t.Fatalf("Final request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected success after circuit breaker recovery, got %d", resp.StatusCode)
	}
}

// TestProxy_Integration_ConcurrentRequests tests concurrent request handling
func TestProxy_Integration_ConcurrentRequests(t *testing.T) {
	// Track concurrent requests
	concurrent := 0
	maxConcurrent := 0

	upstreamServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		concurrent++
		if concurrent > maxConcurrent {
			maxConcurrent = concurrent
		}
		defer func() { concurrent-- }()

		// Small delay to increase chance of overlap
		time.Sleep(10 * time.Millisecond)

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"request_id": r.Header.Get("X-Request-ID"),
			"model":      "gpt-4",
		})
	}))
	defer upstreamServer.Close()

	// Create proxy handler
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		upstreamReq, _ := http.NewRequest(r.Method, upstreamServer.URL, r.Body)
		upstreamReq.Header = r.Header.Clone()

		client := &http.Client{}
		resp, err := client.Do(upstreamReq)
		if err != nil {
			http.Error(w, "Failed to call upstream", http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()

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

	// Send concurrent requests
	numRequests := 10
	results := make(chan error, numRequests)

	for i := 0; i < numRequests; i++ {
		go func(id int) {
			body := fmt.Sprintf(`{"model":"test","messages":[{"role":"user","content":"hello %d"}]}`, id)
			resp, err := http.Post(testServer.URL+"/v1/chat/completions",
				"application/json", bytes.NewBufferString(body))
			if err != nil {
				results <- err
				return
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				results <- fmt.Errorf("unexpected status: %d", resp.StatusCode)
				return
			}

			results <- nil
		}(i)
	}

	// Collect results
	for i := 0; i < numRequests; i++ {
		if err := <-results; err != nil {
			t.Errorf("Concurrent request failed: %v", err)
		}
	}

	// Verify we handled concurrent requests
	if maxConcurrent < 3 {
		t.Errorf("Expected concurrent requests, max was %d", maxConcurrent)
	}
}

// TestProxy_Integration_Headers tests header forwarding and preservation
func TestProxy_Integration_Headers(t *testing.T) {
	var receivedHeaders map[string][]string

	upstreamServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Store received headers
		receivedHeaders = make(map[string][]string)
		for key, values := range r.Header {
			receivedHeaders[key] = values
		}

		w.Header().Set("X-Upstream-Response", "test-value")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"status": "ok",
			"debug":  fmt.Sprintf("Received %d headers", len(receivedHeaders)),
		})
	}))
	defer upstreamServer.Close()

	// Create proxy handler that adds/removes certain headers
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		upstreamReq, err := http.NewRequest(r.Method, upstreamServer.URL, r.Body)
		if err != nil {
			http.Error(w, "Failed to create request", http.StatusInternalServerError)
			return
		}

		// Copy all headers
		upstreamReq.Header = r.Header.Clone()

		// Add proxy-specific headers
		upstreamReq.Header.Set("X-Forwarded-For", "192.168.1.100")
		upstreamReq.Header.Set("X-Proxy-ID", "proxy-test")

		client := &http.Client{}
		resp, err := client.Do(upstreamReq)
		if err != nil {
			http.Error(w, "Failed to call upstream", http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()

		// Copy response headers
		for key, values := range resp.Header {
			for _, value := range values {
				w.Header().Add(key, value)
			}
		}

		// Add proxy response headers
		w.Header().Set("X-Proxy-Response", "success")
		w.WriteHeader(resp.StatusCode)
		io.Copy(w, resp.Body)
	})

	testServer := httptest.NewServer(mux)
	defer testServer.Close()

	// Create request with custom headers
	req, err := http.NewRequest("POST", testServer.URL+"/v1/chat/completions",
		bytes.NewBufferString(`{"model":"test"}`))
	if err != nil {
		t.Fatal(err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer test-token")
	req.Header.Set("X-Custom-Header", "custom-value")
	req.Header.Set("X-Request-ID", "req-123")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	// Helper function to get header value safely
	getHeader := func(headers map[string][]string, key string) string {
		if values, ok := headers[key]; ok && len(values) > 0 {
			return values[0]
		}
		return ""
	}

	// Verify headers received upstream
	if getHeader(receivedHeaders, "Authorization") != "Bearer test-token" {
		t.Error("Authorization header not forwarded")
	}
	if getHeader(receivedHeaders, "X-Custom-Header") != "custom-value" {
		t.Error("Custom header not forwarded")
	}
	if getHeader(receivedHeaders, "X-Forwarded-For") != "192.168.1.100" {
		t.Error("X-Forwarded-For header not added")
	}
	if getHeader(receivedHeaders, "X-Proxy-Id") != "proxy-test" {
		t.Errorf("X-Proxy-ID header not added, got: %s", getHeader(receivedHeaders, "X-Proxy-Id"))
	}

	// Verify response headers
	if resp.Header.Get("X-Upstream-Response") != "test-value" {
		t.Error("X-Upstream-Response header not returned")
	}
	if resp.Header.Get("X-Proxy-Response") != "success" {
		t.Error("X-Proxy-Response header not added")
	}
}

// TestProxy_Integration_RequestBodyStreaming tests large request body handling
func TestProxy_Integration_RequestBodyStreaming(t *testing.T) {
	var receivedBody []byte

	upstreamServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var err error
		receivedBody, err = io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Failed to read body", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "Received %d", len(receivedBody))
	}))
	defer upstreamServer.Close()

	// Create proxy handler
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		upstreamReq, err := http.NewRequest(r.Method, upstreamServer.URL, r.Body)
		if err != nil {
			http.Error(w, "Failed to create request", http.StatusInternalServerError)
			return
		}

		upstreamReq.Header = r.Header.Clone()
		client := &http.Client{}
		resp, err := client.Do(upstreamReq)
		if err != nil {
			http.Error(w, "Failed to call upstream", http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()

		w.WriteHeader(resp.StatusCode)
		io.Copy(w, resp.Body)
	})

	testServer := httptest.NewServer(mux)
	defer testServer.Close()

	// Test with different body sizes
	sizes := []int{0, 100, 1024, 10240, 102400} // 0, 100B, 1KB, 10KB, 100KB

	for _, size := range sizes {
		t.Run(fmt.Sprintf("BodySize_%dB", size), func(t *testing.T) {
			body := strings.Repeat("x", size)
			reqBody := fmt.Sprintf(`{"model":"test","messages":[{"role":"user","content":"%s"}]}`, body)

			resp, err := http.Post(testServer.URL+"/v1/chat/completions",
				"application/json", bytes.NewBufferString(reqBody))
			if err != nil {
				t.Fatalf("Request failed: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				t.Errorf("Expected status 200, got %d", resp.StatusCode)
			}

			respBody, _ := io.ReadAll(resp.Body)
			expected := fmt.Sprintf("Received %d", len(reqBody))
			if string(respBody) != expected {
				t.Errorf("Expected %q, got %q", expected, string(respBody))
			}
		})
	}
}