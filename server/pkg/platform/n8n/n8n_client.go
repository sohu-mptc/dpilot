// Package n8n provides a Go SDK for interacting with N8N workflows.
package n8n

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	// DefaultBaseURL is the default N8N server base URL
	DefaultBaseURL = "https://n8ndev.mptc.sohu-inc.com"

	// DefaultTimeout is the default HTTP request timeout (5 minutes)
	DefaultTimeout = 5 * time.Minute

	// DefaultMaxRetries is the default maximum number of retry attempts
	DefaultMaxRetries = 3

	// DefaultRetryDelay is the delay between retry attempts
	DefaultRetryDelay = 1 * time.Second
)

// N8NClient represents an N8N client for interacting with N8N workflows.
type N8NClient struct {
	baseURL    string
	httpClient *http.Client
	maxRetries int
	retryDelay time.Duration
}

// Config holds the configuration for the N8N client.
type Config struct {
	// BaseURL is the base URL of the N8N server (e.g., https://n8ndev.mptc.sohu-inc.com)
	// If empty, DefaultBaseURL will be used.
	BaseURL string

	// Timeout is the HTTP request timeout. If zero, DefaultTimeout (5 minutes) will be used.
	Timeout time.Duration

	// MaxRetries is the maximum number of retry attempts when the workflow call fails.
	// If zero, DefaultMaxRetries (3) will be used.
	MaxRetries int

	// RetryDelay is the delay between retry attempts.
	// If zero, DefaultRetryDelay (1 second) will be used.
	RetryDelay time.Duration

	// HTTPClient is the underlying HTTP client to use.
	// If nil, a default client will be created with the specified timeout.
	HTTPClient *http.Client
}

// NewClient creates a new N8N client with the given configuration.
// If config is nil, default configuration will be used.
func NewClient(config *Config) *N8NClient {
	if config == nil {
		config = &Config{}
	}

	baseURL := config.BaseURL
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}

	timeout := config.Timeout
	if timeout == 0 {
		timeout = DefaultTimeout
	}

	maxRetries := config.MaxRetries
	if maxRetries == 0 {
		maxRetries = DefaultMaxRetries
	}

	retryDelay := config.RetryDelay
	if retryDelay == 0 {
		retryDelay = DefaultRetryDelay
	}

	httpClient := config.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{
			Timeout: timeout,
		}
	}

	return &N8NClient{
		baseURL:    baseURL,
		httpClient: httpClient,
		maxRetries: maxRetries,
		retryDelay: retryDelay,
	}
}

// ExecuteWorkflow executes an N8N workflow with the given webhook path and input data.
// It will retry up to maxRetries times if the workflow call fails.
//
// webhookPath: The webhook path relative to the base URL (e.g., "/webhook/770de220-aa38-4a76-a45a-1198f3ccf688")
// input: A map containing the input data to send to the workflow (will be JSON encoded)
//
// Returns the workflow execution result as a map[string]any, or an error.
func (c *N8NClient) ExecuteWorkflow(ctx context.Context, webhookPath string, input map[string]any) (map[string]any, error) {
	var result map[string]any
	var lastErr error

	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if attempt > 0 {
			// Wait before retrying
			select {
			case <-time.After(c.retryDelay):
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}

		result, lastErr = c.executeWorkflowOnce(ctx, webhookPath, input)
		if lastErr == nil {
			return result, nil
		}

		// Check if the context is canceled
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
	}

	return nil, fmt.Errorf("workflow execution failed after %d attempts: %w", c.maxRetries+1, lastErr)
}

// executeWorkflowOnce executes a workflow once without retry logic.
func (c *N8NClient) executeWorkflowOnce(ctx context.Context, webhookPath string, input map[string]any) (map[string]any, error) {
	// Marshal input to JSON
	body, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal input: %w", err)
	}

	// Normalize URL join to avoid accidental double slash like
	// "https://host/" + "/webhook/xxx" => "https://host//webhook/xxx".
	normalizedBaseURL := strings.TrimRight(c.baseURL, "/")
	normalizedWebhookPath := webhookPath
	if normalizedWebhookPath == "" {
		normalizedWebhookPath = "/"
	} else if !strings.HasPrefix(normalizedWebhookPath, "/") {
		normalizedWebhookPath = "/" + normalizedWebhookPath
	}
	url := normalizedBaseURL + normalizedWebhookPath

	// Create HTTP request
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	// Send request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(bodyBytes))
	}

	// Parse response
	var result map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	return result, nil
}

// ExecuteWorkflowWithResult executes an N8N workflow and unmarshals the response into the provided result pointer.
// This is useful when you want to decode the response into a specific struct.
// It will retry up to maxRetries times if the workflow call fails.
//
// webhookPath: The webhook path relative to the base URL
// input: A map containing the input data to send to the workflow
// result: A pointer to the struct to unmarshal the response into
func (c *N8NClient) ExecuteWorkflowWithResult(ctx context.Context, webhookPath string, input map[string]any, result any) error {
	var lastErr error

	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if attempt > 0 {
			// Wait before retrying
			select {
			case <-time.After(c.retryDelay):
			case <-ctx.Done():
				return ctx.Err()
			}
		}

		lastErr = c.executeWorkflowOnceWithResult(ctx, webhookPath, input, result)
		if lastErr == nil {
			return nil
		}

		// Check if the context is canceled
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}

	return fmt.Errorf("workflow execution failed after %d attempts: %w", c.maxRetries+1, lastErr)
}

// executeWorkflowOnceWithResult executes a workflow once without retry logic.
func (c *N8NClient) executeWorkflowOnceWithResult(ctx context.Context, webhookPath string, input map[string]any, result any) error {
	// Marshal input to JSON
	body, err := json.Marshal(input)
	if err != nil {
		return fmt.Errorf("failed to marshal input: %w", err)
	}

	// Build the full URL
	url := c.baseURL + webhookPath

	// Create HTTP request
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	// Send request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(bodyBytes))
	}

	// Parse response into result
	if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	return nil
}

// SetMaxRetries sets the maximum number of retry attempts.
func (c *N8NClient) SetMaxRetries(maxRetries int) {
	c.maxRetries = maxRetries
}

// SetRetryDelay sets the delay between retry attempts.
func (c *N8NClient) SetRetryDelay(delay time.Duration) {
	c.retryDelay = delay
}
