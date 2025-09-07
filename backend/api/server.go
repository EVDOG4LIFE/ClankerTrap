package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	"go.opentelemetry.io/otel/trace"

	"github.com/evdog/clankertrap/backend/core"
	"github.com/evdog/clankertrap/backend/crypto"
	"github.com/evdog/clankertrap/backend/observability"
	"github.com/evdog/clankertrap/backend/store"
)

// Server represents the HTTP server
type Server struct {
	httpServer    *http.Server
	logger        *observability.Logger
	otelManager   *observability.OTELManager
	healthHandler *HealthHandler
	validator     *Validator
	store         store.Store
	keyManager    *crypto.KeyManager
	keyPair       *crypto.KeyPair
}

// ServerConfig contains server configuration
type ServerConfig struct {
	Addr        string
	Logger      *observability.Logger
	OTELManager *observability.OTELManager
	Store       store.Store
	Validator   *Validator
	KeyManager  *crypto.KeyManager
	KeyPair     *crypto.KeyPair
}

// NewServer creates a new HTTP server
func NewServer(config ServerConfig) *Server {
	server := &Server{
		logger:        config.Logger,
		otelManager:   config.OTELManager,
		store:         config.Store,
		validator:     config.Validator,
		keyManager:    config.KeyManager,
		keyPair:       config.KeyPair,
		healthHandler: NewHealthHandler(config.Store),
	}

	// Create router
	router := server.setupRoutes()

	// Create HTTP server
	server.httpServer = &http.Server{
		Addr:         config.Addr,
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return server
}

// setupRoutes configures all routes and middleware
func (s *Server) setupRoutes() *mux.Router {
	router := mux.NewRouter()

	// Setup middleware chain
	middleware := ChainMiddleware(
		SecurityHeadersMiddleware(),
		CORSMiddleware(),
		RecoveryMiddleware(s.logger),
		RequestIDMiddleware(),
		LoggingMiddleware(s.logger),
		ContentTypeMiddleware(),
		RateLimitMiddleware(),
	)

	// Apply middleware to all routes
	router.Use(mux.MiddlewareFunc(middleware))

	// Health endpoints (no auth required)
	router.HandleFunc("/healthz", s.healthHandler.LivenessHandler()).Methods("GET")
	router.HandleFunc("/readyz", s.healthHandler.ReadinessHandler()).Methods("GET")
	router.HandleFunc("/health", s.healthHandler.DetailedHealthHandler()).Methods("GET")
	router.HandleFunc("/version", s.healthHandler.VersionHandler()).Methods("GET")

	// API v1 routes
	apiV1 := router.PathPrefix("/api/v1").Subrouter()
	s.setupAPIV1Routes(apiV1)

	// Static file serving for frontend (will be implemented later)
	router.PathPrefix("/").Handler(http.HandlerFunc(s.staticFileHandler()))

	return router
}

// setupAPIV1Routes configures API v1 routes
func (s *Server) setupAPIV1Routes(router *mux.Router) {
	// Templates endpoint
	router.HandleFunc("/templates", s.listTemplatesHandler()).Methods("GET")

	// Watermark endpoints (to be implemented in api-handlers milestone)
	router.HandleFunc("/watermark", s.watermarkHandler()).Methods("POST")
	router.HandleFunc("/extract", s.extractHandler()).Methods("POST")
}

// API handlers implementation

// listTemplatesHandler returns all available watermark templates
func (s *Server) listTemplatesHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		span := trace.SpanFromContext(ctx)
		defer span.End()

		// List active templates from database
		templates, err := s.store.ListActiveTemplates(ctx)
		if err != nil {
			s.logger.Error("Failed to list templates", err, "request_id", GetRequestID(ctx))
			HandleError(ctx, w, DatabaseError("list templates", err))
			return
		}

		// Convert to response format
		type TemplateResponse struct {
			TemplateID string `json:"template_id"`
			Name       string `json:"name"`
			Prompt     string `json:"prompt"`
			Tags       string `json:"tags,omitempty"`
		}

		var response []TemplateResponse
		for _, template := range templates {
			response = append(response, TemplateResponse{
				TemplateID: template.TemplateID,
				Name:       template.Name,
				Prompt:     template.Prompt,
				Tags:       template.Tags,
			})
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		if err := json.NewEncoder(w).Encode(response); err != nil {
			s.logger.Error("Failed to encode templates response", err, "request_id", GetRequestID(ctx))
		}
	}
}

