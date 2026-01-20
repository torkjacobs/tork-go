// Package tork provides a Go client for the Tork AI Governance Platform.
//
// Tork helps you build compliant AI applications with real-time PII detection,
// policy enforcement, and governance scoring.
//
// Basic usage:
//
//	client := tork.NewClient("your-api-key")
//	resp, err := client.Evaluate(ctx, &tork.EvaluateRequest{
//	    Content: "Process payment for user john@example.com",
//	})
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Printf("Allowed: %v, Score: %.1f\n", resp.Allowed, resp.Score.Overall)
package tork

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	// DefaultBaseURL is the default Tork API endpoint
	DefaultBaseURL = "https://tork.network/api/v1"

	// DefaultTimeout is the default HTTP request timeout
	DefaultTimeout = 30 * time.Second

	// Version is the SDK version
	Version = "1.0.0"
)

// Client is the Tork AI Governance API client
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
	maxRetries int
	userAgent  string
}

// NewClient creates a new Tork client with the given API key
func NewClient(apiKey string, opts ...Option) *Client {
	c := &Client{
		apiKey:  apiKey,
		baseURL: DefaultBaseURL,
		httpClient: &http.Client{
			Timeout: DefaultTimeout,
		},
		maxRetries: 0,
		userAgent:  fmt.Sprintf("tork-go/%s", Version),
	}

	for _, opt := range opts {
		opt(c)
	}

	return c
}

// WithBaseURL sets a custom base URL for the API
func (c *Client) WithBaseURL(url string) *Client {
	c.baseURL = url
	return c
}

// Evaluate evaluates content for governance compliance
func (c *Client) Evaluate(ctx context.Context, req *EvaluateRequest) (*EvaluateResponse, error) {
	var resp EvaluateResponse
	if err := c.doRequest(ctx, "POST", "/evaluate", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ScanPII scans content for personally identifiable information
func (c *Client) ScanPII(ctx context.Context, content string) (*PIIResponse, error) {
	req := map[string]string{"content": content}
	var resp PIIResponse
	if err := c.doRequest(ctx, "POST", "/pii-rules", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ValidatePolicy validates content against a specific policy
func (c *Client) ValidatePolicy(ctx context.Context, req *PolicyRequest) (*PolicyResponse, error) {
	var resp PolicyResponse
	if err := c.doRequest(ctx, "POST", "/governance/check", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetGovernanceScore calculates the governance score for content
func (c *Client) GetGovernanceScore(ctx context.Context, content string) (*GovernanceScore, error) {
	req := &EvaluateRequest{Content: content}
	resp, err := c.Evaluate(ctx, req)
	if err != nil {
		return nil, err
	}
	return &resp.Score, nil
}

// CheckJailbreak checks content for jailbreak attempts
func (c *Client) CheckJailbreak(ctx context.Context, content string) (*JailbreakResponse, error) {
	req := map[string]string{"content": content}
	var resp JailbreakResponse
	if err := c.doRequest(ctx, "POST", "/jailbreak", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateApproval creates a human-in-the-loop approval request
func (c *Client) CreateApproval(ctx context.Context, req *ApprovalRequest) (*ApprovalResponse, error) {
	var resp ApprovalResponse
	if err := c.doRequest(ctx, "POST", "/hitl", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetApproval retrieves the status of an approval request
func (c *Client) GetApproval(ctx context.Context, id string) (*ApprovalResponse, error) {
	var resp ApprovalResponse
	if err := c.doRequest(ctx, "GET", fmt.Sprintf("/approvals/%s", id), nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Health checks the API health status
func (c *Client) Health(ctx context.Context) (*HealthResponse, error) {
	var resp HealthResponse
	if err := c.doRequest(ctx, "GET", "/health", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// doRequest performs an HTTP request with retry logic
func (c *Client) doRequest(ctx context.Context, method, path string, body, result interface{}) error {
	var lastErr error
	maxAttempts := c.maxRetries + 1

	for attempt := 0; attempt < maxAttempts; attempt++ {
		if attempt > 0 {
			// Exponential backoff: 100ms, 200ms, 400ms, etc.
			backoff := time.Duration(100*(1<<uint(attempt-1))) * time.Millisecond
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff):
			}
		}

		err := c.doSingleRequest(ctx, method, path, body, result)
		if err == nil {
			return nil
		}

		lastErr = err

		// Don't retry on non-retryable errors
		if err == ErrUnauthorized || err == ErrInvalidRequest || err == ErrPolicyViolation {
			return err
		}

		// Check if it's an APIError and decide whether to retry
		if apiErr, ok := err.(*APIError); ok {
			if apiErr.StatusCode < 500 && apiErr.StatusCode != 429 {
				return err
			}
		}
	}

	return lastErr
}

func (c *Client) doSingleRequest(ctx context.Context, method, path string, body, result interface{}) error {
	url := c.baseURL + path

	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("tork: failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return fmt.Errorf("tork: failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("tork: request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("tork: failed to read response body: %w", err)
	}

	// Handle error responses
	if resp.StatusCode >= 400 {
		return c.handleErrorResponse(resp.StatusCode, respBody)
	}

	// Parse successful response
	if result != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, result); err != nil {
			return fmt.Errorf("tork: failed to parse response: %w", err)
		}
	}

	return nil
}

func (c *Client) handleErrorResponse(statusCode int, body []byte) error {
	switch statusCode {
	case http.StatusUnauthorized:
		return ErrUnauthorized
	case http.StatusTooManyRequests:
		return ErrRateLimited
	case http.StatusBadRequest:
		return ErrInvalidRequest
	case http.StatusForbidden:
		return ErrPolicyViolation
	}

	// Try to parse API error
	var apiErr APIError
	if err := json.Unmarshal(body, &apiErr); err == nil && apiErr.Message != "" {
		apiErr.StatusCode = statusCode
		return &apiErr
	}

	if statusCode >= 500 {
		return ErrServerError
	}

	return &APIError{
		StatusCode: statusCode,
		Message:    string(body),
	}
}
