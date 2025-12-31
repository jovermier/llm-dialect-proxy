package proxy

import (
	"encoding/json"

	"github.com/llm-dialect-proxy/internal/config"
)

// detectRequestFormat detects the format from the actual request body content
func detectRequestFormat(body []byte) string {
	// Try to parse as different formats to determine the actual format

	// Try Anthropic format first
	var anthropicReq struct {
		Messages []struct {
			Role    string      `json:"role"`
			Content interface{} `json:"content"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(body, &anthropicReq); err == nil {
		// Check for Anthropic-specific fields
		var fullReq map[string]interface{}
		if json.Unmarshal(body, &fullReq) == nil {
			if _, hasMaxTokens := fullReq["max_tokens"]; hasMaxTokens {
				return "anthropic"
			}
		}
	}

	// Try OpenAI format
	var openaiReq struct {
		Model string `json:"model"`
	}
	if err := json.Unmarshal(body, &openaiReq); err == nil {
		// Check for OpenAI-specific structure
		var fullReq map[string]interface{}
		if json.Unmarshal(body, &fullReq) == nil {
			if _, hasMessages := fullReq["messages"]; hasMessages {
				// Check if it has OpenAI-specific fields
				if _, hasFunctionCall := fullReq["function_call"]; hasFunctionCall {
					return "openai"
				}
				if _, hasTools := fullReq["tools"]; hasTools {
					return "openai"
				}
				return "openai" // Default to OpenAI for messages array
			}
		}
	}

	// Default to OpenAI
	return "openai"
}

// detectResponseFormat detects the format from the actual response body content
func detectResponseFormat(body []byte) string {
	// Try to parse as different formats to determine the actual format

	// Try Anthropic format first
	var anthropicResp struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(body, &anthropicResp); err == nil {
		return "anthropic"
	}

	// Try OpenAI format
	var openaiResp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(body, &openaiResp); err == nil {
		return "openai"
	}

	// Default to openai
	return "openai"
}

// shouldStreamChunkBeConverted checks if a streaming chunk needs conversion
func shouldStreamChunkBeConverted(route *config.RouteConfig, actualUpstreamFormat, actualDownstreamFormat string) bool {
	// If formats are the same, no conversion needed
	if actualUpstreamFormat == actualDownstreamFormat {
		return false
	}

	// If route specifies different formats and they don't match actual formats, check conversion
	if route.UpstreamFormat != route.DownstreamFormat {
		// Only convert if the route formats are different from actual formats
		return route.UpstreamFormat == actualUpstreamFormat ||
			   route.DownstreamFormat == actualDownstreamFormat
	}

	return false
}

// extractUpstreamFormatFromRoute determines the actual upstream format from route configuration
func extractUpstreamFormatFromRoute(route *config.RouteConfig, detectedFormat string) string {
	if route.UpstreamFormat == "auto" {
		return detectedFormat
	}
	return route.UpstreamFormat
}

// extractDownstreamFormatFromRoute determines the actual downstream format from route configuration
func extractDownstreamFormatFromRoute(route *config.RouteConfig, detectedFormat string) string {
	if route.DownstreamFormat == "auto" {
		return detectedFormat
	}
	return route.DownstreamFormat
}