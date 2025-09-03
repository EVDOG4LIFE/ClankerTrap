package observability

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"go.opentelemetry.io/otel/trace"
)

// LogLevel represents logging levels
type LogLevel string

const (
	LogLevelDebug LogLevel = "debug"
	LogLevelInfo  LogLevel = "info"
	LogLevelWarn  LogLevel = "warn"
	LogLevelError LogLevel = "error"
)

// Logger provides structured logging with required fields
type Logger struct {
	slogger *slog.Logger
	level   slog.Level
}

// LogFields contains the required log fields for ClankerTrap
type LogFields struct {
	Timestamp   time.Time `json:"ts"`
	Level       string    `json:"level"`
	Message     string    `json:"msg"`
	TraceID     string    `json:"trace_id,omitempty"`
	SpanID      string    `json:"span_id,omitempty"`
	RequestID   string    `json:"req_id,omitempty"`
	AlgoVersion string    `json:"algo_version,omitempty"`
	Scheme      string    `json:"scheme,omitempty"`
	ImageW      int       `json:"image_w,omitempty"`
	ImageH      int       `json:"image_h,omitempty"`
	BytesIn     int       `json:"bytes_in,omitempty"`
	BytesOut    int       `json:"bytes_out,omitempty"`
	TemplateID  string    `json:"template_id,omitempty"`
	DurationMS  int64     `json:"duration_ms,omitempty"`
	Result      string    `json:"result,omitempty"`
	ErrorCode   string    `json:"err_code,omitempty"`
	Error       string    `json:"error,omitempty"`
}

// NewLogger creates a new structured logger
func NewLogger(level LogLevel) *Logger {
	var slogLevel slog.Level
	switch strings.ToLower(string(level)) {
	case "debug":
		slogLevel = slog.LevelDebug
	case "info":
		slogLevel = slog.LevelInfo
	case "warn":
		slogLevel = slog.LevelWarn
	case "error":
		slogLevel = slog.LevelError
	default:
		slogLevel = slog.LevelInfo
	}

	// Create a custom JSON handler
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slogLevel,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			// Replace the default time key with "ts"
			if a.Key == slog.TimeKey {
				a.Key = "ts"
			}
			// Replace the default level key with "level"
			if a.Key == slog.LevelKey {
				a.Key = "level"
				// Convert level to lowercase string
				a.Value = slog.StringValue(strings.ToLower(a.Value.String()))
			}
			// Replace the default message key with "msg"
			if a.Key == slog.MessageKey {
				a.Key = "msg"
			}
			return a
		},
	})

	return &Logger{
		slogger: slog.New(handler),
		level:   slogLevel,
	}
}

// WithContext creates a logger with trace information from context
func (l *Logger) WithContext(ctx context.Context) *Logger {
	span := trace.SpanFromContext(ctx)
	if !span.IsRecording() {
		return l
	}

	spanContext := span.SpanContext()
	traceID := spanContext.TraceID().String()
	spanID := spanContext.SpanID().String()

	newLogger := &Logger{
		slogger: l.slogger.With(
			"trace_id", traceID,
			"span_id", spanID,
		),
		level: l.level,
	}

	return newLogger
}

// WithRequestID adds a request ID to the logger
func (l *Logger) WithRequestID(requestID string) *Logger {
	return &Logger{
		slogger: l.slogger.With("req_id", requestID),
		level:   l.level,
	}
}

// WithFields adds custom fields to the logger
func (l *Logger) WithFields(fields map[string]interface{}) *Logger {
	args := make([]interface{}, 0, len(fields)*2)
	for k, v := range fields {
		args = append(args, k, v)
	}

	return &Logger{
		slogger: l.slogger.With(args...),
		level:   l.level,
	}
}

// Debug logs a debug message
func (l *Logger) Debug(msg string, fields ...interface{}) {
	l.slogger.Debug(msg, fields...)
}

// Info logs an info message
func (l *Logger) Info(msg string, fields ...interface{}) {
	l.slogger.Info(msg, fields...)
}

// Warn logs a warning message
func (l *Logger) Warn(msg string, fields ...interface{}) {
	l.slogger.Warn(msg, fields...)
}

// Error logs an error message
func (l *Logger) Error(msg string, err error, fields ...interface{}) {
	allFields := make([]interface{}, 0, len(fields)+2)
	if err != nil {
		allFields = append(allFields, "error", err.Error())
	}
	allFields = append(allFields, fields...)
	l.slogger.Error(msg, allFields...)
}

// LogOperation logs a complete operation with duration and result
func (l *Logger) LogOperation(ctx context.Context, operation string, duration time.Duration, result string, fields map[string]interface{}) {
	logger := l.WithContext(ctx)

	logFields := make([]interface{}, 0, len(fields)*2+6)
	logFields = append(logFields,
		"operation", operation,
		"duration_ms", duration.Milliseconds(),
		"result", result,
	)

	for k, v := range fields {
		logFields = append(logFields, k, v)
	}

	logger.Info(fmt.Sprintf("Operation completed: %s", operation), logFields...)
}

// LogWatermarkOperation logs a watermark operation with specific fields
func (l *Logger) LogWatermarkOperation(ctx context.Context, operation string, duration time.Duration,
	algoVersion, scheme, templateID, result string,
	imageW, imageH, bytesIn, bytesOut int, errorCode string) {

	logger := l.WithContext(ctx)

	fields := []interface{}{
		"operation", operation,
		"duration_ms", duration.Milliseconds(),
		"result", result,
		"algo_version", algoVersion,
		"scheme", scheme,
		"template_id", templateID,
		"image_w", imageW,
		"image_h", imageH,
		"bytes_in", bytesIn,
		"bytes_out", bytesOut,
	}

	if errorCode != "" {
		fields = append(fields, "err_code", errorCode)
	}

	if result == "success" {
		logger.Info(fmt.Sprintf("Watermark operation completed: %s", operation), fields...)
	} else {
		logger.Error(fmt.Sprintf("Watermark operation failed: %s", operation), nil, fields...)
	}
}

// LogHTTPRequest logs an HTTP request with standard fields
func (l *Logger) LogHTTPRequest(ctx context.Context, method, path, userAgent string,
	statusCode int, duration time.Duration, bytesIn, bytesOut int) {

	logger := l.WithContext(ctx)

	fields := []interface{}{
		"method", method,
		"path", path,
		"user_agent", userAgent,
		"status_code", statusCode,
		"duration_ms", duration.Milliseconds(),
		"bytes_in", bytesIn,
		"bytes_out", bytesOut,
	}

	if statusCode >= 400 {
		logger.Error("HTTP request failed", nil, fields...)
	} else {
		logger.Info("HTTP request completed", fields...)
	}
}

// IsLevelEnabled checks if a log level is enabled
func (l *Logger) IsLevelEnabled(level LogLevel) bool {
	var checkLevel slog.Level
	switch strings.ToLower(string(level)) {
	case "debug":
		checkLevel = slog.LevelDebug
	case "info":
		checkLevel = slog.LevelInfo
	case "warn":
		checkLevel = slog.LevelWarn
	case "error":
		checkLevel = slog.LevelError
	default:
		checkLevel = slog.LevelInfo
	}

	return l.level <= checkLevel
}

// MarshalLogFields converts a LogFields struct to JSON for testing
func MarshalLogFields(fields LogFields) ([]byte, error) {
	return json.Marshal(fields)
}
