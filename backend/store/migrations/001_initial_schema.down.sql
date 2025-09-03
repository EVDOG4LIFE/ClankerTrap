-- Drop all tables in reverse order

DROP TABLE IF EXISTS verifications;
DROP TABLE IF EXISTS idempotency_keys;
DROP INDEX IF EXISTS idx_issuances_tenant_time;
DROP TABLE IF EXISTS issuances;
DROP TABLE IF EXISTS templates;
DROP TABLE IF EXISTS keys;
DROP TABLE IF EXISTS tenants;
