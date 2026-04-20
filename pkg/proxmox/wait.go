package proxmox

import (
	"context"
	"fmt"
	"time"
)

const (
	// DefaultTaskPollInterval is the default interval for polling task status
	DefaultTaskPollInterval = 2 * time.Second

	// DefaultTaskTimeout is the default timeout for waiting for a task to complete
	DefaultTaskTimeout = 300 * time.Second
)

// TaskResult represents the result of a Proxmox task
type TaskResult struct {
	Status    string
	ExitCode  string
	Completed bool
}

// waitForTask waits for a Proxmox task to complete
// taskResponse should be the response from an async API call (contains UPID)
func (client *Client) waitForTask(ctx context.Context, taskResponse map[string]interface{}) error {
	if taskResponse == nil {
		return fmt.Errorf("task response is nil")
	}

	// Create a context with timeout if not already set
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, DefaultTaskTimeout)
		defer cancel()
	}

	// Use the underlying client's WaitForCompletion
	exitStatus, err := client.apiClient.WaitForCompletion(ctx, taskResponse)
	if err != nil {
		return NewAPIError("WaitForTask", err)
	}

	// Check if the task completed successfully
	if exitStatus != "OK" {
		return NewAPIError("WaitForTask", fmt.Errorf("task failed with status: %s", exitStatus))
	}

	return nil
}

// waitForTaskWithRetry waits for a task with retry logic
func (client *Client) waitForTaskWithRetry(ctx context.Context, taskResponse map[string]interface{}, maxRetries int) error {
	var lastErr error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			// Wait before retry
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(DefaultTaskPollInterval):
			}
		}

		err := client.waitForTask(ctx, taskResponse)
		if err == nil {
			return nil
		}

		lastErr = err

		// Check if error is retryable (could be extended with more sophisticated logic)
		if ctx.Err() != nil {
			// Context cancelled or timed out, don't retry
			return lastErr
		}
	}

	return fmt.Errorf("task failed after %d retries: %w", maxRetries, lastErr)
}
