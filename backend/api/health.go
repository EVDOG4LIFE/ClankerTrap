package api

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/evdog/clankertrap/backend/store"
	"github.com/evdog/clankertrap/backend/version"
)

// HealthHandler handles health check endpoints
type HealthHandler struct {
	store        store.Store
	startTime    time.Time
	isReady      bool
	readinessErr error
}

// NewHealthHandler creates a new health handler
func NewHealthHandler(store store.Store) *HealthHandler {
	return &HealthHandler{
		store:     store,
		startTime: time.Now(),
		isReady:   false,
	}
}

// SetReady marks the service as ready
func (h *HealthHandler) SetReady(ready bool, err error) {
	h.isReady = ready
	h.readinessErr = err
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status    string            `json:"status"`
	Timestamp time.Time         `json:"timestamp"`
	Version   version.Info      `json:"version"`
	Uptime    string            `json:"uptime"`
	Checks    map[string]string `json:"checks,omitempty"`
}

// ReadinessResponse represents the readiness check response
type ReadinessResponse struct {
	Status    string            `json:"status"`
	Timestamp time.Time         `json:"timestamp"`
	Ready     bool              `json:"ready"`
	Checks    map[string]string `json:"checks"`
	Error     string            `json:"error,omitempty"`
}

// LivenessHandler handles GET /healthz - liveness probe
func (h *HealthHandler) LivenessHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		response := HealthResponse{
			Status:    "healthy",
			Timestamp: time.Now().UTC(),
			Version:   version.GetInfo(),
			Uptime:    time.Since(h.startTime).String(),
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
	}
}

// ReadinessHandler handles GET /readyz - readiness probe
func (h *HealthHandler) ReadinessHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		checks := make(map[string]string)
		ready := h.isReady
		var errorMsg string

		// Check database connectivity
		if h.store != nil {
			if err := h.store.Health(ctx); err != nil {
				checks["database"] = "unhealthy: " + err.Error()
				ready = false
			} else {
				checks["database"] = "healthy"
			}
		}

		// Check if migrations completed
		if h.readinessErr != nil {
			checks["migrations"] = "failed: " + h.readinessErr.Error()
			ready = false
			errorMsg = h.readinessErr.Error()
		} else if h.isReady {
			checks["migrations"] = "completed"
		} else {
			checks["migrations"] = "pending"
			ready = false
		}

		response := ReadinessResponse{
			Status:    getStatusFromReady(ready),
			Timestamp: time.Now().UTC(),
			Ready:     ready,
			Checks:    checks,
		}

		if errorMsg != "" {
			response.Error = errorMsg
		}

		statusCode := http.StatusOK
		if !ready {
			statusCode = http.StatusServiceUnavailable
		}

		w.WriteHeader(statusCode)
		json.NewEncoder(w).Encode(response)
	}
}

// DetailedHealthHandler handles GET /health - detailed health check
func (h *HealthHandler) DetailedHealthHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		checks := make(map[string]string)
		allHealthy := true

		// Check database connectivity
		if h.store != nil {
			if err := h.store.Health(ctx); err != nil {
				checks["database"] = "unhealthy: " + err.Error()
				allHealthy = false
			} else {
				checks["database"] = "healthy"
			}
		}

		// Check disk space (simplified check)
		checks["disk"] = "healthy" // TODO: Implement actual disk space check

		// Check memory usage (simplified check)
		checks["memory"] = "healthy" // TODO: Implement actual memory check

		response := HealthResponse{
			Status:    getStatusFromHealthy(allHealthy),
			Timestamp: time.Now().UTC(),
			Version:   version.GetInfo(),
			Uptime:    time.Since(h.startTime).String(),
			Checks:    checks,
		}

		statusCode := http.StatusOK
		if !allHealthy {
			statusCode = http.StatusServiceUnavailable
		}

		w.WriteHeader(statusCode)
		json.NewEncoder(w).Encode(response)
	}
}

// VersionHandler handles GET /version - version information
func (h *HealthHandler) VersionHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		response := version.GetInfo()

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
	}
}

// getStatusFromReady converts readiness to status string
func getStatusFromReady(ready bool) string {
	if ready {
		return "ready"
	}
	return "not ready"
}

// getStatusFromHealthy converts health status to string
func getStatusFromHealthy(healthy bool) string {
	if healthy {
		return "healthy"
	}
	return "unhealthy"
}
