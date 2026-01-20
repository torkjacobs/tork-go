// Example: Using Tork with retry and error handling
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/torkjacobs/tork-go"
)

func main() {
	apiKey := os.Getenv("TORK_API_KEY")
	if apiKey == "" {
		apiKey = "your-api-key"
	}

	// Create client with retry and custom timeout
	client := tork.NewClient(apiKey,
		tork.WithRetry(3),                      // Retry up to 3 times
		tork.WithTimeout(10*time.Second),       // 10 second timeout
		tork.WithUserAgent("my-app/1.0"),       // Custom user agent
	)

	// Or use the builder pattern
	_ = tork.NewClientBuilder(apiKey).
		Retry(3).
		Timeout(10 * time.Second).
		UserAgent("my-app/1.0").
		Build()

	ctx := context.Background()

	// Evaluate with comprehensive error handling
	resp, err := client.Evaluate(ctx, &tork.EvaluateRequest{
		Content:     "Process this request safely",
		ContentType: tork.ContentTypePrompt,
	})

	if err != nil {
		// Check specific error types
		switch {
		case tork.IsUnauthorized(err):
			log.Fatal("Invalid API key - please check your credentials")

		case tork.IsRateLimited(err):
			log.Println("Rate limited - will retry automatically with backoff")
			// The client with WithRetry will handle this automatically

		case tork.IsPolicyViolation(err):
			log.Println("Content blocked by policy")
			// Handle policy violation gracefully

		case tork.IsServerError(err):
			log.Println("Server error - the client will retry automatically")

		case tork.IsRetryable(err):
			log.Println("Retryable error occurred")

		default:
			// Handle APIError with details
			if apiErr, ok := err.(*tork.APIError); ok {
				log.Printf("API Error: %s (code: %s, status: %d)",
					apiErr.Message, apiErr.Code, apiErr.StatusCode)
				if apiErr.RequestID != "" {
					log.Printf("Request ID for support: %s", apiErr.RequestID)
				}
			} else {
				log.Printf("Unexpected error: %v", err)
			}
		}
		return
	}

	// Success - print results
	fmt.Println("=== Evaluation Results ===")
	fmt.Printf("Allowed: %v\n", resp.Allowed)
	fmt.Printf("Score: %.1f (%s)\n", resp.Score.Overall, resp.Score.Grade)

	// Print detailed scores
	fmt.Println("\n=== TORKING-X Scores ===")
	fmt.Printf("T (Trust):      %.1f\n", resp.Score.Trust)
	fmt.Printf("O (Overall):    %.1f\n", resp.Score.Overall)
	fmt.Printf("R (Reserved):   -\n")
	fmt.Printf("K (Reserved):   -\n")
	fmt.Printf("I (Reserved):   -\n")
	fmt.Printf("N (Reserved):   -\n")
	fmt.Printf("G (Reserved):   -\n")
	fmt.Printf("X (Extended):\n")
	fmt.Printf("  P (Privacy):    %.1f\n", resp.Score.Privacy)
	fmt.Printf("  E (Ethics):     %.1f\n", resp.Score.Ethics)
	fmt.Printf("  Q (Quality):    %.1f\n", resp.Score.Quality)
	fmt.Printf("  C (Compliance): %.1f\n", resp.Score.Compliance)
	fmt.Printf("  S (Security):   %.1f\n", resp.Score.Security)
	fmt.Printf("  L (Latency):    %.1f\n", resp.Score.Latency)
	fmt.Printf("  M (Cost):       %.1f\n", resp.Score.Cost)
	fmt.Printf("  H (Human):      %.1f\n", resp.Score.Human)

	// Print violations if any
	if len(resp.Violations) > 0 {
		fmt.Println("\n=== Violations ===")
		for _, v := range resp.Violations {
			fmt.Printf("- [%s] %s: %s\n", v.Severity, v.Rule, v.Description)
		}
	}

	// Print PII findings if any
	if len(resp.PIIFindings) > 0 {
		fmt.Println("\n=== PII Findings ===")
		for _, pii := range resp.PIIFindings {
			fmt.Printf("- [%s] %s at %d-%d (confidence: %.2f)\n",
				pii.Severity, pii.Type, pii.StartIndex, pii.EndIndex, pii.Confidence)
		}
	}

	// Print receipt if available
	if resp.Receipt != nil {
		fmt.Println("\n=== Compliance Receipt ===")
		fmt.Printf("ID: %s\n", resp.Receipt.ID)
		fmt.Printf("Timestamp: %s\n", resp.Receipt.Timestamp.Format(time.RFC3339))
		fmt.Printf("Content Hash: %s\n", resp.Receipt.ContentHash)
	}
}
