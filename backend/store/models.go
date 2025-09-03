package store

import (
	"time"
)

// Tenant represents a tenant in the system
type Tenant struct {
	TenantID  string    `json:"tenant_id" db:"tenant_id"`
	Name      string    `json:"name" db:"name"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// Key represents a cryptographic key
type Key struct {
	TenantID  string     `json:"tenant_id" db:"tenant_id"`
	KeyID     string     `json:"key_id" db:"key_id"`
	PublicKey string     `json:"public_key" db:"pubkey"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	RevokedAt *time.Time `json:"revoked_at,omitempty" db:"revoked_at"`
}

// Template represents a watermark template
type Template struct {
	TemplateID string    `json:"template_id" db:"template_id"`
	Name       string    `json:"name" db:"name"`
	Prompt     string    `json:"prompt" db:"prompt"`
	Active     bool      `json:"active" db:"active"`
	Tags       string    `json:"tags,omitempty" db:"tags"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}

// Issuance represents a watermark issuance record
type Issuance struct {
	IssuanceID  string    `json:"issuance_id" db:"issuance_id"`
	TenantID    string    `json:"tenant_id" db:"tenant_id"`
	TemplateID  string    `json:"template_id" db:"template_id"`
	Scheme      string    `json:"scheme" db:"scheme"`
	AlgoVersion string    `json:"algo_version" db:"algo_version"`
	FileHash    string    `json:"file_hash" db:"file_hash"`
	PayloadHash string    `json:"payload_hash" db:"payload_hash"`
	IssuedAt    time.Time `json:"issued_at" db:"issued_at"`
	BitCapacity int       `json:"bit_capacity" db:"bit_capacity"`
	BitUsed     int       `json:"bit_used" db:"bit_used"`
}

// IdempotencyKey represents an idempotency key record
type IdempotencyKey struct {
	TenantID            string    `json:"tenant_id" db:"tenant_id"`
	Endpoint            string    `json:"endpoint" db:"endpoint"`
	Key                 string    `json:"key" db:"key"`
	RequestFingerprint  string    `json:"request_fingerprint" db:"request_fingerprint"`
	ResponseFingerprint string    `json:"response_fingerprint" db:"response_fingerprint"`
	CreatedAt           time.Time `json:"created_at" db:"created_at"`
	Status              int       `json:"status" db:"status"`
}

// Verification represents a watermark verification record
type Verification struct {
	VerificationID string    `json:"verification_id" db:"verification_id"`
	TenantID       *string   `json:"tenant_id,omitempty" db:"tenant_id"`
	Present        bool      `json:"present" db:"present"`
	Scheme         *string   `json:"scheme,omitempty" db:"scheme"`
	AlgoVersion    *string   `json:"algo_version,omitempty" db:"algo_version"`
	BitErrorRate   *float64  `json:"bit_error_rate,omitempty" db:"bit_error_rate"`
	PayloadHash    *string   `json:"payload_hash,omitempty" db:"payload_hash"`
	IssuanceID     *string   `json:"issuance_id,omitempty" db:"issuance_id"`
	CheckedAt      time.Time `json:"checked_at" db:"checked_at"`
}

// IdempotencyStatus represents the status of an idempotency key
type IdempotencyStatus int

const (
	IdempotencyStatusProcessing IdempotencyStatus = iota
	IdempotencyStatusCompleted
	IdempotencyStatusFailed
)
