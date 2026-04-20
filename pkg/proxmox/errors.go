package proxmox

import (
	"errors"
	"fmt"
)

var (
	// ErrNotFound indicates that the requested resource was not found
	ErrNotFound = errors.New("resource not found")

	// ErrUnauthorized indicates authentication failure
	ErrUnauthorized = errors.New("authentication failed")

	// ErrTimeout indicates that an operation timed out
	ErrTimeout = errors.New("operation timed out")

	// ErrTaskFailed indicates that a Proxmox task failed
	ErrTaskFailed = errors.New("task failed")
)

// APIError wraps errors from the Proxmox API with additional context
type APIError struct {
	Operation string // The operation that failed (e.g., "CreateVM", "DeleteVM")
	Err       error  // The underlying error
}

func (error *APIError) Error() string {
	return fmt.Sprintf("proxmox API error during %s: %v", error.Operation, error.Err)
}

func (error *APIError) Unwrap() error {
	return error.Err
}

// NewAPIError creates a new APIError
func NewAPIError(operation string, err error) *APIError {
	return &APIError{
		Operation: operation,
		Err:       err,
	}
}
