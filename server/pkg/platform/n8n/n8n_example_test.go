package n8n_test

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/sohu-mptc/dpilot/server/pkg/platform/n8n"
)

func ExampleN8NClient_ExecuteWorkflow() {
	// Create a new N8N client with default configuration
	// Default: 5 minutes timeout, 3 retries, 1 second retry delay
	n8nClient := n8n.NewClient(nil)

	// Execute an N8N workflow with the webhook path
	input := map[string]any{
		"a": 5,
		"b": 3,
	}

	result, err := n8nClient.ExecuteWorkflow(
		context.Background(),
		"/webhook/770de220-aa38-4a76-a45a-1198f3ccf688",
		input,
	)
	if err != nil {
		log.Fatalf("Failed to execute N8N workflow: %v", err)
	}

	fmt.Printf("Result: %v\n", result)
}

func ExampleN8NClient_customConfig() {
	// Create an N8N client with custom configuration
	n8nClient := n8n.NewClient(&n8n.Config{
		BaseURL:    "https://n8ndev.mptc.sohu-inc.com",
		Timeout:    10 * time.Minute, // Custom timeout
		MaxRetries: 5,                // More retries
		RetryDelay: 2 * time.Second,  // Longer delay between retries
	})

	input := map[string]any{
		"message": "hello world",
	}

	result, err := n8nClient.ExecuteWorkflow(context.Background(), "/webhook/custom", input)
	if err != nil {
		log.Fatalf("Failed to execute N8N workflow: %v", err)
	}

	fmt.Printf("Result: %v\n", result)
}

func ExampleN8NClient_ExecuteWorkflowWithResult() {
	// Define a struct to hold the N8N workflow result
	type N8NWorkflowResult struct {
		Sum     int    `json:"sum"`
		Status  string `json:"status"`
		Message string `json:"message"`
	}

	n8nClient := n8n.NewClient(nil)

	input := map[string]any{
		"a": 10,
		"b": 20,
	}

	var result N8NWorkflowResult
	err := n8nClient.ExecuteWorkflowWithResult(
		context.Background(),
		"/webhook/770de220-aa38-4a76-a45a-1198f3ccf688",
		input,
		&result,
	)
	if err != nil {
		log.Fatalf("Failed to execute N8N workflow: %v", err)
	}

	fmt.Printf("Sum: %d, Status: %s, Message: %s\n", result.Sum, result.Status, result.Message)
}

func ExampleN8NClient_SetMaxRetries() {
	// Create an N8N client and modify retry parameters dynamically
	n8nClient := n8n.NewClient(nil)

	// Change max retries to 5
	n8nClient.SetMaxRetries(5)

	// Change retry delay to 3 seconds
	n8nClient.SetRetryDelay(3 * time.Second)

	// Execute N8N workflow with new retry settings
	input := map[string]any{"data": "test"}

	result, err := n8nClient.ExecuteWorkflow(context.Background(), "/webhook/test", input)
	if err != nil {
		log.Fatalf("Failed to execute N8N workflow: %v", err)
	}

	fmt.Printf("Result: %v\n", result)
}

func ExampleConfig() {
	// Full N8N client configuration example
	config := &n8n.Config{
		BaseURL:    "https://n8ndev.mptc.sohu-inc.com",
		Timeout:    5 * time.Minute, // 5 minutes timeout for each request
		MaxRetries: 3,               // Retry up to 3 times on failure
		RetryDelay: 1 * time.Second, // Wait 1 second between retries
	}

	n8nClient := n8n.NewClient(config)

	input := map[string]any{"a": 1, "b": 2}
	result, err := n8nClient.ExecuteWorkflow(context.Background(), "/webhook/test", input)
	if err != nil {
		log.Fatalf("Failed to execute N8N workflow: %v", err)
	}

	fmt.Printf("Result: %v\n", result)
}
