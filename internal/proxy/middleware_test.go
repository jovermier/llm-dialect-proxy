package proxy

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/llm-dialect-proxy/internal/config"
)

// MockHandler is a simple handler that returns the request body
func mockHandler(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	w.WriteHeader(http.StatusOK)
	w.Write(body)
}

func TestRequestSizeLimitMiddleware(t *testing.T) {
	tests := []struct {
		name           string
		maxBodySize    int64
		contentLength  string
		body           string
		expectedStatus int
	}{
		{
			name:           "Request within limit",
			maxBodySize:    1024,
			contentLength:  "100",
			body:           strings.Repeat("x", 100),
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Request exceeds limit via Content-Length",
			maxBodySize:    100,
			contentLength:  "200",
			body:           strings.Repeat("x", 200),
			expectedStatus: http.StatusRequestEntityTooLarge,
		},
		{
			name:           "Request exceeds limit with smaller max",
			maxBodySize:    50,
			contentLength:  "100", // Large body triggers limit
			body:           strings.Repeat("x", 100),
			expectedStatus: http.StatusRequestEntityTooLarge,
		},
		{
			name:           "Empty request",
			maxBodySize:    1024,
			contentLength:  "0",
			body:           "",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Request exactly at limit",
			maxBodySize:    100,
			contentLength:  "100",
			body:           strings.Repeat("x", 100),
			expectedStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create server config
			cfg := &config.Config{
				Server: config.ServerConfig{
					MaxBodySize: tt.maxBodySize,
				},
			}

			// Create server instance
			server := &Server{
				config: cfg,
				logger: log.New(os.Stdout, "[test] ", log.LstdFlags),
			}

			// Create handler with middleware
			handler := server.requestSizeLimitMiddleware(http.HandlerFunc(mockHandler))

			// Create request
			var bodyReader io.Reader = bytes.NewBufferString(tt.body)
			req := httptest.NewRequest("POST", "/test", bodyReader)

			if tt.contentLength != "" {
				req.Header.Set("Content-Length", tt.contentLength)
			} else {
				// Remove the auto-set Content-Length if we want to test without it
				req.Header.Del("Content-Length")
			}

			// Create response recorder
			rr := httptest.NewRecorder()

			// Serve request
			handler.ServeHTTP(rr, req)

			// Check status code
			if rr.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, rr.Code)
			}
		})
	}
}

func TestRequestSizeLimitMiddleware_HealthEndpoints(t *testing.T) {
	cfg := &config.Config{
		Server: config.ServerConfig{
			MaxBodySize: 10, // Very small limit
		},
	}

	server := &Server{
		config: cfg,
		logger: log.New(os.Stdout, "[test] ", log.LstdFlags),
	}

	handler := server.requestSizeLimitMiddleware(http.HandlerFunc(mockHandler))

	// Test health endpoint - should skip size limit
	body := strings.Repeat("x", 100) // Exceeds limit
	req := httptest.NewRequest("POST", "/health", bytes.NewBufferString(body))
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Health endpoint should bypass size limit, got status %d", rr.Code)
	}

	// Test ready endpoint - should skip size limit
	req = httptest.NewRequest("POST", "/ready", bytes.NewBufferString(body))
	rr = httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Ready endpoint should bypass size limit, got status %d", rr.Code)
	}
}

func TestRecoveryMiddleware(t *testing.T) {
	// Create a handler that panics
	panicHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("test panic")
	})

	server := &Server{
		logger: log.New(os.Stdout, "[test] ", log.LstdFlags),
	}

	handler := server.recoveryMiddleware(panicHandler)

	req := httptest.NewRequest("GET", "/test", nil)
	rr := httptest.NewRecorder()

	// Should recover from panic and return 500
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Errorf("Expected status 500 after panic, got %d", rr.Code)
	}

	expectedBody := "Internal Server Error"
	actualBody := rr.Body.String()
	// Remove trailing newline
	if len(actualBody) > 0 && actualBody[len(actualBody)-1] == '\n' {
		actualBody = actualBody[:len(actualBody)-1]
	}
	if actualBody != expectedBody {
		t.Errorf("Expected body %q, got %q", expectedBody, actualBody)
	}
}

func TestBasicLoggingMiddleware(t *testing.T) {
	// Capture logs using a custom writer that also writes to stdout
	logs := []string{}
	logWriter := &logCapture{logs: &logs}
	server := &Server{
		logger: log.New(logWriter, "[test] ", log.LstdFlags),
	}

	handler := server.basicLoggingMiddleware(http.HandlerFunc(mockHandler))

	req := httptest.NewRequest("POST", "/v1/chat/completions", bytes.NewBufferString("test"))
	req.RemoteAddr = "127.0.0.1:12345"
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	// Check that a log was written
	if len(logs) == 0 {
		t.Error("Expected at least one log entry")
	}

	// Check log contains expected fields
	log := logs[0]
	if !strings.Contains(log, "POST") {
		t.Error("Log should contain HTTP method")
	}
	if !strings.Contains(log, "/v1/chat/completions") {
		t.Error("Log should contain request path")
	}
	if !strings.Contains(log, "127.0.0.1") {
		t.Error("Log should contain client IP")
	}
}

