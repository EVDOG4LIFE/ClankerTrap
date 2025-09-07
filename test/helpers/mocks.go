package helpers

import (
	"context"

	"github.com/evdog/clankertrap/backend/store"
)

// MockStore implements a minimal store interface for testing
type MockStore struct{}

func (m *MockStore) CreateIssuance(ctx context.Context, issuance *store.Issuance) error {
	return nil
}

func (m *MockStore) GetIssuance(ctx context.Context, issuanceID string) (*store.Issuance, error) {
	return nil, nil
}

func (m *MockStore) ListIssuances(ctx context.Context, tenantID string, limit, offset int) ([]*store.Issuance, error) {
	return nil, nil
}

func (m *MockStore) GetIssuanceByPayloadHash(ctx context.Context, payloadHash string) (*store.Issuance, error) {
	return nil, nil
}

func (m *MockStore) CreateVerification(ctx context.Context, verification *store.Verification) error {
	return nil
}

func (m *MockStore) ListVerifications(ctx context.Context, tenantID string, limit, offset int) ([]*store.Verification, error) {
	return nil, nil
}

func (m *MockStore) GetTenant(ctx context.Context, tenantID string) (*store.Tenant, error) {
	return &store.Tenant{TenantID: tenantID, Name: "Test Tenant"}, nil
}

func (m *MockStore) CreateTenant(ctx context.Context, tenant *store.Tenant) error {
	return nil
}

func (m *MockStore) ListTenants(ctx context.Context) ([]*store.Tenant, error) {
	return nil, nil
}

func (m *MockStore) GetKey(ctx context.Context, tenantID, keyID string) (*store.Key, error) {
	return nil, nil
}

func (m *MockStore) CreateKey(ctx context.Context, key *store.Key) error {
	return nil
}

func (m *MockStore) ListKeys(ctx context.Context, tenantID string) ([]*store.Key, error) {
	return nil, nil
}

func (m *MockStore) RevokeKey(ctx context.Context, tenantID, keyID string) error {
	return nil
}

func (m *MockStore) GetTemplate(ctx context.Context, templateID string) (*store.Template, error) {
	return nil, nil
}

func (m *MockStore) CreateTemplate(ctx context.Context, template *store.Template) error {
	return nil
}

func (m *MockStore) UpdateTemplate(ctx context.Context, template *store.Template) error {
	return nil
}

func (m *MockStore) ListActiveTemplates(ctx context.Context) ([]*store.Template, error) {
	return nil, nil
}

func (m *MockStore) ListAllTemplates(ctx context.Context) ([]*store.Template, error) {
	return nil, nil
}

func (m *MockStore) GetIdempotencyKey(ctx context.Context, tenantID, endpoint, key string) (*store.IdempotencyKey, error) {
	return nil, nil
}

func (m *MockStore) CreateIdempotencyKey(ctx context.Context, idempotencyKey *store.IdempotencyKey) error {
	return nil
}

func (m *MockStore) UpdateIdempotencyKey(ctx context.Context, idempotencyKey *store.IdempotencyKey) error {
	return nil
}

func (m *MockStore) Health(ctx context.Context) error {
	return nil
}

func (m *MockStore) Close() error {
	return nil
}

func (m *MockStore) Migrate(ctx context.Context) error {
	return nil
}
