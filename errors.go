package tork

import (
	"errors"
	"fmt"
)

// Standard errors returned by the Tork client
var (
	// ErrUnauthorized is returned when the API key is invalid or missing
	ErrUnauthorized = errors.New("tork: unauthorized - check your API key")

	// ErrRateLimited is returned when the rate limit is exceeded
	ErrRateLimited = errors.New("tork: rate limit exceeded - please slow down")

	// ErrInvalidRequest is returned when the request is malformed
	ErrInvalidRequest = errors.New("tork: invalid request - check your input")

	// ErrServerError is returned when the server encounters an error
	ErrServerError = errors.New("tork: server error - please try again later")

	// ErrPolicyViolation is returned when content violates a policy
	ErrPolicyViolation = errors.New("tork: policy violation - content blocked")

	// ErrTimeout is returned when a request times out
	ErrTimeout = errors.New("tork: request timeout")

	// ErrNetworkError is returned for network-related failures
	ErrNetworkError = errors.New("tork: network error")
)

// APIError represents an error response from the Tork API
type APIError struct {
	// StatusCode is the HTTP status code
	StatusCode int `json:"status_code"`

	// Message is the error message
	Message string `json:"message"`

	// Code is the error code for programmatic handling
	Code string `json:"code,omitempty"`

	// RequestID is the unique request identifier for support
	RequestID string `json:"request_id,omitempty"`

	// Details contains additional error details
	Details map[string]interface{} `json:"details,omitempty"`
}

// Error implements the error interface
func (e *APIError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("tork: %s (code: %s, status: %d)", e.Message, e.Code, e.StatusCode)
	}
	return fmt.Sprintf("tork: %s (status: %d)", e.Message, e.StatusCode)
}

// IsUnauthorized returns true if the error is an unauthorized error
func IsUnauthorized(err error) bool {
	if errors.Is(err, ErrUnauthorized) {
		return true
	}
	if apiErr, ok := err.(*APIError); ok {
		return apiErr.StatusCode == 401
	}
	return false
}

// IsRateLimited returns true if the error is a rate limit error
func IsRateLimited(err error) bool {
	if errors.Is(err, ErrRateLimited) {
		return true
	}
	if apiErr, ok := err.(*APIError); ok {
		return apiErr.StatusCode == 429
	}
	return false
}

// IsPolicyViolation returns true if the error is a policy violation
func IsPolicyViolation(err error) bool {
	if errors.Is(err, ErrPolicyViolation) {
		return true
	}
	if apiErr, ok := err.(*APIError); ok {
		return apiErr.StatusCode == 403 || apiErr.Code == "POLICY_VIOLATION"
	}
	return false
}

// IsServerError returns true if the error is a server-side error
func IsServerError(err error) bool {
	if errors.Is(err, ErrServerError) {
		return true
	}
	if apiErr, ok := err.(*APIError); ok {
		return apiErr.StatusCode >= 500
	}
	return false
}

// IsRetryable returns true if the error is potentially retryable
func IsRetryable(err error) bool {
	if errors.Is(err, ErrRateLimited) || errors.Is(err, ErrServerError) ||
		errors.Is(err, ErrTimeout) || errors.Is(err, ErrNetworkError) {
		return true
	}
	if apiErr, ok := err.(*APIError); ok {
		return apiErr.StatusCode == 429 || apiErr.StatusCode >= 500
	}
	return false
}

// ValidationError represents a validation error with field-level details
type ValidationError struct {
	// Field is the field that failed validation
	Field string `json:"field"`

	// Message describes the validation failure
	Message string `json:"message"`

	// Value is the invalid value (if safe to include)
	Value interface{} `json:"value,omitempty"`
}

// Error implements the error interface
func (e *ValidationError) Error() string {
	return fmt.Sprintf("tork: validation error on field '%s': %s", e.Field, e.Message)
}

// PolicyViolationError represents a policy violation with details
type PolicyViolationError struct {
	// PolicyID is the policy that was violated
	PolicyID string `json:"policy_id"`

	// PolicyName is the human-readable policy name
	PolicyName string `json:"policy_name"`

	// Violations contains the specific violations
	Violations []Violation `json:"violations"`
}

// Error implements the error interface
func (e *PolicyViolationError) Error() string {
	return fmt.Sprintf("tork: content violated policy '%s' with %d violation(s)", e.PolicyName, len(e.Violations))
}