func TestCORSMiddleware(t *testing.T) {
	server := &Server{}
	handler := server.corsMiddleware(http.HandlerFunc(mockHandler))

	// Test preflight request
	req := httptest.NewRequest("OPTIONS", "/test", nil)
	req.Header.Set("Origin", "https://example.com")
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status 200 for preflight, got %d", rr.Code)
	}

	// Check CORS headers
	if origin := rr.Header().Get("Access-Control-Allow-Origin"); origin != "*" {
		t.Errorf("Expected Access-Control-Allow-Origin *, got %s", origin)
	}

	if methods := rr.Header().Get("Access-Control-Allow-Methods"); methods != "GET, POST, PUT, DELETE, OPTIONS" {
		t.Errorf("Unexpected Access-Control-Allow-Methods: %s", methods)
	}

	// Test actual request
	req = httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Origin", "https://example.com")
	rr = httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if origin := rr.Header().Get("Access-Control-Allow-Origin"); origin != "*" {
		t.Errorf("Expected Access-Control-Allow-Origin *, got %s", origin)
	}
}

func TestRequestIDMiddleware(t *testing.T) {
	server := &Server{}
	handler := server.requestIDMiddleware(http.HandlerFunc(mockHandler))

	// Test request without existing ID
	req := httptest.NewRequest("GET", "/test", nil)
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	// Check response has X-Request-ID header
	if id := rr.Header().Get("X-Request-ID"); id == "" {
		t.Error("Expected X-Request-ID header in response")
	}

	// Test request with existing ID
	req = httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("X-Request-ID", "existing-id")
	rr = httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	// Should preserve existing ID
	if id := rr.Header().Get("X-Request-ID"); id != "existing-id" {
		t.Errorf("Expected existing-id, got %s", id)
	}
}

func TestSecurityHeadersMiddleware(t *testing.T) {
	server := &Server{}
	handler := server.securityHeadersMiddleware(http.HandlerFunc(mockHandler))

	req := httptest.NewRequest("GET", "/test", nil)
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	// Check security headers
	expectedHeaders := map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "DENY",
		"X-XSS-Protection":       "1; mode=block",
		"Referrer-Policy":        "strict-origin-when-cross-origin",
	}

	for header, expected := range expectedHeaders {
		if actual := rr.Header().Get(header); actual != expected {
			t.Errorf("Expected %s: %s, got %s", header, expected, actual)
		}
	}

	// Test HTTPS headers
	req = httptest.NewRequest("GET", "/test", nil)
	req.URL.Scheme = "https"
	rr = httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if hsts := rr.Header().Get("Strict-Transport-Security"); hsts == "" {
		t.Error("Expected HSTS header for HTTPS request")
	}
}

// Test helpers

type logCapture struct {
	logs *[]string
}

func (l *logCapture) Write(p []byte) (n int, err error) {
	// Store the log entry
	*l.logs = append(*l.logs, string(p))
	// Also write to stdout
	return os.Stdout.Write(p)
}

func TestApplyMiddleware(t *testing.T) {
	cfg := &config.Config{
		Server: config.ServerConfig{
			MaxBodySize: 1024,
		},
	}

	server := &Server{
		config: cfg,
		logger: log.New(os.Stdout, "[test] ", log.LstdFlags),
	}

	// Apply middleware stack
	handler := server.applyMiddleware(http.HandlerFunc(mockHandler))

	// Test that the handler works end-to-end
	req := httptest.NewRequest("POST", "/test", bytes.NewBufferString("test"))
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rr.Code)
	}
}

func TestGetClientIP(t *testing.T) {
	tests := []struct {
		name     string
		headers  map[string]string
		remote   string
		expected string
	}{
		{
			name:     "Direct connection",
			headers:  map[string]string{},
			remote:   "192.168.1.1:12345",
			expected: "192.168.1.1",
		},
		{
			name: "X-Forwarded-For single IP",
			headers: map[string]string{
				"X-Forwarded-For": "10.0.0.1",
			},
			remote:   "192.168.1.1:12345",
			expected: "10.0.0.1",
		},
		{
			name: "X-Forwarded-For multiple IPs",
			headers: map[string]string{
				"X-Forwarded-For": "10.0.0.1, 10.0.0.2, 10.0.0.3",
			},
			remote:   "192.168.1.1:12345",
			expected: "10.0.0.1",
		},
		{
			name: "X-Real-IP header",
			headers: map[string]string{
				"X-Real-IP": "172.16.0.1",
			},
			remote:   "192.168.1.1:12345",
			expected: "172.16.0.1",
		},
		{
			name: "Both headers (X-Forwarded-For takes precedence)",
			headers: map[string]string{
				"X-Forwarded-For": "10.0.0.1",
				"X-Real-IP":       "172.16.0.1",
			},
			remote:   "192.168.1.1:12345",
			expected: "10.0.0.1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/test", nil)
			req.RemoteAddr = tt.remote

			for key, value := range tt.headers {
				req.Header.Set(key, value)
			}

			ip := getClientIP(req)
			if ip != tt.expected {
				t.Errorf("Expected IP %s, got %s", tt.expected, ip)
			}
		})
	}
}

func TestGetUserAgent(t *testing.T) {
	tests := []struct {
		name     string
		header   string
		expected string
	}{
		{
			name:     "Normal user agent",
			header:   "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
			expected: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
		},
		{
			name:     "Empty user agent",
			header:   "",
			expected: "Unknown",
		},
		{
			name:     "Very long user agent",
			header:   strings.Repeat("x", 250),
			expected: strings.Repeat("x", 200) + "...",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/test", nil)
			if tt.header != "" {
				req.Header.Set("User-Agent", tt.header)
			}

			ua := getUserAgent(req)
			if ua != tt.expected {
				t.Errorf("Expected user agent %q, got %q", tt.expected, ua)
			}
		})
	}
}