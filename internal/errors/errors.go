package errors

import (
	"errors"
	"fmt"
)

// Error types for the application
var (
	ErrParseFailed     = errors.New("parse error")
	ErrDBFailed        = errors.New("database error")
	ErrDetectionFailed = errors.New("detection error")
	ErrNotFound        = errors.New("not found")
	ErrInvalidInput    = errors.New("invalid input")
)

// AppError represents an application error with context
type AppError struct {
	Code    string
	Message string
	Cause   error
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s (cause: %v)", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Unwrap implements errors.Unwrap
func (e *AppError) Unwrap() error {
	return e.Cause
}

// NewParseError creates a new parse error
func NewParseError(msg string, cause error) *AppError {
	return &AppError{Code: "PARSE_ERROR", Message: msg, Cause: cause}
}

// NewDBError creates a new database error
func NewDBError(msg string, cause error) *AppError {
	return &AppError{Code: "DB_ERROR", Message: msg, Cause: cause}
}

// NewDetectionError creates a new detection error
func NewDetectionError(msg string, cause error) *AppError {
	return &AppError{Code: "DETECTION_ERROR", Message: msg, Cause: cause}
}

// NewNotFoundError creates a new not found error
func NewNotFoundError(msg string) *AppError {
	return &AppError{Code: "NOT_FOUND", Message: msg, Cause: nil}
}

// NewInvalidInputError creates a new invalid input error
func NewInvalidInputError(msg string) *AppError {
	return &AppError{Code: "INVALID_INPUT", Message: msg, Cause: nil}
}

// ErrorResponse is the standard error response format
type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// NewErrorResponse creates an error response from an error
func NewErrorResponse(err error) ErrorResponse {
	if err == nil {
		return ErrorResponse{Code: "UNKNOWN", Message: "unknown error"}
	}
	var appErr *AppError
	if errors.As(err, &appErr) {
		return ErrorResponse{Code: appErr.Code, Message: appErr.Message}
	}
	return ErrorResponse{Code: "INTERNAL_ERROR", Message: err.Error()}
}