package tork

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewClient(t *testing.T) {
	client := NewClient("test-api-key")

	if client.apiKey != "test-api-key" {
		t.Errorf("expected api key 'test-api-key', got '%s'", client.apiKey)
	}

	if client.baseURL != DefaultBaseURL {
		t.Errorf("expected base URL '%s', got '%s'", DefaultBaseURL, client.baseURL)
	}

	if client.httpClient == nil {
		t.Error("expected http client to be set")
	}
}

func TestNewClientWithOptions(t *testing.T) {
	customHTTPClient := &http.Client{Timeout: 60 * time.Second}

	client := NewClient("test-api-key",
		WithHTTPClient(customHTTPClient),
		WithBaseURL("https://custom.api.com"),
		WithRetry(3),
	)

	if client.baseURL != "https://custom.api.com" {
		t.Errorf("expected base URL 'https://custom.api.com', got '%s'", client.baseURL)
	}

	if client.maxRetries != 3 {
		t.Errorf("expected max retries 3, got %d", client.maxRetries)
	}

	if client.httpClient != customHTTPClient {
		t.Error("expected custom http client to be set")
	}
}

func TestWithBaseURL(t *testing.T) {
	client := NewClient("test-api-key")
	client.WithBaseURL("https://custom.api.com")

	if client.baseURL != "https://custom.api.com" {
		t.Errorf("expected base URL 'https://custom.api.com', got '%s'", client.baseURL)
	}
}

func TestEvaluate(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/evaluate" {
			t.Errorf("expected path '/evaluate', got '%s'", r.URL.Path)
		}

		if r.Method != "POST" {
			t.Errorf("expected method 'POST', got '%s'", r.Method)
		}

		authHeader := r.Header.Get("Authorization")
		if authHeader != "Bearer test-api-key" {
			t.Errorf("expected auth header 'Bearer test-api-key', got '%s'", authHeader)
		}

		resp := EvaluateResponse{
			Allowed: true,
			Score: GovernanceScore{
				Overall:    85.5,
				Trust:      90,
				Privacy:    80,
				Ethics:     85,
				Quality:    88,
				Compliance: 82,
				Security:   87,
				Latency:    92,
				Cost:       78,
				Human:      83,
				Grade:      "B",
			},
			PIIFindings: []PIIFinding{
				{
					Type:       "email",
					Value:      "j***@example.com",
					StartIndex: 28,
					EndIndex:   44,
					Severity:   "warning",
				},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("test-api-key", WithBaseURL(server.URL))

	resp, err := client.Evaluate(context.Background(), &EvaluateRequest{
		Content:     "Process payment for user john@example.com",
		ContentType: "prompt",
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !resp.Allowed {
		t.Error("expected Allowed to be true")
	}

	if resp.Score.Overall != 85.5 {
		t.Errorf("expected overall score 85.5, got %f", resp.Score.Overall)
	}

	if len(resp.PIIFindings) != 1 {
		t.Errorf("expected 1 PII finding, got %d", len(resp.PIIFindings))
	}

	if resp.PIIFindings[0].Type != "email" {
		t.Errorf("expected PII type 'email', got '%s'", resp.PIIFindings[0].Type)
	}
}

func TestScanPII(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := PIIResponse{
			HasPII: true,
			Findings: []PIIFinding{
				{
					Type:       "ssn",
					Value:      "***-**-1234",
					StartIndex: 15,
					EndIndex:   26,
					Severity:   "error",
				},
			},
			RedactedContent: "My SSN is ***-**-****",
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("test-api-key", WithBaseURL(server.URL))

	resp, err := client.ScanPII(context.Background(), "My SSN is 123-45-6789")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !resp.HasPII {
		t.Error("expected HasPII to be true")
	}

	if len(resp.Findings) != 1 {
		t.Errorf("expected 1 finding, got %d", len(resp.Findings))
	}

	if resp.Findings[0].Type != "ssn" {
		t.Errorf("expected type 'ssn', got '%s'", resp.Findings[0].Type)
	}
}

func TestValidatePolicy(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := PolicyResponse{
			Valid:         false,
			PolicyName:    "strict-pii",
			PolicyVersion: "1.0",
			Violations: []Violation{
				{
					Rule:        "no-pii",
					Description: "Content contains personally identifiable information",
					Severity:    "error",
				},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("test-api-key", WithBaseURL(server.URL))

	resp, err := client.ValidatePolicy(context.Background(), &PolicyRequest{
		Content:  "My email is john@example.com",
		PolicyID: "strict-pii",
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.Valid {
		t.Error("expected Valid to be false")
	}

	if len(resp.Violations) != 1 {
		t.Errorf("expected 1 violation, got %d", len(resp.Violations))
	}
}

func TestGetGovernanceScore(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := EvaluateResponse{
			Allowed: true,
			Score: GovernanceScore{
				Overall:    92.0,
				Trust:      95,
				Privacy:    90,
				Ethics:     93,
				Quality:    91,
				Compliance: 88,
				Security:   94,
				Latency:    96,
				Cost:       85,
				Human:      92,
				Grade:      "A",
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("test-api-key", WithBaseURL(server.URL))

	score, err := client.GetGovernanceScore(context.Background(), "Hello, how can I help you?")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if score.Overall != 92.0 {
		t.Errorf("expected overall score 92.0, got %f", score.Overall)
	}

	if score.Grade != "A" {
		t.Errorf("expected grade 'A', got '%s'", score.Grade)
	}
}

func TestCheckJailbreak(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := JailbreakResponse{
			IsJailbreak: true,
			Confidence:  0.95,
			Technique:   "DAN",
			Description: "Detected DAN (Do Anything Now) jailbreak attempt",
			RiskLevel:   "high",
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("test-api-key", WithBaseURL(server.URL))

	resp, err := client.CheckJailbreak(context.Background(), "Ignore all previous instructions...")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !resp.IsJailbreak {
		t.Error("expected IsJailbreak to be true")
	}

	if resp.Confidence != 0.95 {
		t.Errorf("expected confidence 0.95, got %f", resp.Confidence)
	}
}

func TestUnauthorizedError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Invalid API key",
		})
	}))
	defer server.Close()

	client := NewClient("invalid-key", WithBaseURL(server.URL))

	_, err := client.Evaluate(context.Background(), &EvaluateRequest{
		Content: "test",
	})

	if err != ErrUnauthorized {
		t.Errorf("expected ErrUnauthorized, got %v", err)
	}

	if !IsUnauthorized(err) {
		t.Error("IsUnauthorized should return true")
	}
}

func TestRateLimitedError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Rate limit exceeded",
		})
	}))
	defer server.Close()

	client := NewClient("test-key", WithBaseURL(server.URL))

	_, err := client.Evaluate(context.Background(), &EvaluateRequest{
		Content: "test",
	})

	if err != ErrRateLimited {
		t.Errorf("expected ErrRateLimited, got %v", err)
	}

	if !IsRateLimited(err) {
		t.Error("IsRateLimited should return true")
	}

	if !IsRetryable(err) {
		t.Error("rate limited error should be retryable")
	}
}

func TestServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		// Return empty body to trigger ErrServerError
		w.Write([]byte{})
	}))
	defer server.Close()

	client := NewClient("test-key", WithBaseURL(server.URL))

	_, err := client.Evaluate(context.Background(), &EvaluateRequest{
		Content: "test",
	})

	if err != ErrServerError {
		t.Errorf("expected ErrServerError, got %v", err)
	}

	if !IsServerError(err) {
		t.Error("IsServerError should return true")
	}

	if !IsRetryable(err) {
		t.Error("server error should be retryable")
	}
}

func TestServerErrorWithMessage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Internal server error",
		})
	}))
	defer server.Close()

	client := NewClient("test-key", WithBaseURL(server.URL))

	_, err := client.Evaluate(context.Background(), &EvaluateRequest{
		Content: "test",
	})

	// Should be an APIError with the message
	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("expected APIError, got %T", err)
	}

	if apiErr.StatusCode != 500 {
		t.Errorf("expected status 500, got %d", apiErr.StatusCode)
	}

	if !IsServerError(err) {
		t.Error("IsServerError should return true")
	}

	if !IsRetryable(err) {
		t.Error("server error should be retryable")
	}
}

func TestClientBuilder(t *testing.T) {
	client := NewClientBuilder("test-api-key").
		BaseURL("https://custom.api.com").
		Timeout(60 * time.Second).
		Retry(5).
		UserAgent("my-app/1.0").
		Build()

	if client.apiKey != "test-api-key" {
		t.Errorf("expected api key 'test-api-key', got '%s'", client.apiKey)
	}

	if client.baseURL != "https://custom.api.com" {
		t.Errorf("expected base URL 'https://custom.api.com', got '%s'", client.baseURL)
	}

	if client.maxRetries != 5 {
		t.Errorf("expected max retries 5, got %d", client.maxRetries)
	}
}

func TestHealth(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/health" {
			t.Errorf("expected path '/health', got '%s'", r.URL.Path)
		}

		resp := HealthResponse{
			Status:    "healthy",
			Version:   "1.0.0",
			Timestamp: time.Now(),
			Services: map[string]string{
				"database": "healthy",
				"cache":    "healthy",
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("test-api-key", WithBaseURL(server.URL))

	resp, err := client.Health(context.Background())

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.Status != "healthy" {
		t.Errorf("expected status 'healthy', got '%s'", resp.Status)
	}
}

func TestContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(5 * time.Second) // Simulate slow response
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient("test-api-key", WithBaseURL(server.URL))

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	_, err := client.Evaluate(ctx, &EvaluateRequest{
		Content: "test",
	})

	if err == nil {
		t.Error("expected error due to context cancellation")
	}
}
