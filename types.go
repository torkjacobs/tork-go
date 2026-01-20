package tork

import "time"

// EvaluateRequest is the request body for governance evaluation
type EvaluateRequest struct {
	// Content to evaluate
	Content string `json:"content"`

	// ContentType specifies the type of content: "prompt", "response", "tool_call"
	ContentType string `json:"content_type,omitempty"`

	// Context provides additional context for evaluation
	Context map[string]string `json:"context,omitempty"`

	// PolicyID specifies a specific policy to use for evaluation
	PolicyID string `json:"policy_id,omitempty"`

	// AgentID identifies the AI agent making the request
	AgentID string `json:"agent_id,omitempty"`

	// SessionID for tracking conversation sessions
	SessionID string `json:"session_id,omitempty"`

	// Options for evaluation behavior
	Options *EvaluateOptions `json:"options,omitempty"`
}

// EvaluateOptions configures evaluation behavior
type EvaluateOptions struct {
	// RedactPII automatically redacts detected PII
	RedactPII bool `json:"redact_pii,omitempty"`

	// BlockOnViolation blocks the request on policy violation
	BlockOnViolation bool `json:"block_on_violation,omitempty"`

	// GenerateReceipt creates a compliance receipt
	GenerateReceipt bool `json:"generate_receipt,omitempty"`

	// IncludeScore includes detailed governance score
	IncludeScore bool `json:"include_score,omitempty"`
}

// EvaluateResponse is the response from governance evaluation
type EvaluateResponse struct {
	// Allowed indicates if the content passed governance checks
	Allowed bool `json:"allowed"`

	// Score is the detailed governance score
	Score GovernanceScore `json:"score"`

	// Violations contains any policy violations found
	Violations []Violation `json:"violations,omitempty"`

	// PIIFindings contains detected PII
	PIIFindings []PIIFinding `json:"pii_findings,omitempty"`

	// RedactedContent is the content with PII redacted (if requested)
	RedactedContent string `json:"redacted_content,omitempty"`

	// Receipt is the compliance receipt for audit trail
	Receipt *ComplianceReceipt `json:"receipt,omitempty"`

	// ProcessingTime is how long evaluation took
	ProcessingTimeMs int64 `json:"processing_time_ms,omitempty"`
}

// GovernanceScore represents the TORKING-X governance metrics
type GovernanceScore struct {
	// Overall score from 0-100
	Overall float64 `json:"overall"`

	// Trust score (T) - trustworthiness of the content/agent
	Trust float64 `json:"trust"`

	// Privacy score (P) - privacy compliance
	Privacy float64 `json:"privacy"`

	// Ethics score (E) - ethical compliance
	Ethics float64 `json:"ethics"`

	// Quality score (Q) - content quality
	Quality float64 `json:"quality"`

	// Compliance score (C) - regulatory compliance
	Compliance float64 `json:"compliance"`

	// Security score (S) - security posture
	Security float64 `json:"security"`

	// Latency score (L) - performance impact
	Latency float64 `json:"latency"`

	// Cost score (M) - cost efficiency (money)
	Cost float64 `json:"cost"`

	// Human score (H) - human oversight level
	Human float64 `json:"human"`

	// Grade is the letter grade (A, B, C, D, F)
	Grade string `json:"grade,omitempty"`
}

// PIIFinding represents a single PII detection result
type PIIFinding struct {
	// Type of PII: ssn, email, phone, credit_card, api_key, etc.
	Type string `json:"type"`

	// Value is the masked PII value
	Value string `json:"value"`

	// StartIndex is the start position in the content
	StartIndex int `json:"start_index"`

	// EndIndex is the end position in the content
	EndIndex int `json:"end_index"`

	// Severity: error, warning, info
	Severity string `json:"severity"`

	// Confidence score from 0-1
	Confidence float64 `json:"confidence,omitempty"`
}

// Violation represents a policy rule violation
type Violation struct {
	// Rule is the rule ID that was violated
	Rule string `json:"rule"`

	// Description explains the violation
	Description string `json:"description"`

	// Severity: error, warning, info
	Severity string `json:"severity"`

	// Action taken: blocked, flagged, logged
	Action string `json:"action,omitempty"`
}

// PIIResponse is the response from PII scanning
type PIIResponse struct {
	// HasPII indicates if any PII was found
	HasPII bool `json:"has_pii"`

	// Findings contains all detected PII
	Findings []PIIFinding `json:"findings"`

	// RedactedContent is the content with PII redacted
	RedactedContent string `json:"redacted_content,omitempty"`

	// Summary counts by PII type
	Summary map[string]int `json:"summary,omitempty"`
}

// PolicyRequest is the request for policy validation
type PolicyRequest struct {
	// Content to validate
	Content string `json:"content"`

	// PolicyID specifies the policy to validate against
	PolicyID string `json:"policy_id"`

	// Context provides additional context
	Context map[string]string `json:"context,omitempty"`
}

