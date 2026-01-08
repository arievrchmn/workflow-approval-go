package errors

import (
	"fmt"
)

type AppError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Err     error  `json:"-"`
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

// Error constructor
func NewBadRequest(message string) *AppError {
	return &AppError{Code: 400, Message: message}
}

func NewNotFound(resource string) *AppError {
	return &AppError{Code: 404, Message: fmt.Sprintf("%s not found", resource)}
}

func NewConflict(message string) *AppError {
	return &AppError{Code: 409, Message: message}
}

func NewUnprocessable(message string) *AppError {
	return &AppError{Code: 422, Message: message}
}

func NewInternal(err error) *AppError {
	return &AppError{Code: 500, Message: "internal server error", Err: err}
}

// Predefined errors
var (
	ErrWorkflowNotFound     = NewNotFound("workflow")
	ErrWorkflowStepNotFound = NewNotFound("workflow step")
	ErrRequestNotFound      = NewNotFound("request")

	ErrDuplicateStepLevel   = NewBadRequest("step level already exists in this workflow")
	ErrInvalidAmount        = NewBadRequest("amount must be greater than 0")
	ErrWorkflowNameRequired = NewBadRequest("workflow name is required")

	ErrRequestAlreadyProcessed = NewUnprocessable("request has been processed")
	ErrInvalidRequestStatus    = NewUnprocessable("request status must be PENDING")
	ErrNoWorkflowSteps         = NewUnprocessable("workflow has no steps defined")

	ErrVersionConflict     = NewConflict("request has been updated by another user")
	ErrIdempotencyConflict = NewConflict("request with this idempotency key is being processed")
)
