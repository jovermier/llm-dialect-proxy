package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	// Configuration
	upstreamURL := "https://llm-gateway.hahomelabs.com"
	port := "8080"
	if p := os.Getenv("PROXY_PORT"); p != "" {
		port = p
	}

	// Create mux
	mux := http.NewServeMux()

	// Health endpoints
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":  "healthy",
			"service": "llm-dialect-proxy",
			"upstream": upstreamURL,
		})
	})

	mux.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		// Check upstream health
		client := &http.Client{Timeout: 5 * time.Second}
		resp, err := client.Get(upstreamURL + "/health")
		if err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"status":   "not ready",
				"error":    err.Error(),
				"upstream": upstreamURL,
			})
			return
		}
		defer resp.Body.Close()

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":   "ready",
			"upstream": upstreamURL,
			"code":     resp.StatusCode,
		})
	})

	// Metrics endpoint for Prometheus
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		// Simple metrics
		fmt.Fprintf(w, "# HELP proxy_requests_total Total number of proxied requests\n")
		fmt.Fprintf(w, "# TYPE proxy_requests_total counter\n")
		fmt.Fprintf(w, "proxy_requests_total 0\n")
		fmt.Fprintf(w, "# HELP proxy_up_connection Current connection status to upstream\n")
		fmt.Fprintf(w, "# TYPE proxy_up_connection gauge\n")
		fmt.Fprintf(w, "proxy_up_connection 1\n")
	})

	// Models endpoint
	mux.HandleFunc("/v1/models", func(w http.ResponseWriter, r *http.Request) {
		forwardRequest(w, r, upstreamURL)
	})

	// Universal handler for all LLM endpoints
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" && (r.URL.Path == "/" || r.URL.Path == "/") {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]interface{}{
				"message":  "LLM Dialect Proxy",
				"upstream": upstreamURL,
				"version":  "1.0.0",
			})
			return
		}

		// Forward all other requests
		forwardRequest(w, r, upstreamURL)
	})

	log.Printf("Starting LLM Dialect Proxy on port %s", port)
	log.Printf("Forwarding requests to: %s", upstreamURL)

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	log.Fatal(server.ListenAndServe())
}

func forwardRequest(w http.ResponseWriter, r *http.Request, upstreamURL string) {
	// Read request body
	var bodyBytes []byte
	if r.Body != nil {
		bodyBytes, _ = io.ReadAll(r.Body)
		r.Body.Close()
	}

	// Log the request
	log.Printf("Forwarding %s %s to %s%s", r.Method, r.URL.Path, upstreamURL, r.URL.Path)
	if len(bodyBytes) > 0 && len(bodyBytes) < 500 {
		log.Printf("Request body: %s", string(bodyBytes))
	}

	// Create new request
	targetURL := upstreamURL + r.URL.Path
	if r.URL.RawQuery != "" {
		targetURL += "?" + r.URL.RawQuery
	}

	req, err := http.NewRequest(r.Method, targetURL, bytes.NewReader(bodyBytes))
	if err != nil {
		http.Error(w, "Failed to create request", http.StatusInternalServerError)
		return
	}

	// Copy headers
	for name, values := range r.Header {
		// Skip hop-by-hop headers
		if strings.ToLower(name) == "connection" ||
		   strings.ToLower(name) == "keep-alive" ||
		   strings.ToLower(name) == "proxy-authenticate" ||
		   strings.ToLower(name) == "proxy-authorization" ||
		   strings.ToLower(name) == "te" ||
		   strings.ToLower(name) == "trailers" ||
		   strings.ToLower(name) == "transfer-encoding" ||
		   strings.ToLower(name) == "upgrade" {
			continue
		}
		for _, value := range values {
			req.Header.Add(name, value)
		}
	}

	// Make the request
	client := &http.Client{
		Timeout: 60 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		log.Printf("Error forwarding request: %v", err)
		http.Error(w, fmt.Sprintf("Upstream error: %v", err), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	// Copy response headers
	for name, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(name, value)
		}
	}

	// Copy status code
	w.WriteHeader(resp.StatusCode)

	// Copy response body
	_, err = io.Copy(w, resp.Body)
	if err != nil {
		log.Printf("Error copying response: %v", err)
	}

	log.Printf("Response: %d %s", resp.StatusCode, http.StatusText(resp.StatusCode))
}