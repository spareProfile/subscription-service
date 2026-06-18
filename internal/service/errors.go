package service

import (
	"errors"
	"strings"
)

var (
	ErrSubscriptionNotFound = errors.New("subscription not found")
	ErrValidation           = errors.New("validation error")
	IsRequiredMsg           = "field is required"
)

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ValidationError struct {
	FieldErrors []FieldError
}

func (e *ValidationError) Add(field, message string) *ValidationError {
	e.FieldErrors = append(e.FieldErrors, FieldError{Field: field, Message: message})
	return e
}

func (e *ValidationError) HasField(field string) bool {
	for _, fe := range e.FieldErrors {
		if fe.Field == field {
			return true
		}
	}
	return false
}

func (e *ValidationError) HasErrors() bool {
	return len(e.FieldErrors) > 0
}

func (e *ValidationError) Error() string {
	if len(e.FieldErrors) == 0 {
		return "validation error"
	}
	parts := make([]string, len(e.FieldErrors))
	for i, fe := range e.FieldErrors {
		parts[i] = fe.Field + ": " + fe.Message
	}
	return "validation error: " + strings.Join(parts, "; ")
}

func (e *ValidationError) Unwrap() error {
	return ErrValidation
}
