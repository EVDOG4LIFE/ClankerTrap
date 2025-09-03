package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// Issuance operations

func (s *SQLiteStore) GetIssuance(ctx context.Context, issuanceID string) (*Issuance, error) {
	query := `SELECT issuance_id, tenant_id, template_id, scheme, algo_version, file_hash, payload_hash, issued_at, bit_capacity, bit_used 
			  FROM issuances WHERE issuance_id = ?`

	row := s.db.QueryRowContext(ctx, query, issuanceID)

	var issuance Issuance
	var issuedAtStr string

	err := row.Scan(&issuance.IssuanceID, &issuance.TenantID, &issuance.TemplateID, &issuance.Scheme,
		&issuance.AlgoVersion, &issuance.FileHash, &issuance.PayloadHash, &issuedAtStr,
		&issuance.BitCapacity, &issuance.BitUsed)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("issuance not found: %s", issuanceID)
		}
		return nil, fmt.Errorf("failed to get issuance: %w", err)
	}

	issuance.IssuedAt, err = time.Parse(time.RFC3339, issuedAtStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse issued_at: %w", err)
	}

	return &issuance, nil
}

func (s *SQLiteStore) CreateIssuance(ctx context.Context, issuance *Issuance) error {
	query := `INSERT INTO issuances (issuance_id, tenant_id, template_id, scheme, algo_version, file_hash, payload_hash, issued_at, bit_capacity, bit_used) 
			  VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := s.db.ExecContext(ctx, query, issuance.IssuanceID, issuance.TenantID, issuance.TemplateID,
		issuance.Scheme, issuance.AlgoVersion, issuance.FileHash, issuance.PayloadHash,
		issuance.IssuedAt.Format(time.RFC3339), issuance.BitCapacity, issuance.BitUsed)
	if err != nil {
		return fmt.Errorf("failed to create issuance: %w", err)
	}

	return nil
}

func (s *SQLiteStore) ListIssuances(ctx context.Context, tenantID string, limit, offset int) ([]*Issuance, error) {
	query := `SELECT issuance_id, tenant_id, template_id, scheme, algo_version, file_hash, payload_hash, issued_at, bit_capacity, bit_used 
			  FROM issuances WHERE tenant_id = ? ORDER BY issued_at DESC LIMIT ? OFFSET ?`

	rows, err := s.db.QueryContext(ctx, query, tenantID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list issuances: %w", err)
	}
	defer rows.Close()

	var issuances []*Issuance

	for rows.Next() {
		var issuance Issuance
		var issuedAtStr string

		if err := rows.Scan(&issuance.IssuanceID, &issuance.TenantID, &issuance.TemplateID,
			&issuance.Scheme, &issuance.AlgoVersion, &issuance.FileHash, &issuance.PayloadHash,
			&issuedAtStr, &issuance.BitCapacity, &issuance.BitUsed); err != nil {
			return nil, fmt.Errorf("failed to scan issuance: %w", err)
		}

		issuance.IssuedAt, err = time.Parse(time.RFC3339, issuedAtStr)
		if err != nil {
			return nil, fmt.Errorf("failed to parse issued_at: %w", err)
		}

		issuances = append(issuances, &issuance)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate issuances: %w", err)
	}

	return issuances, nil
}

func (s *SQLiteStore) GetIssuanceByPayloadHash(ctx context.Context, payloadHash string) (*Issuance, error) {
	query := `SELECT issuance_id, tenant_id, template_id, scheme, algo_version, file_hash, payload_hash, issued_at, bit_capacity, bit_used 
			  FROM issuances WHERE payload_hash = ?`

	row := s.db.QueryRowContext(ctx, query, payloadHash)

	var issuance Issuance
	var issuedAtStr string

	err := row.Scan(&issuance.IssuanceID, &issuance.TenantID, &issuance.TemplateID, &issuance.Scheme,
		&issuance.AlgoVersion, &issuance.FileHash, &issuance.PayloadHash, &issuedAtStr,
		&issuance.BitCapacity, &issuance.BitUsed)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("issuance not found for payload hash: %s", payloadHash)
		}
		return nil, fmt.Errorf("failed to get issuance by payload hash: %w", err)
	}

	issuance.IssuedAt, err = time.Parse(time.RFC3339, issuedAtStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse issued_at: %w", err)
	}

	return &issuance, nil
}
