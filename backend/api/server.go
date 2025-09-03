package api

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"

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
}

// ServerConfig contains server configuration
type ServerConfig struct {
	Addr        string
	Logger      *observability.Logger
	OTELManager *observability.OTELManager
	Store       store.Store
	Validator   *Validator
}

// NewServer creates a new HTTP server
func NewServer(config ServerConfig) *Server {
	server := &Server{
		logger:        config.Logger,
		otelManager:   config.OTELManager,
		store:         config.Store,
		validator:     config.Validator,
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

// Placeholder handlers - these will be implemented in the api-handlers milestone
func (s *Server) listTemplatesHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO: Implement in api-handlers milestone
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotImplemented)
		fmt.Fprintf(w, `{"error": "Not implemented yet"}`)
	}
}

func (s *Server) watermarkHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO: Implement in api-handlers milestone
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotImplemented)
		fmt.Fprintf(w, `{"error": "Not implemented yet"}`)
	}
}

func (s *Server) extractHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO: Implement in api-handlers milestone
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotImplemented)
		fmt.Fprintf(w, `{"error": "Not implemented yet"}`)
	}
}

func (s *Server) staticFileHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO: Implement frontend static file serving
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `
<!DOCTYPE html>
<html>
<head>
    <title>ClankerTrap POC</title>
</head>
<body>
    <h1>ClankerTrap POC</h1>
    <p>Backend is running. Frontend will be implemented in the frontend milestone.</p>
    <p>API endpoints:</p>
    <ul>
        <li><a href="/healthz">Health Check</a></li>
        <li><a href="/readyz">Readiness Check</a></li>
        <li><a href="/version">Version Info</a></li>
        <li><a href="/api/v1/templates">Templates</a></li>
    </ul>
</body>
</html>`)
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
