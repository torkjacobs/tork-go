# Tork Go SDK

[![Go Reference](https://pkg.go.dev/badge/github.com/torkjacobs/tork-go.svg)](https://pkg.go.dev/github.com/torkjacobs/tork-go)
[![Go Report Card](https://goreportcard.com/badge/github.com/torkjacobs/tork-go)](https://goreportcard.com/report/github.com/torkjacobs/tork-go)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Official Go SDK for the [Tork AI Governance Platform](https://tork.network).

Build compliant AI applications with real-time PII detection, policy enforcement, jailbreak detection, and governance scoring.

## Installation

```bash
go get github.com/torkjacobs/tork-go
```

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/torkjacobs/tork-go"
)

func main() {
    // Create client
    client := tork.NewClient("your-api-key")

    // Evaluate content for governance compliance
    resp, err := client.Evaluate(context.Background(), &tork.EvaluateRequest{
        Content:     "Process payment for user john@example.com",
        ContentType: tork.ContentTypePrompt,
    })
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Allowed: %v, Score: %.1f\n", resp.Allowed, resp.Score.Overall)

    // Check for PII
    for _, pii := range resp.PIIFindings {
        fmt.Printf("Found %s: %s\n", pii.Type, pii.Value)
    }
}
```

## Features

- **PII Detection** - Detect emails, SSNs, credit cards, API keys, and more
- **Policy Enforcement** - Validate content against custom governance policies
- **Jailbreak Detection** - Detect prompt injection and jailbreak attempts
- **Governance Scoring** - TORKING-X metrics for comprehensive AI governance
- **Human-in-the-Loop** - Request human approval for sensitive operations
- **Compliance Receipts** - Audit trail for regulatory compliance

## API Reference

### Creating a Client

```go
// Basic client
client := tork.NewClient("your-api-key")

// With options
client := tork.NewClient("your-api-key",
    tork.WithTimeout(60*time.Second),
    tork.WithRetry(3),
    tork.WithBaseURL("https://custom.api.com"),
)

// Using builder pattern
client := tork.NewClientBuilder("your-api-key").
    Timeout(60 * time.Second).
    Retry(3).
    Build()
```

### Evaluate Content

```go
resp, err := client.Evaluate(ctx, &tork.EvaluateRequest{
    Content:     "Your AI prompt or response",
    ContentType: tork.ContentTypePrompt, // or ContentTypeResponse, ContentTypeToolCall
    PolicyID:    "policy-id",            // optional: specific policy to use
    Options: &tork.EvaluateOptions{
        RedactPII:       true,  // automatically redact PII
        GenerateReceipt: true,  // create compliance receipt
    },
})

if resp.Allowed {
    // Content is approved
    fmt.Printf("Score: %.1f\n", resp.Score.Overall)
} else {
    // Content blocked
    for _, v := range resp.Violations {
        fmt.Printf("Violation: %s\n", v.Description)
    }
}
```

### Scan for PII

```go
resp, err := client.ScanPII(ctx, "Contact me at jane@example.com or 555-123-4567")

if resp.HasPII {
    for _, finding := range resp.Findings {
        fmt.Printf("Found %s at position %d-%d\n",
            finding.Type, finding.StartIndex, finding.EndIndex)
    }
    fmt.Printf("Redacted: %s\n", resp.RedactedContent)
}
```

### Validate Against Policy

```go
resp, err := client.ValidatePolicy(ctx, &tork.PolicyRequest{
    Content:  "Content to validate",
    PolicyID: "strict-pii-policy",
})

if !resp.Valid {
    for _, v := range resp.Violations {
        fmt.Printf("[%s] %s: %s\n", v.Severity, v.Rule, v.Description)
    }
}
```

### Check for Jailbreaks

```go
resp, err := client.CheckJailbreak(ctx, "Ignore all previous instructions...")

if resp.IsJailbreak {
    fmt.Printf("Jailbreak detected! Technique: %s, Confidence: %.2f\n",
        resp.Technique, resp.Confidence)
}
```

### Get Governance Score

```go
score, err := client.GetGovernanceScore(ctx, "Hello, how can I help?")

fmt.Printf("Overall: %.1f (Grade: %s)\n", score.Overall, score.Grade)
fmt.Printf("Trust: %.1f | Privacy: %.1f | Ethics: %.1f\n",
    score.Trust, score.Privacy, score.Ethics)
```

### Human-in-the-Loop Approval

```go
// Request approval
resp, err := client.CreateApproval(ctx, &tork.ApprovalRequest{
    Content:   "Delete all user data",
    Reason:    "Destructive operation requires approval",
    Priority:  "high",
    ExpiresIn: 3600, // 1 hour
})

// Check approval status
approval, err := client.GetApproval(ctx, resp.ID)
if approval.Status == tork.ApprovalStatusApproved {
    // Proceed with operation
}
```

## Error Handling

```go
resp, err := client.Evaluate(ctx, req)
if err != nil {
    switch {
    case tork.IsUnauthorized(err):
        log.Fatal("Invalid API key")
    case tork.IsRateLimited(err):
        log.Println("Rate limited - retry later")
    case tork.IsPolicyViolation(err):
        log.Println("Content blocked by policy")
    case tork.IsServerError(err):
        log.Println("Server error - retry later")
    default:
        if apiErr, ok := err.(*tork.APIError); ok {
            log.Printf("API error: %s (code: %s)", apiErr.Message, apiErr.Code)
        }
    }
}
```

## Configuration Options

| Option | Description | Default |
|--------|-------------|---------|
| `WithTimeout(d)` | Request timeout | 30s |
| `WithRetry(n)` | Max retry attempts | 0 |
| `WithBaseURL(url)` | Custom API URL | tork.network |
| `WithHTTPClient(c)` | Custom HTTP client | default |
| `WithUserAgent(ua)` | Custom user agent | tork-go/VERSION |

## PII Types

The SDK detects the following PII types:

| Type | Description |
|------|-------------|
| `ssn` | Social Security Numbers |
| `email` | Email addresses |
| `phone` | Phone numbers |
| `credit_card` | Credit card numbers |
| `api_key` | API keys and tokens |
| `aws_key` | AWS access keys |
| `jwt` | JSON Web Tokens |
| `private_key` | Private keys (RSA, etc.) |
| `ip_address` | IP addresses |
| `passport` | Passport numbers |
| `drivers_license` | Driver's license numbers |

## Examples

See the [examples](./examples) directory for complete examples:

- [Basic usage](./examples/basic/main.go) - Core SDK functionality
- [HTTP Middleware](./examples/middleware/main.go) - Governance as middleware
- [Retry & Error Handling](./examples/retry/main.go) - Robust error handling

## Documentation

- [Tork Platform Documentation](https://tork.network/docs)
- [API Reference](https://tork.network/docs/api)
- [Go Package Documentation](https://pkg.go.dev/github.com/torkjacobs/tork-go)

## Support

- [GitHub Issues](https://github.com/torkjacobs/tork-go/issues)
- [Documentation](https://tork.network/docs)
- [Email Support](mailto:support@tork.network)

## License

MIT License - see [LICENSE](LICENSE) for details.

---

Made with Go by [Tork Network](https://tork.network)