// watermarkHandler embeds a watermark into an uploaded image
func (s *Server) watermarkHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		span := trace.SpanFromContext(ctx)
		defer span.End()

		s.logger.Info("Processing watermark request", "request_id", GetRequestID(ctx))

		// Parse multipart form
		if err := r.ParseMultipartForm(32 << 20); err != nil { // 32MB max
			s.logger.Warn("Failed to parse multipart form", "error", err, "request_id", GetRequestID(ctx))
			HandleError(ctx, w, BadRequestError("Invalid multipart form data"))
			return
		}

		// Extract form values
		templateID := r.FormValue("template_id")
		scheme := r.FormValue("scheme")
		idempotencyKey := r.FormValue("idempotency_key")

		// Validate form values
		if validationErrors := s.validator.ValidateRequestBody(templateID, scheme, idempotencyKey); len(validationErrors) > 0 {
			HandleError(ctx, w, validationErrors[0])
			return
		}

		// Handle idempotency if key provided
		if idempotencyKey != "" {
			if handled, err := s.handleIdempotency(ctx, w, r, "watermark", idempotencyKey); err != nil {
				HandleError(ctx, w, err)
				return
			} else if handled {
				return // Response already sent
			}
		}

		// Get uploaded file
		file, fileHeader, err := r.FormFile("image")
		if err != nil {
			s.logger.Warn("No image file in request", "error", err, "request_id", GetRequestID(ctx))
			HandleError(ctx, w, InvalidInputError("image", "file is required"))
			return
		}
		defer file.Close()

		// Validate file
		validationResult, err := s.validator.ValidateFile(fileHeader)
		if err != nil {
			s.logger.Error("File validation failed", err, "request_id", GetRequestID(ctx))
			HandleError(ctx, w, InternalError("File validation failed"))
			return
		}

		if !validationResult.IsValid {
			HandleError(ctx, w, validationResult.Errors[0])
			return
		}

		// Create issuance service
		issuanceService := s.createIssuanceService()

		// Determine image format from media type
		format := "jpeg"
		if validationResult.MediaType == "image/png" {
			format = "png"
		}

		// Create issuance request
		issuanceReq := &core.IssuanceRequest{
			ImageData:   validationResult.Data,
			ImageFormat: format,
			TemplateID:  templateID,
			Scheme:      scheme,
			TenantID:    "t_local", // Default tenant for POC
			Visibility:  r.FormValue("visibility"),
		}

		// Process watermarking
		response := issuanceService.IssueWatermark(issuanceReq)
		if !response.Success {
			s.logger.Error("Watermarking failed", response.Error,
				"template_id", templateID, "request_id", GetRequestID(ctx))
			HandleError(ctx, w, WatermarkError("embedding", response.Error))
			return
		}

		// Record successful idempotency response if key provided
		if idempotencyKey != "" {
			if err := s.recordIdempotencySuccess(ctx, "watermark", idempotencyKey, r, response); err != nil {
				s.logger.Warn("Failed to record idempotency success", "error", err, "request_id", GetRequestID(ctx))
			}
		}

		// Set response headers
		for key, value := range response.Headers {
			w.Header().Set(key, value)
		}

		w.WriteHeader(http.StatusOK)
		w.Write(response.WatermarkedImage)

		s.logger.Info("Watermark request completed successfully",
			"issuance_id", response.IssuanceID, "template_id", templateID, "request_id", GetRequestID(ctx))
	}
}

