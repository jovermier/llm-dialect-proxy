package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

// SimpleRequest represents a simple request structure
type SimpleRequest struct {
	Model string      `json:"model"`
	Messages []Message `json:"messages,omitempty"`
}

// Message represents a message
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// SimpleResponse represents a simple response
type SimpleResponse struct {
	Choices []Choice `json:"choices"`
}

// Choice represents a choice in the response
type Choice struct {
	Index        int     `json:"index"`
	Message      Message `json:"message"`
	FinishReason string  `json:"finish_reason"`
}

func main() {
	http.HandleFunc("/", handleUniversal)
	http.HandleFunc("/v1/chat/completions", handleChatCompletions)
	http.HandleFunc("/v1/completions", handleCompletions)
	http.HandleFunc("/v1/models", handleModels)
	http.HandleFunc("/health", handleHealth)
	http.HandleFunc("/ready", handleReady)

	port := "8080"
	if p := os.Getenv("PROXY_PORT"); p != "" {
		port = p
	}

	log.Printf("Starting simple echo server on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func handleUniversal(w http.ResponseWriter, r *http.Request) {
	// Route based on path
	switch r.URL.Path {
	case "/v1/chat/completions", "/v1/completions", "/v1/models", "/health", "/ready":
		// Let specific handlers handle these
		http.DefaultServeMux.ServeHTTP(w, r)
	default:
		// For unknown paths, try to handle as messages
		if r.Method == "POST" {
			handleMessages(w, r)
		} else {
			http.NotFound(w, r)
		}
	}
}

func handleChatCompletions(w http.ResponseWriter, r *http.Request) {
	handleMessages(w, r)
}

func handleCompletions(w http.ResponseWriter, r *http.Request) {
	handleMessages(w, r)
}

func handleMessages(w http.ResponseWriter, r *http.Request) {
	// Only accept POST requests
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Read request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Parse the request
	var req SimpleRequest
	if err := json.Unmarshal(body, &req); err != nil {
		// If parsing fails, echo back the raw body
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error": "Failed to parse request",
			"original_body": string(body),
		})
		return
	}

	// Create a simple echo response
	response := SimpleResponse{
		Choices: []Choice{
			{
				Index: 0,
				Message: Message{
					Role:    "assistant",
					Content: fmt.Sprintf("Echo: Received request for model '%s' with %d messages", req.Model, len(req.Messages)),
				},
				FinishReason: "stop",
			},
		},
	}

	// Send response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func handleModels(w http.ResponseWriter, r *http.Request) {
	// Return a simple models response
	models := map[string]interface{}{
		"object": "list",
		"data": []map[string]interface{}{
			{
				"id":      "echo-model",
				"object":  "model",
				"created": 1234567890,
				"owned_by": "llm-dialect-proxy",
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "healthy",
		"service": "llm-dialect-proxy-echo",
	})
}

func handleReady(w http.ResponseWriter, r *http.Request) {
	// Check if we can reach the upstream
	client := &http.Client{}
	resp, err := client.Get("https://llm-gateway.hahomelabs.com/health")
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":    "not ready",
			"error":     err.Error(),
			"upstream":  "llm-gateway.hahomelabs.com",
		})
		return
	}
	defer resp.Body.Close()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":   "ready",
		"upstream": "llm-gateway.hahomelabs.com",
		"code":     resp.StatusCode,
	})
}