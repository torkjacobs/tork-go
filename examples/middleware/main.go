// Example: Using Tork as HTTP middleware for AI governance
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/torkjacobs/tork-go"
)

// TorkMiddleware wraps handlers with AI governance checks
type TorkMiddleware struct {
	client  *tork.Client
	handler http.Handler
}

// NewTorkMiddleware creates a new governance middleware
func NewTorkMiddleware(client *tork.Client, handler http.Handler) *TorkMiddleware {
	return &TorkMiddleware{
		client:  client,
		handler: handler,
	}
}

func (m *TorkMiddleware) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Only check POST requests with AI content
	if r.Method == "POST" && r.Header.Get("Content-Type") == "application/json" {
		// Read and parse the request body
		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err == nil {
			// Check if there's a "prompt" or "content" field
			if content, ok := body["prompt"].(string); ok {
				if blocked := m.checkGovernance(w, r, content); blocked {
					return
				}
			}
			if content, ok := body["content"].(string); ok {
				if blocked := m.checkGovernance(w, r, content); blocked {
					return
				}
			}
		}
	}

	// Pass through to the next handler
	m.handler.ServeHTTP(w, r)
}

func (m *TorkMiddleware) checkGovernance(w http.ResponseWriter, r *http.Request, content string) bool {
	resp, err := m.client.Evaluate(r.Context(), &tork.EvaluateRequest{
		Content:     content,
		ContentType: tork.ContentTypePrompt,
	})

	if err != nil {
		log.Printf("Governance check failed: %v", err)
		// Fail open - allow request if governance check fails
		return false
	}

	// Block if not allowed
	if !resp.Allowed {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error":      "Content blocked by governance policy",
			"violations": resp.Violations,
			"score":      resp.Score.Overall,
		})
		return true
	}

	// Log governance score for monitoring
	log.Printf("Governance score: %.1f (allowed: %v)", resp.Score.Overall, resp.Allowed)

	return false
}

// Example AI endpoint handler
func aiHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"response": "This is the AI response",
	})
}

func main() {
	apiKey := os.Getenv("TORK_API_KEY")
	if apiKey == "" {
		apiKey = "your-api-key"
	}

	// Create Tork client with retry enabled
	client := tork.NewClient(apiKey, tork.WithRetry(3))

	// Create handler with governance middleware
	handler := http.HandlerFunc(aiHandler)
	middleware := NewTorkMiddleware(client, handler)

	// Start server
	fmt.Println("Starting server on :8080")
	fmt.Println("Try: curl -X POST http://localhost:8080/ai -H 'Content-Type: application/json' -d '{\"prompt\": \"Hello world\"}'")
	log.Fatal(http.ListenAndServe(":8080", middleware))
}
