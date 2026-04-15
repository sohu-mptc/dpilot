package difymodels

import "fmt"

type NodeRunError struct {
	Message   string
	Code      int
	Retryable bool
}

func NewNodeRunError(message string, code int, retryable bool) error {
	return &NodeRunError{
		Message:   message,
		Code:      code,
		Retryable: retryable,
	}
}

func (e *NodeRunError) Error() string {
	return fmt.Sprintf("error %d: %s", e.Code, e.Message)
}

func (m *NodeRunError) IsRetryable() bool {
	return m.Retryable
}
