package tork

import (
	"net/http"
	"time"
)

// Option is a functional option for configuring the Tork client
type Option func(*Client)

// WithHTTPClient sets a custom HTTP client for the Tork client.
// Use this to configure custom transport, proxies, or TLS settings.
//
// Example:
//
//	httpClient := &http.Client{
//	    Transport: &http.Transport{
//	        MaxIdleConns: 100,
//	    },
//	}
//	client := tork.NewClient("api-key", tork.WithHTTPClient(httpClient))
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		c.httpClient = httpClient
	}
}

// WithTimeout sets the request timeout for the Tork client.
// Default is 30 seconds.
//
// Example:
//
//	client := tork.NewClient("api-key", tork.WithTimeout(60*time.Second))
func WithTimeout(timeout time.Duration) Option {
	return func(c *Client) {
		if c.httpClient == nil {
			c.httpClient = &http.Client{}
		}
		c.httpClient.Timeout = timeout
	}
}

// WithRetry enables automatic retry with exponential backoff.
// The client will retry up to maxRetries times on retryable errors
// (rate limiting, server errors, network errors).
//
// Example:
//
//	client := tork.NewClient("api-key", tork.WithRetry(3))
func WithRetry(maxRetries int) Option {
	return func(c *Client) {
		if maxRetries < 0 {
			maxRetries = 0
		}
		c.maxRetries = maxRetries
	}
}

// WithBaseURL sets a custom base URL for the API.
// Use this for testing or self-hosted deployments.
//
// Example:
//
//	client := tork.NewClient("api-key", tork.WithBaseURL("https://api.example.com"))
func WithBaseURL(url string) Option {
	return func(c *Client) {
		c.baseURL = url
	}
}

// WithUserAgent sets a custom User-Agent header.
// The SDK version is still included in the header.
//
// Example:
//
//	client := tork.NewClient("api-key", tork.WithUserAgent("my-app/1.0"))
func WithUserAgent(userAgent string) Option {
	return func(c *Client) {
		c.userAgent = userAgent + " tork-go/" + Version
	}
}

// ClientBuilder provides a fluent interface for building a Tork client
type ClientBuilder struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
	timeout    time.Duration
	maxRetries int
	userAgent  string
}

// NewClientBuilder creates a new client builder
func NewClientBuilder(apiKey string) *ClientBuilder {
	return &ClientBuilder{
		apiKey:  apiKey,
		baseURL: DefaultBaseURL,
		timeout: DefaultTimeout,
	}
}

// BaseURL sets the base URL
func (b *ClientBuilder) BaseURL(url string) *ClientBuilder {
	b.baseURL = url
	return b
}

// HTTPClient sets a custom HTTP client
func (b *ClientBuilder) HTTPClient(client *http.Client) *ClientBuilder {
	b.httpClient = client
	return b
}

// Timeout sets the request timeout
func (b *ClientBuilder) Timeout(timeout time.Duration) *ClientBuilder {
	b.timeout = timeout
	return b
}

// Retry sets the maximum number of retries
func (b *ClientBuilder) Retry(maxRetries int) *ClientBuilder {
	b.maxRetries = maxRetries
	return b
}

// UserAgent sets a custom user agent
func (b *ClientBuilder) UserAgent(userAgent string) *ClientBuilder {
	b.userAgent = userAgent
	return b
}

// Build creates the Tork client with the configured options
func (b *ClientBuilder) Build() *Client {
	var opts []Option

	if b.baseURL != DefaultBaseURL {
		opts = append(opts, WithBaseURL(b.baseURL))
	}
	if b.httpClient != nil {
		opts = append(opts, WithHTTPClient(b.httpClient))
	}
	if b.timeout != DefaultTimeout {
		opts = append(opts, WithTimeout(b.timeout))
	}
	if b.maxRetries > 0 {
		opts = append(opts, WithRetry(b.maxRetries))
	}
	if b.userAgent != "" {
		opts = append(opts, WithUserAgent(b.userAgent))
	}

	return NewClient(b.apiKey, opts...)
}