// extractHandler verifies and extracts watermark information from an uploaded image
func (s *Server) extractHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		span := trace.SpanFromContext(ctx)
		defer span.End()

		s.logger.Info("Processing extraction request", "request_id", GetRequestID(ctx))

		// Parse multipart form
		if err := r.ParseMultipartForm(32 << 20); err != nil { // 32MB max
			s.logger.Warn("Failed to parse multipart form", "error", err, "request_id", GetRequestID(ctx))
			HandleError(ctx, w, BadRequestError("Invalid multipart form data"))
			return
		}

		// Extract optional idempotency key
		idempotencyKey := r.FormValue("idempotency_key")
		if idempotencyKey != "" {
			if err := s.validator.ValidateIdempotencyKey(idempotencyKey); err != nil {
				HandleError(ctx, w, err)
				return
			}

			// Handle idempotency if key provided
			if handled, err := s.handleIdempotency(ctx, w, r, "extract", idempotencyKey); err != nil {
				HandleError(ctx, w, err)
				return
			} else if handled {
				return // Response already sent
			}
		}

		// Get uploaded file
		file, fileHeader, err := r.FormFile("image")
		if err != nil {
			s.logger.Warn("No image file in request", "error", err, "request_id", GetRequestID(ctx))
			HandleError(ctx, w, InvalidInputError("image", "file is required"))
			return
		}
		defer file.Close()

		// Validate file
		validationResult, err := s.validator.ValidateFile(fileHeader)
		if err != nil {
			s.logger.Error("File validation failed", err, "request_id", GetRequestID(ctx))
			HandleError(ctx, w, InternalError("File validation failed"))
			return
		}

		if !validationResult.IsValid {
			HandleError(ctx, w, validationResult.Errors[0])
			return
		}

		// Create verification service
		verificationService := s.createVerificationService()

		// Determine image format from media type
		format := "jpeg"
		if validationResult.MediaType == "image/png" {
			format = "png"
		}

		// Create verification request
		verificationReq := &core.VerificationRequest{
			ImageData:   validationResult.Data,
			ImageFormat: format,
		}

		// Process verification
		response := verificationService.VerifyWatermark(verificationReq)
		if response.Error != nil {
			s.logger.Error("Verification failed", response.Error, "request_id", GetRequestID(ctx))
			HandleError(ctx, w, WatermarkError("extraction", response.Error))
			return
		}

		// Record successful idempotency response if key provided
		if idempotencyKey != "" {
			if err := s.recordIdempotencySuccess(ctx, "extract", idempotencyKey, r, response); err != nil {
				s.logger.Warn("Failed to record idempotency success", "error", err, "request_id", GetRequestID(ctx))
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		if err := json.NewEncoder(w).Encode(response); err != nil {
			s.logger.Error("Failed to encode verification response", err, "request_id", GetRequestID(ctx))
		}

		s.logger.Info("Extraction request completed successfully",
			"present", response.Present, "request_id", GetRequestID(ctx))
	}
}

func (s *Server) staticFileHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Serve frontend static files with SPA fallback
		staticDirs := []string{"/app/frontend/dist", "frontend/dist"}

		var staticDir string
		for _, dir := range staticDirs {
			if fi, err := os.Stat(dir); err == nil && fi.IsDir() {
				staticDir = dir
				break
			}
		}

		if staticDir == "" {
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusOK)
			fmt.Fprintf(w, "<!DOCTYPE html><html><head><title>ClankerTrap</title></head><body><h1>ClankerTrap</h1><p>Frontend build not found. Run npm run build in frontend/.</p></body></html>")
			return
		}

		requestedPath := r.URL.Path
		if requestedPath == "/" {
			requestedPath = "/index.html"
		}

		fullPath := staticDir + requestedPath
		if _, err := os.Stat(fullPath); err == nil {
			http.ServeFile(w, r, fullPath)
			return
		}

		http.ServeFile(w, r, staticDir+"/index.html")
	}
}

// Start starts the HTTP server
func (s *Server) Start() error {
	s.logger.Info("Starting HTTP server",
		"addr", s.httpServer.Addr,
	)

	// Start server in a goroutine
	errChan := make(chan error, 1)
	go func() {
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errChan <- fmt.Errorf("HTTP server failed: %w", err)
		}
	}()

	// Wait for shutdown signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errChan:
		return err
	case sig := <-sigChan:
		s.logger.Info("Received shutdown signal", "signal", sig.String())
		return s.shutdown()
	}
}

