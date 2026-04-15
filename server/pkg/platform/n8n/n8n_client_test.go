package n8n

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewN8NClient(t *testing.T) {
	tests := []struct {
		name        string
		config      *Config
		wantBase    string
		wantTimeout time.Duration
		wantRetries int
		wantDelay   time.Duration
	}{
		{
			name:        "default config",
			config:      nil,
			wantBase:    DefaultBaseURL,
			wantTimeout: DefaultTimeout,
			wantRetries: DefaultMaxRetries,
			wantDelay:   DefaultRetryDelay,
		},
		{
			name: "custom config",
			config: &Config{
				BaseURL:    "https://custom.n8n.com",
				Timeout:    60 * time.Second,
				MaxRetries: 5,
				RetryDelay: 2 * time.Second,
			},
			wantBase:    "https://custom.n8n.com",
			wantTimeout: 60 * time.Second,
			wantRetries: 5,
			wantDelay:   2 * time.Second,
		},
		{
			name: "empty base url uses default",
			config: &Config{
				BaseURL: "",
			},
			wantBase:    DefaultBaseURL,
			wantTimeout: DefaultTimeout,
			wantRetries: DefaultMaxRetries,
			wantDelay:   DefaultRetryDelay,
		},
		{
			name: "zero timeout uses default",
			config: &Config{
				Timeout: 0,
			},
			wantBase:    DefaultBaseURL,
			wantTimeout: DefaultTimeout,
			wantRetries: DefaultMaxRetries,
			wantDelay:   DefaultRetryDelay,
		},
		{
			name: "zero retries uses default",
			config: &Config{
				MaxRetries: 0,
			},
			wantBase:    DefaultBaseURL,
			wantTimeout: DefaultTimeout,
			wantRetries: DefaultMaxRetries,
			wantDelay:   DefaultRetryDelay,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			n8nClient := NewClient(tt.config)

			if n8nClient.baseURL != tt.wantBase {
				t.Errorf("NewClient() baseURL = %v, want %v", n8nClient.baseURL, tt.wantBase)
			}
			if n8nClient.httpClient.Timeout != tt.wantTimeout {
				t.Errorf("NewClient() Timeout = %v, want %v", n8nClient.httpClient.Timeout, tt.wantTimeout)
			}
			if n8nClient.maxRetries != tt.wantRetries {
				t.Errorf("NewClient() MaxRetries = %v, want %v", n8nClient.maxRetries, tt.wantRetries)
			}
			if n8nClient.retryDelay != tt.wantDelay {
				t.Errorf("NewClient() RetryDelay = %v, want %v", n8nClient.retryDelay, tt.wantDelay)
			}
		})
	}
}

func TestN8NClient_ExecuteWorkflow(t *testing.T) {
	tests := []struct {
		name       string
		input      map[string]any
		response   any
		statusCode int
		wantErr    bool
	}{
		{
			name:     "successful execution",
			input:    map[string]any{"a": 5, "b": 3},
			response: map[string]any{"result": 8, "status": "success"},
		},
		{
			name:     "empty input",
			input:    map[string]any{},
			response: map[string]any{"message": "ok"},
		},
		{
			name:       "server error",
			input:      map[string]any{"a": 1},
			response:   map[string]any{"error": "internal error"},
			statusCode: 500,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// Check method
				if r.Method != http.MethodPost {
					t.Errorf("expected POST request, got %s", r.Method)
				}

				// Check content type
				if contentType := r.Header.Get("Content-Type"); contentType != "application/json" {
					t.Errorf("expected Content-Type application/json, got %s", contentType)
				}

				// Read and verify input
				var received map[string]any
				if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
					t.Errorf("failed to decode request body: %v", err)
				}

				// Write response
				if tt.statusCode != 0 {
					w.WriteHeader(tt.statusCode)
				}
				json.NewEncoder(w).Encode(tt.response)
			}))
			defer server.Close()

			n8nClient := NewClient(&Config{
				BaseURL:    server.URL,
				MaxRetries: 3,
			})

			result, err := n8nClient.ExecuteWorkflow(context.Background(), "/webhook/test", tt.input)

			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			// Verify result
			resultJSON, _ := json.Marshal(result)
			expectedJSON, _ := json.Marshal(tt.response)
			if string(resultJSON) != string(expectedJSON) {
				t.Errorf("result = %v, want %v", result, tt.response)
			}
		})
	}
}

