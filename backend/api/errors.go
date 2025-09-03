package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"go.opentelemetry.io/otel/trace"
)

// ErrorCode represents standardized error codes
type ErrorCode string

const (
	// Client errors (4xx)
	ErrorCodeBadRequest          ErrorCode = "BAD_REQUEST"
	ErrorCodeInvalidInput        ErrorCode = "INVALID_INPUT"
	ErrorCodeUnsupportedMedia    ErrorCode = "UNSUPPORTED_MEDIA"
	ErrorCodePayloadTooLarge     ErrorCode = "PAYLOAD_TOO_LARGE"
	ErrorCodeImageTooSmall       ErrorCode = "IMAGE_TOO_SMALL"
	ErrorCodeIdempotencyConflict ErrorCode = "IDEMPOTENCY_CONFLICT"
	ErrorCodeTemplateNotFound    ErrorCode = "TEMPLATE_NOT_FOUND"
	ErrorCodeInvalidTemplate     ErrorCode = "INVALID_TEMPLATE"

	// Server errors (5xx)
	ErrorCodeInternalError      ErrorCode = "INTERNAL_ERROR"
	ErrorCodeDatabaseError      ErrorCode = "DATABASE_ERROR"
	ErrorCodeCryptoError        ErrorCode = "CRYPTO_ERROR"
	ErrorCodeWatermarkError     ErrorCode = "WATERMARK_ERROR"
	ErrorCodeConfigurationError ErrorCode = "CONFIGURATION_ERROR"
)

// AppError represents an application error with context
type AppError struct {
	Code       ErrorCode              `json:"code"`
	Message    string                 `json:"message"`
	Details    string                 `json:"details,omitempty"`
	TraceID    string                 `json:"trace_id,omitempty"`
	RequestID  string                 `json:"request_id,omitempty"`
	Fields     map[string]interface{} `json:"fields,omitempty"`
	StatusCode int                    `json:"-"`
	Cause      error                  `json:"-"`
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Details != "" {
		return fmt.Sprintf("%s: %s - %s", e.Code, e.Message, e.Details)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Unwrap implements error unwrapping
func (e *AppError) Unwrap() error {
	return e.Cause
}

// WithField adds a field to the error
func (e *AppError) WithField(key string, value interface{}) *AppError {
	if e.Fields == nil {
		e.Fields = make(map[string]interface{})
	}
	e.Fields[key] = value
	return e
}

// WithFields adds multiple fields to the error
func (e *AppError) WithFields(fields map[string]interface{}) *AppError {
	if e.Fields == nil {
		e.Fields = make(map[string]interface{})
	}
	for k, v := range fields {
		e.Fields[k] = v
	}
	return e
}

// WithContext adds trace and request ID from context
func (e *AppError) WithContext(ctx context.Context) *AppError {
	// Extract trace ID
	span := trace.SpanFromContext(ctx)
	if span.SpanContext().IsValid() {
		e.TraceID = span.SpanContext().TraceID().String()
	}

	// Extract request ID if available
	if requestID := GetRequestID(ctx); requestID != "" {
		e.RequestID = requestID
	}

	return e
}

// NewError creates a new application error
func NewError(code ErrorCode, message string) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		StatusCode: getStatusCodeForErrorCode(code),
	}
}

// NewErrorWithDetails creates a new application error with details
func NewErrorWithDetails(code ErrorCode, message, details string) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		Details:    details,
		StatusCode: getStatusCodeForErrorCode(code),
	}
}

// NewErrorWithCause creates a new application error wrapping another error
func NewErrorWithCause(code ErrorCode, message string, cause error) *AppError {
	details := ""
	if cause != nil {
		details = cause.Error()
	}

	return &AppError{
		Code:       code,
		Message:    message,
		Details:    details,
		StatusCode: getStatusCodeForErrorCode(code),
		Cause:      cause,
	}
}

// getStatusCodeForErrorCode maps error codes to HTTP status codes
func getStatusCodeForErrorCode(code ErrorCode) int {
	switch code {
	case ErrorCodeBadRequest, ErrorCodeInvalidInput, ErrorCodeInvalidTemplate:
		return http.StatusBadRequest
	case ErrorCodeUnsupportedMedia:
		return http.StatusUnsupportedMediaType
	case ErrorCodePayloadTooLarge:
		return http.StatusRequestEntityTooLarge
	case ErrorCodeImageTooSmall:
		return http.StatusUnprocessableEntity
	case ErrorCodeIdempotencyConflict:
		return http.StatusConflict
	case ErrorCodeTemplateNotFound:
		return http.StatusNotFound
	default:
		return http.StatusInternalServerError
	}
}

