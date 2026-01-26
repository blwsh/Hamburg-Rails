// Package errors provides standardized error handling for the application.
package errors

import (
	"fmt"
	"net/http"
)

const (
	CodeBadRequest          = "BAD_REQUEST"
	CodeNotFound            = "NOT_FOUND"
	CodeUnprocessableEntity = "UNPROCESSABLE_ENTITY"
	CodeInternalServerError = "INTERNAL_SERVER_ERROR"
)

// AppError represents a standardized application error.
type AppError struct {
	Status   int    `json:"-"`
	Code     string `json:"code"`
	Message  string `json:"message"`
	Internal error  `json:"-"` // Hidden from JSON output
}

func (e *AppError) Error() string {
	if e.Internal != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Internal)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// NewAppError creates a new AppError.
func NewAppError(status int, code string, message string, internal error) *AppError {
	return &AppError{
		Status:   status,
		Code:     code,
		Message:  message,
		Internal: internal,
	}
}

// Predefined errors

func NewBadRequestError(message string, internal error) *AppError {
	return NewAppError(http.StatusBadRequest, CodeBadRequest, message, internal)
}

func NewNotFoundError(message string, internal error) *AppError {
	return NewAppError(http.StatusNotFound, CodeNotFound, message, internal)
}

func NewUnprocessableEntityError(message string, internal error) *AppError {
	return NewAppError(http.StatusUnprocessableEntity, CodeUnprocessableEntity, message, internal)
}

func NewInternalServerError(internal error) *AppError {
	return NewAppError(http.StatusInternalServerError, CodeInternalServerError, "An unexpected error occurred", internal)
}
