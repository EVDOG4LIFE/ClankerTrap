package store

import (
	"context"
)

// TenantRepository defines operations for tenant management
type TenantRepository interface {
	// GetTenant retrieves a tenant by ID
	GetTenant(ctx context.Context, tenantID string) (*Tenant, error)

	// CreateTenant creates a new tenant
	CreateTenant(ctx context.Context, tenant *Tenant) error

	// ListTenants returns all tenants
	ListTenants(ctx context.Context) ([]*Tenant, error)
}

// KeyRepository defines operations for cryptographic key management
type KeyRepository interface {
	// GetKey retrieves a key by tenant and key ID
	GetKey(ctx context.Context, tenantID, keyID string) (*Key, error)

	// CreateKey creates a new key
	CreateKey(ctx context.Context, key *Key) error

	// ListKeys returns all keys for a tenant
	ListKeys(ctx context.Context, tenantID string) ([]*Key, error)

	// RevokeKey marks a key as revoked
	RevokeKey(ctx context.Context, tenantID, keyID string) error
}

// TemplateRepository defines operations for template management
type TemplateRepository interface {
	// GetTemplate retrieves a template by ID
	GetTemplate(ctx context.Context, templateID string) (*Template, error)

	// CreateTemplate creates a new template
	CreateTemplate(ctx context.Context, template *Template) error

	// UpdateTemplate updates an existing template
	UpdateTemplate(ctx context.Context, template *Template) error

	// ListActiveTemplates returns all active templates
	ListActiveTemplates(ctx context.Context) ([]*Template, error)

	// ListAllTemplates returns all templates
	ListAllTemplates(ctx context.Context) ([]*Template, error)
}

// IssuanceRepository defines operations for issuance tracking
type IssuanceRepository interface {
	// GetIssuance retrieves an issuance by ID
	GetIssuance(ctx context.Context, issuanceID string) (*Issuance, error)

	// CreateIssuance creates a new issuance record
	CreateIssuance(ctx context.Context, issuance *Issuance) error

	// ListIssuances returns issuances for a tenant with pagination
	ListIssuances(ctx context.Context, tenantID string, limit, offset int) ([]*Issuance, error)

	// GetIssuanceByPayloadHash retrieves an issuance by payload hash
	GetIssuanceByPayloadHash(ctx context.Context, payloadHash string) (*Issuance, error)
}

// IdempotencyRepository defines operations for idempotency key management
type IdempotencyRepository interface {
	// GetIdempotencyKey retrieves an idempotency key
	GetIdempotencyKey(ctx context.Context, tenantID, endpoint, key string) (*IdempotencyKey, error)

	// CreateIdempotencyKey creates a new idempotency key
	CreateIdempotencyKey(ctx context.Context, idempotencyKey *IdempotencyKey) error

	// UpdateIdempotencyKey updates an existing idempotency key
	UpdateIdempotencyKey(ctx context.Context, idempotencyKey *IdempotencyKey) error
}

// VerificationRepository defines operations for verification tracking
type VerificationRepository interface {
	// CreateVerification creates a new verification record
	CreateVerification(ctx context.Context, verification *Verification) error

	// ListVerifications returns verifications with pagination
	ListVerifications(ctx context.Context, tenantID string, limit, offset int) ([]*Verification, error)
}

// Store defines the complete data access interface
type Store interface {
	TenantRepository
	KeyRepository
	TemplateRepository
	IssuanceRepository
	IdempotencyRepository
	VerificationRepository

	// Health checks the database connection
	Health(ctx context.Context) error

	// Close closes the database connection
	Close() error

	// Migrate runs database migrations
	Migrate(ctx context.Context) error
}
