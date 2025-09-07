package core

import (
	"fmt"
	"net/http"
)

// WatermarkError represents errors that can occur during watermark operations
type WatermarkError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

func (e *WatermarkError) Error() string {
	if e.Details != "" {
		return fmt.Sprintf("%s: %s", e.Message, e.Details)
	}
	return e.Message
}

// HTTP status mapping for watermark errors
func (e *WatermarkError) HTTPStatus() int {
	return e.Code
}

// Predefined error types for watermark operations
var (
	// Client errors (4xx)
	ErrInvalidInput = &WatermarkError{
		Code:    http.StatusBadRequest,
		Message: "Invalid input",
	}

	ErrIdempotencyConflict = &WatermarkError{
		Code:    http.StatusConflict,
		Message: "Idempotency key reused with different request",
	}

	ErrPayloadTooLarge = &WatermarkError{
		Code:    http.StatusRequestEntityTooLarge,
		Message: "Payload too large for image capacity",
	}

	ErrUnsupportedMedia = &WatermarkError{
		Code:    http.StatusUnsupportedMediaType,
		Message: "Unsupported media type",
	}

	ErrImageTooSmall = &WatermarkError{
		Code:    http.StatusUnprocessableEntity,
		Message: "Image too small to embed watermark",
	}

	ErrInvalidTemplate = &WatermarkError{
		Code:    http.StatusBadRequest,
		Message: "Invalid template ID",
	}

	ErrInvalidScheme = &WatermarkError{
		Code:    http.StatusBadRequest,
		Message: "Unsupported watermark scheme",
	}

	// Server errors (5xx)
	ErrInternalError = &WatermarkError{
		Code:    http.StatusInternalServerError,
		Message: "Internal server error",
	}

	ErrEmbeddingFailed = &WatermarkError{
		Code:    http.StatusInternalServerError,
		Message: "Watermark embedding failed",
	}

	ErrExtractionFailed = &WatermarkError{
		Code:    http.StatusInternalServerError,
		Message: "Watermark extraction failed",
	}

	ErrSigningFailed = &WatermarkError{
		Code:    http.StatusInternalServerError,
		Message: "Payload signing failed",
	}

	ErrDatabaseError = &WatermarkError{
		Code:    http.StatusInternalServerError,
		Message: "Database operation failed",
	}
)

// NewWatermarkError creates a new watermark error with details
func NewWatermarkError(base *WatermarkError, details string) *WatermarkError {
	return &WatermarkError{
		Code:    base.Code,
		Message: base.Message,
		Details: details,
	}
}

// WrapError wraps a generic error as a watermark error
func WrapError(base *WatermarkError, err error) *WatermarkError {
	if err == nil {
		return nil
	}

	return &WatermarkError{
		Code:    base.Code,
		Message: base.Message,
		Details: err.Error(),
	}
}

// IsWatermarkError checks if an error is a WatermarkError
func IsWatermarkError(err error) (*WatermarkError, bool) {
	if wmErr, ok := err.(*WatermarkError); ok {
		return wmErr, true
	}
	return nil, false
}

// ClassifyIssuanceError categorizes issuance errors into appropriate WatermarkError types
func ClassifyIssuanceError(err error) *WatermarkError {
	if err == nil {
		return nil
	}

	errMsg := err.Error()

	// Check for specific error patterns
	switch {
	case contains(errMsg, "invalid template"):
		return WrapError(ErrInvalidTemplate, err)
	case contains(errMsg, "unsupported scheme"):
		return WrapError(ErrInvalidScheme, err)
	case contains(errMsg, "unsupported media"), contains(errMsg, "unsupported image format"):
		return WrapError(ErrUnsupportedMedia, err)
	case contains(errMsg, "image too small"):
		return WrapError(ErrImageTooSmall, err)
	case contains(errMsg, "payload too large"):
		return WrapError(ErrPayloadTooLarge, err)
	case contains(errMsg, "embedding failed"):
		return WrapError(ErrEmbeddingFailed, err)
	case contains(errMsg, "signing failed"), contains(errMsg, "failed to sign"):
		return WrapError(ErrSigningFailed, err)
	case contains(errMsg, "failed to decode image"):
		return WrapError(ErrInvalidInput, err)
	default:
		return WrapError(ErrInternalError, err)
	}
}

// ClassifyVerificationError categorizes verification errors into appropriate WatermarkError types
func ClassifyVerificationError(err error) *WatermarkError {
	if err == nil {
		return nil
	}

	errMsg := err.Error()

	// Check for specific error patterns
	switch {
	case contains(errMsg, "unsupported media"), contains(errMsg, "unsupported image format"):
		return WrapError(ErrUnsupportedMedia, err)
	case contains(errMsg, "extraction failed"):
		return WrapError(ErrExtractionFailed, err)
	case contains(errMsg, "failed to decode image"):
		return WrapError(ErrInvalidInput, err)
	default:
		return WrapError(ErrInternalError, err)
	}
}

// contains checks if a string contains a substring (case-insensitive)
func contains(s, substr string) bool {
	return len(s) >= len(substr) &&
		(s == substr ||
			(len(s) > len(substr) &&
				(s[:len(substr)] == substr ||
					s[len(s)-len(substr):] == substr ||
					containsMiddle(s, substr))))
}

// containsMiddle checks if substring exists in the middle of string
func containsMiddle(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// ValidationError represents input validation errors
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error on field '%s': %s", e.Field, e.Message)
}

// ValidationErrors represents multiple validation errors
type ValidationErrors struct {
	Errors []ValidationError `json:"errors"`
}

func (e *ValidationErrors) Error() string {
	if len(e.Errors) == 0 {
		return "validation errors"
	}
	if len(e.Errors) == 1 {
		return e.Errors[0].Error()
	}
	return fmt.Sprintf("validation errors: %d issues found", len(e.Errors))
}

// Add appends a validation error
func (e *ValidationErrors) Add(field, message string) {
	e.Errors = append(e.Errors, ValidationError{
		Field:   field,
		Message: message,
	})
}

// HasErrors returns true if there are validation errors
func (e *ValidationErrors) HasErrors() bool {
	return len(e.Errors) > 0
}

// ToWatermarkError converts validation errors to a WatermarkError
func (e *ValidationErrors) ToWatermarkError() *WatermarkError {
	if !e.HasErrors() {
		return nil
	}

	return NewWatermarkError(ErrInvalidInput, e.Error())
}