func TestN8NClient_ExecuteWorkflowWithResult(t *testing.T) {
	type N8NTestResult struct {
		Sum    int    `json:"sum"`
		Status string `json:"status"`
	}

	tests := []struct {
		name     string
		input    map[string]any
		response N8NTestResult
	}{
		{
			name:     "successful execution with struct",
			input:    map[string]any{"a": 5, "b": 3},
			response: N8NTestResult{Sum: 8, Status: "success"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				json.NewEncoder(w).Encode(tt.response)
			}))
			defer server.Close()

			n8nClient := NewClient(&Config{
				BaseURL: server.URL,
			})

			var result N8NTestResult
			err := n8nClient.ExecuteWorkflowWithResult(context.Background(), "/webhook/test", tt.input, &result)

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if result != tt.response {
				t.Errorf("result = %+v, want %+v", result, tt.response)
			}
		})
	}
}

func TestN8NClient_Retry(t *testing.T) {
	tests := []struct {
		name          string
		failTimes     int
		response      any
		maxRetries    int
		wantCallCount int
	}{
		{
			name:          "success on first try",
			failTimes:     0,
			response:      map[string]any{"result": "ok"},
			maxRetries:    3,
			wantCallCount: 1,
		},
		{
			name:          "success on second try",
			failTimes:     1,
			response:      map[string]any{"result": "ok"},
			maxRetries:    3,
			wantCallCount: 2,
		},
		{
			name:          "success on third try",
			failTimes:     2,
			response:      map[string]any{"result": "ok"},
			maxRetries:    3,
			wantCallCount: 3,
		},
		{
			name:          "fail all retries",
			failTimes:     4,
			response:      map[string]any{"error": "fail"},
			maxRetries:    3,
			wantCallCount: 4, // initial + 3 retries
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var callCount atomic.Int32

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				count := callCount.Add(1)

				if int(count) <= tt.failTimes {
					w.WriteHeader(http.StatusInternalServerError)
					json.NewEncoder(w).Encode(map[string]any{"error": "fail"})
					return
				}

				json.NewEncoder(w).Encode(tt.response)
			}))
			defer server.Close()

			n8nClient := NewClient(&Config{
				BaseURL:    server.URL,
				MaxRetries: tt.maxRetries,
				RetryDelay: 10 * time.Millisecond, // Short delay for testing
			})

			result, err := n8nClient.ExecuteWorkflow(context.Background(), "/webhook/test", map[string]any{"a": 1})

			if tt.failTimes > tt.maxRetries {
				if err == nil {
					t.Errorf("expected error after %d failures, got nil", tt.failTimes)
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			}

			if callCount.Load() != int32(tt.wantCallCount) {
				t.Errorf("call count = %d, want %d", callCount.Load(), tt.wantCallCount)
			}

			if callCount.Load() == int32(tt.wantCallCount) && tt.failTimes <= tt.maxRetries {
				resultJSON, _ := json.Marshal(result)
				expectedJSON, _ := json.Marshal(tt.response)
				if string(resultJSON) != string(expectedJSON) {
					t.Errorf("result = %v, want %v", result, tt.response)
				}
			}
		})
	}
}

func TestN8NClient_SetRetryParameters(t *testing.T) {
	n8nClient := NewClient(nil)

	if n8nClient.maxRetries != DefaultMaxRetries {
		t.Errorf("initial maxRetries = %d, want %d", n8nClient.maxRetries, DefaultMaxRetries)
	}
	if n8nClient.retryDelay != DefaultRetryDelay {
		t.Errorf("initial retryDelay = %v, want %v", n8nClient.retryDelay, DefaultRetryDelay)
	}

	n8nClient.SetMaxRetries(10)
	if n8nClient.maxRetries != 10 {
		t.Errorf("maxRetries = %d, want 10", n8nClient.maxRetries)
	}

	n8nClient.SetRetryDelay(5 * time.Second)
	if n8nClient.retryDelay != 5*time.Second {
		t.Errorf("retryDelay = %v, want 5s", n8nClient.retryDelay)
	}
}

func TestN8NClient_ContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Simulate long-running request
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"result": "ok"})
	}))
	defer server.Close()

	n8nClient := NewClient(&Config{
		BaseURL:    server.URL,
		MaxRetries: 5,
		RetryDelay: 100 * time.Millisecond,
	})

	// Cancel context immediately
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := n8nClient.ExecuteWorkflow(ctx, "/webhook/test", map[string]any{"a": 1})
	if err != context.Canceled {
		t.Errorf("expected context.Canceled error, got %v", err)
	}
}

func TestN8NDefaultConstants(t *testing.T) {
	if DefaultTimeout != 5*time.Minute {
		t.Errorf("DefaultTimeout = %v, want 5m", DefaultTimeout)
	}
	if DefaultMaxRetries != 3 {
		t.Errorf("DefaultMaxRetries = %d, want 3", DefaultMaxRetries)
	}
	if DefaultRetryDelay != 1*time.Second {
		t.Errorf("DefaultRetryDelay = %v, want 1s", DefaultRetryDelay)
	}
}
