package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/evdog/clankertrap/backend/api"
	"github.com/evdog/clankertrap/backend/crypto"
	"github.com/evdog/clankertrap/backend/internal/config"
	"github.com/evdog/clankertrap/backend/observability"
	"github.com/evdog/clankertrap/backend/store"
	"github.com/evdog/clankertrap/backend/version"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize logger
	logger := observability.NewLogger(observability.LogLevel(cfg.LogLevel))
	logger.Info("Starting ClankerTrap",
		"version", version.Version,
		"go_version", version.GoVersion,
		"api_version", version.APIVersion,
		"algo_version", version.AlgoVersion,
	)

	// Initialize OpenTelemetry (optional)
	var otelManager *observability.OTELManager
	if cfg.IsOTELEnabled() {
		otelConfig := observability.OTELConfig{
			Endpoint:    cfg.OTELEndpoint,
			ServiceName: "clankertrap",
			Environment: "local", // TODO: Make this configurable
		}

		otelManager, err = observability.NewOTELManager(otelConfig)
		if err != nil {
			logger.Error("Failed to initialize OpenTelemetry", err)
			// Continue without OTEL rather than failing
			otelManager = nil
		} else {
			logger.Info("OpenTelemetry initialized", "endpoint", cfg.OTELEndpoint)

			// Set algorithm version metric
			otelManager.SetAlgoVersion(context.Background(), version.AlgoVersion)
		}
	}

	// Initialize database
	logger.Info("Initializing database", "path", cfg.DBPath)
	database, err := store.NewSQLiteStore(cfg.DBPath)
	if err != nil {
		logger.Error("Failed to initialize database", err)
		os.Exit(1)
	}
	defer database.Close()

	// Run database migrations
	logger.Info("Running database migrations")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := database.Migrate(ctx); err != nil {
		logger.Error("Database migrations failed", err)
		os.Exit(1)
	}
	logger.Info("Database migrations completed")

	// Initialize cryptographic keys
	logger.Info("Initializing cryptographic keys")
	keyPath := filepath.Join(filepath.Dir(cfg.DBPath), "keys")
	keyManager := crypto.NewKeyManager(keyPath)

	keyPair, err := keyManager.GetOrCreateKeyPair("default")
	if err != nil {
		logger.Error("Failed to initialize cryptographic keys", err)
		os.Exit(1)
	}
	logger.Info("Cryptographic keys initialized", "key_id", keyPair.KeyID)

	// Store the key in database if it doesn't exist
	keyCtx, keyCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer keyCancel()
	if err := ensureKeyInDatabase(keyCtx, database, keyPair); err != nil {
		logger.Error("Failed to store key in database", err)
		os.Exit(1)
	}

	// Create validator
	validator := api.NewValidator(api.NewValidationConfig(cfg.MaxFileMB, cfg.MaxDimPx))

	// Initialize HTTP server
	serverConfig := api.ServerConfig{
		Addr:        cfg.Addr,
		Logger:      logger,
		OTELManager: otelManager,
		Store:       database,
		Validator:   validator,
		KeyManager:  keyManager,
		KeyPair:     keyPair,
	}

	server := api.NewServer(serverConfig)

	// Mark server as ready
	server.SetReady(true, nil)

	// Start server (this blocks until shutdown)
	logger.Info("Server ready to accept connections")
	if err := server.Start(); err != nil {
		logger.Error("Server failed", err)
		os.Exit(1)
	}

	logger.Info("Server shutdown complete")
}

// ensureKeyInDatabase ensures the key pair is stored in the database
func ensureKeyInDatabase(ctx context.Context, database store.Store, keyPair *crypto.KeyPair) error {
	// Check if tenant exists
	tenant, err := database.GetTenant(ctx, version.TenantID)
	if err != nil {
		// Tenant doesn't exist, this is expected on first run
		// The seed data migration should have created it
		return fmt.Errorf("tenant not found in database (migrations may have failed): %w", err)
	}

	// Check if key already exists
	_, err = database.GetKey(ctx, tenant.TenantID, keyPair.KeyID)
	if err == nil {
		// Key already exists
		return nil
	}

	// Key doesn't exist, create it
	key := &store.Key{
		TenantID:  tenant.TenantID,
		KeyID:     keyPair.KeyID,
		PublicKey: keyPair.GetPublicKeyHex(),
		CreatedAt: time.Now(),
		RevokedAt: nil,
	}

	if err := database.CreateKey(ctx, key); err != nil {
		return fmt.Errorf("failed to create key in database: %w", err)
	}

	return nil
}