// shutdown gracefully shuts down the server
func (s *Server) shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	s.logger.Info("Shutting down HTTP server")

	// Shutdown HTTP server
	if err := s.httpServer.Shutdown(ctx); err != nil {
		s.logger.Error("HTTP server shutdown failed", err)
		return fmt.Errorf("HTTP server shutdown failed: %w", err)
	}

	// Shutdown OpenTelemetry
	if s.otelManager != nil {
		if err := s.otelManager.Shutdown(ctx); err != nil {
			s.logger.Error("OTEL shutdown failed", err)
		}
	}

	// Close database
	if s.store != nil {
		if err := s.store.Close(); err != nil {
			s.logger.Error("Database close failed", err)
		}
	}

	s.logger.Info("Server shutdown complete")
	return nil
}

// SetReady marks the server as ready (after migrations, etc.)
func (s *Server) SetReady(ready bool, err error) {
	s.healthHandler.SetReady(ready, err)
	if ready {
		s.logger.Info("Server marked as ready")
	} else {
		s.logger.Warn("Server marked as not ready", "error", err)
	}
}

// Helper methods for service creation

// createIssuanceService creates a new issuance service instance
func (s *Server) createIssuanceService() *core.IssuanceService {
	return core.NewIssuanceService(s.store, s.keyManager, s.keyPair)
}

// createVerificationService creates a new verification service instance
func (s *Server) createVerificationService() *core.VerificationService {
	return core.NewVerificationService(s.store, s.keyPair)
}

// Idempotency handling methods

// handleIdempotency checks for existing idempotency key and returns cached response if found
func (s *Server) handleIdempotency(ctx context.Context, w http.ResponseWriter, r *http.Request, endpoint, key string) (bool, *AppError) {
	// Create request fingerprint
	requestFingerprint := s.computeRequestFingerprint(r)

	// Check if idempotency key exists
	existing, err := s.store.GetIdempotencyKey(ctx, "t_local", endpoint, key)
	if err != nil {
		// Key doesn't exist, continue with normal processing
		return false, nil
	}

	// Check if request fingerprint matches
	if existing.RequestFingerprint != requestFingerprint {
		return true, IdempotencyConflictError(key)
	}

	// Check if processing is still in progress
	if existing.Status == int(store.IdempotencyStatusProcessing) {
		return true, NewError(ErrorCodeInternalError, "Request is still being processed")
	}

	// Return cached response based on status
	if existing.Status == int(store.IdempotencyStatusCompleted) {
		// TODO: Decode and return cached response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(existing.ResponseFingerprint))
		return true, nil
	}

	// Failed status - return error
	return true, NewError(ErrorCodeInternalError, "Previous request failed")
}

// recordIdempotencySuccess records a successful idempotency response
func (s *Server) recordIdempotencySuccess(ctx context.Context, endpoint, key string, r *http.Request, response interface{}) error {
	requestFingerprint := s.computeRequestFingerprint(r)

	// Serialize response (simplified for POC)
	responseData, err := json.Marshal(response)
	if err != nil {
		return fmt.Errorf("failed to serialize response: %w", err)
	}

	// Create idempotency record
	idempotencyKey := &store.IdempotencyKey{
		TenantID:            "t_local",
		Endpoint:            endpoint,
		Key:                 key,
		RequestFingerprint:  requestFingerprint,
		ResponseFingerprint: string(responseData),
		CreatedAt:           time.Now().UTC(),
		Status:              int(store.IdempotencyStatusCompleted),
	}

	return s.store.CreateIdempotencyKey(ctx, idempotencyKey)
}

// computeRequestFingerprint creates a fingerprint of the request for idempotency checking
func (s *Server) computeRequestFingerprint(r *http.Request) string {
	// For POC, use a simple approach - in production, this would include
	// request body hash, relevant headers, etc.
	return fmt.Sprintf("%s:%s:%s", r.Method, r.URL.Path, r.Header.Get("Content-Type"))
}
