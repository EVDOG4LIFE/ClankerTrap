package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// Verification operations

func (s *SQLiteStore) CreateVerification(ctx context.Context, verification *Verification) error {
	query := `INSERT INTO verifications (verification_id, tenant_id, present, scheme, algo_version, bit_error_rate, payload_hash, issuance_id, checked_at) 
			  VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`

	var tenantID interface{}
	if verification.TenantID != nil {
		tenantID = *verification.TenantID
	}

	var scheme interface{}
	if verification.Scheme != nil {
		scheme = *verification.Scheme
	}

	var algoVersion interface{}
	if verification.AlgoVersion != nil {
		algoVersion = *verification.AlgoVersion
	}

	var bitErrorRate interface{}
	if verification.BitErrorRate != nil {
		bitErrorRate = *verification.BitErrorRate
	}

	var payloadHash interface{}
	if verification.PayloadHash != nil {
		payloadHash = *verification.PayloadHash
	}

	var issuanceID interface{}
	if verification.IssuanceID != nil {
		issuanceID = *verification.IssuanceID
	}

	present := 0
	if verification.Present {
		present = 1
	}

	_, err := s.db.ExecContext(ctx, query, verification.VerificationID, tenantID, present,
		scheme, algoVersion, bitErrorRate, payloadHash, issuanceID,
		verification.CheckedAt.Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("failed to create verification: %w", err)
	}

	return nil
}

func (s *SQLiteStore) ListVerifications(ctx context.Context, tenantID string, limit, offset int) ([]*Verification, error) {
	query := `SELECT verification_id, tenant_id, present, scheme, algo_version, bit_error_rate, payload_hash, issuance_id, checked_at 
			  FROM verifications WHERE tenant_id = ? OR tenant_id IS NULL ORDER BY checked_at DESC LIMIT ? OFFSET ?`

	rows, err := s.db.QueryContext(ctx, query, tenantID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list verifications: %w", err)
	}
	defer rows.Close()

	var verifications []*Verification

	for rows.Next() {
		var verification Verification
		var checkedAtStr string
		var tenantIDNullable sql.NullString
		var schemeNullable sql.NullString
		var algoVersionNullable sql.NullString
		var bitErrorRateNullable sql.NullFloat64
		var payloadHashNullable sql.NullString
		var issuanceIDNullable sql.NullString
		var present int

		if err := rows.Scan(&verification.VerificationID, &tenantIDNullable, &present,
			&schemeNullable, &algoVersionNullable, &bitErrorRateNullable,
			&payloadHashNullable, &issuanceIDNullable, &checkedAtStr); err != nil {
			return nil, fmt.Errorf("failed to scan verification: %w", err)
		}

		verification.Present = present == 1

		if tenantIDNullable.Valid {
			verification.TenantID = &tenantIDNullable.String
		}

		if schemeNullable.Valid {
			verification.Scheme = &schemeNullable.String
		}

		if algoVersionNullable.Valid {
			verification.AlgoVersion = &algoVersionNullable.String
		}

		if bitErrorRateNullable.Valid {
			verification.BitErrorRate = &bitErrorRateNullable.Float64
		}

		if payloadHashNullable.Valid {
			verification.PayloadHash = &payloadHashNullable.String
		}

		if issuanceIDNullable.Valid {
			verification.IssuanceID = &issuanceIDNullable.String
		}

		verification.CheckedAt, err = time.Parse(time.RFC3339, checkedAtStr)
		if err != nil {
			return nil, fmt.Errorf("failed to parse checked_at: %w", err)
		}

		verifications = append(verifications, &verification)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate verifications: %w", err)
	}

	return verifications, nil
}
