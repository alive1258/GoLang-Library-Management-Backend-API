package errors

import (
	"errors"
	"net/http"
)

// AppError is a domain-level error that carries an HTTP status and a code.
type AppError struct {
	Status  int
	Code    string
	Message string
	Details any
}

func (e *AppError) Error() string { return e.Message }

func New(status int, code, message string) *AppError {
	return &AppError{Status: status, Code: code, Message: message}
}

func (e *AppError) WithDetails(details any) *AppError {
	e.Details = details
	return e
}

// Common constructors
func BadRequest(code, msg string) *AppError {
	return New(http.StatusBadRequest, code, msg)
}
func Unauthorized(code, msg string) *AppError {
	return New(http.StatusUnauthorized, code, msg)
}
func Forbidden(code, msg string) *AppError {
	return New(http.StatusForbidden, code, msg)
}
func NotFound(code, msg string) *AppError {
	return New(http.StatusNotFound, code, msg)
}
func Conflict(code, msg string) *AppError {
	return New(http.StatusConflict, code, msg)
}
func Validation(code, msg string) *AppError {
	return New(http.StatusUnprocessableEntity, code, msg)
}
func Internal(msg string) *AppError {
	return New(http.StatusInternalServerError, "INTERNAL_ERROR", msg)
}

// AsAppError extracts an AppError if present.
func AsAppError(err error) (*AppError, bool) {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr, true
	}
	return nil, false
}