// ErrorResponse represents the JSON structure for error responses
type ErrorResponse struct {
	Error *AppError `json:"error"`
}

// WriteErrorResponse writes an error response to the HTTP response writer
func WriteErrorResponse(w http.ResponseWriter, err *AppError) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(err.StatusCode)

	response := ErrorResponse{Error: err}

	if encodeErr := json.NewEncoder(w).Encode(response); encodeErr != nil {
		// If we can't encode the error, write a simple text response
		w.Header().Set("Content-Type", "text/plain")
		fmt.Fprintf(w, "Internal error occurred while encoding error response: %v", encodeErr)
	}
}

// HandleError converts various error types to AppError and writes response
func HandleError(ctx context.Context, w http.ResponseWriter, err error) {
	var appErr *AppError

	// Check if it's already an AppError
	if e, ok := err.(*AppError); ok {
		appErr = e
	} else {
		// Convert to internal error
		appErr = NewErrorWithCause(ErrorCodeInternalError, "An internal error occurred", err)
	}

	// Add context information
	appErr = appErr.WithContext(ctx)

	WriteErrorResponse(w, appErr)
}

// Predefined error constructors for common cases

// BadRequestError creates a bad request error
func BadRequestError(message string) *AppError {
	return NewError(ErrorCodeBadRequest, message)
}

// InvalidInputError creates an invalid input error
func InvalidInputError(field, reason string) *AppError {
	return NewError(ErrorCodeInvalidInput, fmt.Sprintf("Invalid %s: %s", field, reason)).
		WithField("field", field).
		WithField("reason", reason)
}

// UnsupportedMediaError creates an unsupported media type error
func UnsupportedMediaError(mediaType string) *AppError {
	return NewError(ErrorCodeUnsupportedMedia, fmt.Sprintf("Unsupported media type: %s", mediaType)).
		WithField("media_type", mediaType)
}

// PayloadTooLargeError creates a payload too large error
func PayloadTooLargeError(maxSize int64) *AppError {
	return NewError(ErrorCodePayloadTooLarge, fmt.Sprintf("Payload too large. Maximum size: %d bytes", maxSize)).
		WithField("max_size_bytes", maxSize)
}

// ImageTooSmallError creates an image too small error
func ImageTooSmallError(width, height, minSize int) *AppError {
	return NewError(ErrorCodeImageTooSmall,
		fmt.Sprintf("Image too small for watermarking. Size: %dx%d, minimum: %dx%d", width, height, minSize, minSize)).
		WithField("image_width", width).
		WithField("image_height", height).
		WithField("min_size", minSize)
}

// IdempotencyConflictError creates an idempotency conflict error
func IdempotencyConflictError(key string) *AppError {
	return NewError(ErrorCodeIdempotencyConflict,
		fmt.Sprintf("Idempotency key reused with different request: %s", key)).
		WithField("idempotency_key", key)
}

// TemplateNotFoundError creates a template not found error
func TemplateNotFoundError(templateID string) *AppError {
	return NewError(ErrorCodeTemplateNotFound, fmt.Sprintf("Template not found: %s", templateID)).
		WithField("template_id", templateID)
}

// InternalError creates an internal server error
func InternalError(message string) *AppError {
	return NewError(ErrorCodeInternalError, message)
}

// DatabaseError creates a database error
func DatabaseError(operation string, cause error) *AppError {
	return NewErrorWithCause(ErrorCodeDatabaseError,
		fmt.Sprintf("Database operation failed: %s", operation), cause).
		WithField("operation", operation)
}

// CryptoError creates a cryptographic error
func CryptoError(operation string, cause error) *AppError {
	return NewErrorWithCause(ErrorCodeCryptoError,
		fmt.Sprintf("Cryptographic operation failed: %s", operation), cause).
		WithField("operation", operation)
}

// WatermarkError creates a watermark processing error
func WatermarkError(operation string, cause error) *AppError {
	return NewErrorWithCause(ErrorCodeWatermarkError,
		fmt.Sprintf("Watermark operation failed: %s", operation), cause).
		WithField("operation", operation)
}