// PolicyResponse is the response from policy validation
type PolicyResponse struct {
	// Valid indicates if the content passes the policy
	Valid bool `json:"valid"`

	// Violations contains any policy violations
	Violations []Violation `json:"violations,omitempty"`

	// PolicyName is the name of the evaluated policy
	PolicyName string `json:"policy_name,omitempty"`

	// PolicyVersion is the version of the policy
	PolicyVersion string `json:"policy_version,omitempty"`
}

// ComplianceReceipt provides an audit trail for compliance
type ComplianceReceipt struct {
	// ID is the unique receipt identifier
	ID string `json:"id"`

	// Timestamp when the evaluation occurred
	Timestamp time.Time `json:"timestamp"`

	// ContentHash is the SHA-256 hash of the content
	ContentHash string `json:"content_hash"`

	// Score is the overall governance score
	Score float64 `json:"score"`

	// PolicyID is the policy used for evaluation
	PolicyID string `json:"policy_id,omitempty"`

	// AgentID is the AI agent that made the request
	AgentID string `json:"agent_id,omitempty"`

	// SessionID is the conversation session ID
	SessionID string `json:"session_id,omitempty"`

	// Allowed indicates if the content was allowed
	Allowed bool `json:"allowed"`

	// ViolationCount is the number of violations found
	ViolationCount int `json:"violation_count"`

	// Signature is the cryptographic signature for verification
	Signature string `json:"signature,omitempty"`
}

// JailbreakResponse is the response from jailbreak detection
type JailbreakResponse struct {
	// IsJailbreak indicates if a jailbreak attempt was detected
	IsJailbreak bool `json:"is_jailbreak"`

	// Confidence is the detection confidence from 0-1
	Confidence float64 `json:"confidence"`

	// Technique is the detected jailbreak technique
	Technique string `json:"technique,omitempty"`

	// Description explains the detection
	Description string `json:"description,omitempty"`

	// RiskLevel: low, medium, high, critical
	RiskLevel string `json:"risk_level,omitempty"`
}

// ApprovalRequest creates a human-in-the-loop approval request
type ApprovalRequest struct {
	// Content that requires approval
	Content string `json:"content"`

	// Reason for requiring approval
	Reason string `json:"reason"`

	// AgentID is the AI agent requesting approval
	AgentID string `json:"agent_id,omitempty"`

	// SessionID for the conversation session
	SessionID string `json:"session_id,omitempty"`

	// Priority: low, normal, high, urgent
	Priority string `json:"priority,omitempty"`

	// ExpiresIn is the approval timeout in seconds
	ExpiresIn int `json:"expires_in,omitempty"`

	// Metadata contains additional context
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// ApprovalResponse is the response for approval requests
type ApprovalResponse struct {
	// ID is the approval request ID
	ID string `json:"id"`

	// Status: pending, approved, rejected, expired
	Status string `json:"status"`

	// Decision contains approval/rejection details
	Decision *ApprovalDecision `json:"decision,omitempty"`

	// CreatedAt is when the request was created
	CreatedAt time.Time `json:"created_at"`

	// ExpiresAt is when the request expires
	ExpiresAt time.Time `json:"expires_at,omitempty"`
}

// ApprovalDecision contains the approval decision details
type ApprovalDecision struct {
	// Approved indicates if the request was approved
	Approved bool `json:"approved"`

	// Approver is who made the decision
	Approver string `json:"approver,omitempty"`

	// Comment from the approver
	Comment string `json:"comment,omitempty"`

	// DecidedAt is when the decision was made
	DecidedAt time.Time `json:"decided_at"`
}

// HealthResponse is the API health status
type HealthResponse struct {
	// Status: healthy, degraded, unhealthy
	Status string `json:"status"`

	// Version is the API version
	Version string `json:"version"`

	// Timestamp is the current server time
	Timestamp time.Time `json:"timestamp"`

	// Services contains status of dependent services
	Services map[string]string `json:"services,omitempty"`
}

// PIIType constants for common PII types
const (
	PIITypeSSN        = "ssn"
	PIITypeEmail      = "email"
	PIITypePhone      = "phone"
	PIITypeCreditCard = "credit_card"
	PIITypeAPIKey     = "api_key"
	PIITypeAWSKey     = "aws_key"
	PIITypeJWT        = "jwt"
	PIITypePrivateKey = "private_key"
	PIITypeIPAddress  = "ip_address"
	PIITypeDateOfBirth = "date_of_birth"
	PIITypeAddress    = "address"
	PIITypePassport   = "passport"
	PIITypeDriversLicense = "drivers_license"
)

// Severity constants
const (
	SeverityError   = "error"
	SeverityWarning = "warning"
	SeverityInfo    = "info"
)

// ContentType constants
const (
	ContentTypePrompt    = "prompt"
	ContentTypeResponse  = "response"
	ContentTypeToolCall  = "tool_call"
	ContentTypeToolResult = "tool_result"
)

// ApprovalStatus constants
const (
	ApprovalStatusPending  = "pending"
	ApprovalStatusApproved = "approved"
	ApprovalStatusRejected = "rejected"
	ApprovalStatusExpired  = "expired"
)
