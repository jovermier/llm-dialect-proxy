package main

import (
	"encoding/json"
	"fmt"
	"log"
)

// Simulating an Anthropic response with thinking blocks
var anthropicResponseWithThinking = `{
  "id": "msg_123",
  "type": "message",
  "role": "assistant",
  "content": [
    {
      "type": "thinking",
      "thinking": "I need to solve 2+2. Let me think about this step by step."
    },
    {
      "type": "text",
      "text": "2+2 equals 4."
    }
  ],
  "model": "claude-3-5-sonnet-20241022",
  "stop_reason": "end_turn",
  "usage": {
    "input_tokens": 25,
    "output_tokens": 20
  }
}`

// Current AnthropicContent struct
type AnthropicContentOld struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

// Updated AnthropicContent struct that supports thinking
type AnthropicContentNew struct {
	Type     string `json:"type"`
	Text     string `json:"text,omitempty"`
	Thinking string `json:"thinking,omitempty"`
}

// AnthropicResponse using the old struct
type AnthropicResponseOld struct {
	ID         string                `json:"id"`
	Type       string                `json:"type"`
	Role       string                `json:"role"`
	Content    []AnthropicContentOld `json:"content"`
	Model      string                `json:"model"`
	StopReason *string               `json:"stop_reason,omitempty"`
	Usage      map[string]interface{} `json:"usage"`
}

// AnthropicResponse using the new struct
type AnthropicResponseNew struct {
	ID         string                `json:"id"`
	Type       string                `json:"type"`
	Role       string                `json:"role"`
	Content    []AnthropicContentNew `json:"content"`
	Model      string                `json:"model"`
	StopReason *string               `json:"stop_reason,omitempty"`
	Usage      map[string]interface{} `json:"usage"`
}

func main() {
	fmt.Println("=== Testing Anthropic Response with Thinking Blocks ===\n")

	// Test with old struct (current implementation)
	fmt.Println("1. Using OLD struct (current implementation):")
	var oldResp AnthropicResponseOld
	if err := json.Unmarshal([]byte(anthropicResponseWithThinking), &oldResp); err != nil {
		log.Printf("Failed to unmarshal with old struct: %v", err)
	} else {
		fmt.Printf("   Number of content blocks: %d\n", len(oldResp.Content))
		for i, content := range oldResp.Content {
			fmt.Printf("   Block %d: Type=%s, Text=%s\n", i, content.Type, content.Text)
		}

		// This simulates what the converter does
		if len(oldResp.Content) > 0 {
			fmt.Printf("   -> Converter extracts: %s\n", oldResp.Content[0].Text)
		}
	}

	fmt.Println()

	// Test with new struct (proposed fix)
	fmt.Println("2. Using NEW struct (with thinking support):")
	var newResp AnthropicResponseNew
	if err := json.Unmarshal([]byte(anthropicResponseWithThinking), &newResp); err != nil {
		log.Printf("Failed to unmarshal with new struct: %v", err)
	} else {
		fmt.Printf("   Number of content blocks: %d\n", len(newResp.Content))
		var responseText string
		var thinkingText string

		for i, content := range newResp.Content {
			fmt.Printf("   Block %d: Type=%s", i, content.Type)
			switch content.Type {
			case "thinking":
				thinkingText = content.Thinking
				fmt.Printf(", Thinking=%s", content.Thinking)
			case "text":
				responseText = content.Text
				fmt.Printf(", Text=%s", content.Text)
			}
			fmt.Println()
		}

		fmt.Printf("\n   -> Separated content:")
		fmt.Printf("\n      Thinking: %s", thinkingText)
		fmt.Printf("\n      Response: %s\n", responseText)
	}

	// Show what happens when we pass through raw JSON
	fmt.Println("\n3. Raw JSON passthrough (what happens when formats match):")
	var rawResp map[string]interface{}
	if err := json.Unmarshal([]byte(anthropicResponseWithThinking), &rawResp); err != nil {
		log.Printf("Failed to unmarshal raw: %v", err)
	} else {
		// Re-marshal to show what client receives
		if output, err := json.MarshalIndent(rawResp, "", "  "); err == nil {
			fmt.Printf("   Client receives:\n%s\n", string(output))
		}
	}
}