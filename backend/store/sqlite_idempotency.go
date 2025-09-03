package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// Idempotency operations

func (s *SQLiteStore) GetIdempotencyKey(ctx context.Context, tenantID, endpoint, key string) (*IdempotencyKey, error) {
	query := `SELECT tenant_id, endpoint, key, request_fingerprint, response_fingerprint, created_at, status 
			  FROM idempotency_keys WHERE tenant_id = ? AND endpoint = ? AND key = ?`

	row := s.db.QueryRowContext(ctx, query, tenantID, endpoint, key)

	var idempotencyKey IdempotencyKey
	var createdAtStr string

	err := row.Scan(&idempotencyKey.TenantID, &idempotencyKey.Endpoint, &idempotencyKey.Key,
		&idempotencyKey.RequestFingerprint, &idempotencyKey.ResponseFingerprint,
		&createdAtStr, &idempotencyKey.Status)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("idempotency key not found: %s/%s/%s", tenantID, endpoint, key)
		}
		return nil, fmt.Errorf("failed to get idempotency key: %w", err)
	}

	idempotencyKey.CreatedAt, err = time.Parse(time.RFC3339, createdAtStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse created_at: %w", err)
	}

	return &idempotencyKey, nil
}

func (s *SQLiteStore) CreateIdempotencyKey(ctx context.Context, idempotencyKey *IdempotencyKey) error {
	query := `INSERT INTO idempotency_keys (tenant_id, endpoint, key, request_fingerprint, response_fingerprint, created_at, status) 
			  VALUES (?, ?, ?, ?, ?, ?, ?)`

	_, err := s.db.ExecContext(ctx, query, idempotencyKey.TenantID, idempotencyKey.Endpoint,
		idempotencyKey.Key, idempotencyKey.RequestFingerprint, idempotencyKey.ResponseFingerprint,
		idempotencyKey.CreatedAt.Format(time.RFC3339), idempotencyKey.Status)
	if err != nil {
		return fmt.Errorf("failed to create idempotency key: %w", err)
	}

	return nil
}

func (s *SQLiteStore) UpdateIdempotencyKey(ctx context.Context, idempotencyKey *IdempotencyKey) error {
	query := `UPDATE idempotency_keys SET request_fingerprint = ?, response_fingerprint = ?, status = ? 
			  WHERE tenant_id = ? AND endpoint = ? AND key = ?`

	result, err := s.db.ExecContext(ctx, query, idempotencyKey.RequestFingerprint,
		idempotencyKey.ResponseFingerprint, idempotencyKey.Status,
		idempotencyKey.TenantID, idempotencyKey.Endpoint, idempotencyKey.Key)
	if err != nil {
		return fmt.Errorf("failed to update idempotency key: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("idempotency key not found: %s/%s/%s",
			idempotencyKey.TenantID, idempotencyKey.Endpoint, idempotencyKey.Key)
	}

	return nil
}
