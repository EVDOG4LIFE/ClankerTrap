package store

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/sqlite3"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/mattn/go-sqlite3"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// SQLiteStore implements the Store interface using SQLite
type SQLiteStore struct {
	db *sql.DB
}

// NewSQLiteStore creates a new SQLite store
func NewSQLiteStore(dbPath string) (*SQLiteStore, error) {
	// Ensure the directory exists
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		return nil, fmt.Errorf("failed to create db directory: %w", err)
	}

	// Open SQLite database with WAL mode
	db, err := sql.Open("sqlite3", dbPath+"?_journal_mode=WAL&_foreign_keys=on&_timeout=5000")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Configure connection pool for SQLite
	db.SetMaxOpenConns(1) // SQLite is single-writer
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0) // Don't close idle connections

	store := &SQLiteStore{db: db}

	// Test the connection
	if err := store.Health(context.Background()); err != nil {
		return nil, fmt.Errorf("database health check failed: %w", err)
	}

	return store, nil
}

// Migrate runs database migrations
func (s *SQLiteStore) Migrate(ctx context.Context) error {
	// Create migration source from embedded filesystem
	source, err := iofs.New(migrationsFS, "migrations")
	if err != nil {
		return fmt.Errorf("failed to create migration source: %w", err)
	}

	// Create migration driver
	driver, err := sqlite3.WithInstance(s.db, &sqlite3.Config{})
	if err != nil {
		return fmt.Errorf("failed to create migration driver: %w", err)
	}

	// Create migrator
	m, err := migrate.NewWithInstance("iofs", source, "sqlite3", driver)
	if err != nil {
		return fmt.Errorf("failed to create migrator: %w", err)
	}
	// Note: We don't call m.Close() because it closes the underlying database connection
	// The migrator will be garbage collected

	// Run migrations
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	return nil
}

// Health checks the database connection
func (s *SQLiteStore) Health(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return s.db.PingContext(ctx)
}

// Close closes the database connection
func (s *SQLiteStore) Close() error {
	return s.db.Close()
}

// Tenant operations

func (s *SQLiteStore) GetTenant(ctx context.Context, tenantID string) (*Tenant, error) {
	query := `SELECT tenant_id, name, created_at FROM tenants WHERE tenant_id = ?`

	row := s.db.QueryRowContext(ctx, query, tenantID)

	var tenant Tenant
	var createdAtStr string

	err := row.Scan(&tenant.TenantID, &tenant.Name, &createdAtStr)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("tenant not found: %s", tenantID)
		}
		return nil, fmt.Errorf("failed to get tenant: %w", err)
	}

	tenant.CreatedAt, err = time.Parse(time.RFC3339, createdAtStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse created_at: %w", err)
	}

	return &tenant, nil
}

func (s *SQLiteStore) CreateTenant(ctx context.Context, tenant *Tenant) error {
	query := `INSERT INTO tenants (tenant_id, name, created_at) VALUES (?, ?, ?)`

	_, err := s.db.ExecContext(ctx, query, tenant.TenantID, tenant.Name, tenant.CreatedAt.Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("failed to create tenant: %w", err)
	}

	return nil
}

func (s *SQLiteStore) ListTenants(ctx context.Context) ([]*Tenant, error) {
	query := `SELECT tenant_id, name, created_at FROM tenants ORDER BY created_at`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list tenants: %w", err)
	}
	defer rows.Close()

	var tenants []*Tenant

	for rows.Next() {
		var tenant Tenant
		var createdAtStr string

		if err := rows.Scan(&tenant.TenantID, &tenant.Name, &createdAtStr); err != nil {
			return nil, fmt.Errorf("failed to scan tenant: %w", err)
		}

		tenant.CreatedAt, err = time.Parse(time.RFC3339, createdAtStr)
		if err != nil {
			return nil, fmt.Errorf("failed to parse created_at: %w", err)
		}

		tenants = append(tenants, &tenant)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate tenants: %w", err)
	}

	return tenants, nil
}

// Key operations

func (s *SQLiteStore) GetKey(ctx context.Context, tenantID, keyID string) (*Key, error) {
	query := `SELECT tenant_id, key_id, pubkey, created_at, revoked_at FROM keys WHERE tenant_id = ? AND key_id = ?`

	row := s.db.QueryRowContext(ctx, query, tenantID, keyID)

	var key Key
	var createdAtStr string
	var revokedAtStr sql.NullString

	err := row.Scan(&key.TenantID, &key.KeyID, &key.PublicKey, &createdAtStr, &revokedAtStr)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("key not found: %s/%s", tenantID, keyID)
		}
		return nil, fmt.Errorf("failed to get key: %w", err)
	}

	key.CreatedAt, err = time.Parse(time.RFC3339, createdAtStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse created_at: %w", err)
	}

	if revokedAtStr.Valid {
		revokedAt, err := time.Parse(time.RFC3339, revokedAtStr.String)
		if err != nil {
			return nil, fmt.Errorf("failed to parse revoked_at: %w", err)
		}
		key.RevokedAt = &revokedAt
	}

	return &key, nil
}

func (s *SQLiteStore) CreateKey(ctx context.Context, key *Key) error {
	query := `INSERT INTO keys (tenant_id, key_id, pubkey, created_at, revoked_at) VALUES (?, ?, ?, ?, ?)`

	var revokedAt interface{}
	if key.RevokedAt != nil {
		revokedAt = key.RevokedAt.Format(time.RFC3339)
	}

	_, err := s.db.ExecContext(ctx, query, key.TenantID, key.KeyID, key.PublicKey, key.CreatedAt.Format(time.RFC3339), revokedAt)
	if err != nil {
		return fmt.Errorf("failed to create key: %w", err)
	}

	return nil
}

func (s *SQLiteStore) ListKeys(ctx context.Context, tenantID string) ([]*Key, error) {
	query := `SELECT tenant_id, key_id, pubkey, created_at, revoked_at FROM keys WHERE tenant_id = ? ORDER BY created_at`

	rows, err := s.db.QueryContext(ctx, query, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to list keys: %w", err)
	}
	defer rows.Close()

	var keys []*Key

	for rows.Next() {
		var key Key
		var createdAtStr string
		var revokedAtStr sql.NullString

		if err := rows.Scan(&key.TenantID, &key.KeyID, &key.PublicKey, &createdAtStr, &revokedAtStr); err != nil {
			return nil, fmt.Errorf("failed to scan key: %w", err)
		}

		key.CreatedAt, err = time.Parse(time.RFC3339, createdAtStr)
		if err != nil {
			return nil, fmt.Errorf("failed to parse created_at: %w", err)
		}

		if revokedAtStr.Valid {
			revokedAt, err := time.Parse(time.RFC3339, revokedAtStr.String)
			if err != nil {
				return nil, fmt.Errorf("failed to parse revoked_at: %w", err)
			}
			key.RevokedAt = &revokedAt
		}

		keys = append(keys, &key)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate keys: %w", err)
	}

	return keys, nil
}

func (s *SQLiteStore) RevokeKey(ctx context.Context, tenantID, keyID string) error {
	query := `UPDATE keys SET revoked_at = ? WHERE tenant_id = ? AND key_id = ?`

	revokedAt := time.Now().Format(time.RFC3339)

	result, err := s.db.ExecContext(ctx, query, revokedAt, tenantID, keyID)
	if err != nil {
		return fmt.Errorf("failed to revoke key: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("key not found: %s/%s", tenantID, keyID)
	}

	return nil
}
