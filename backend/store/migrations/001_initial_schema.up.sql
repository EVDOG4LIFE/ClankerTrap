-- Initial schema for ClankerTrap POC

-- Tenants table
CREATE TABLE tenants (
  tenant_id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  created_at TEXT NOT NULL
);

-- Keys table for Ed25519 keypairs
CREATE TABLE keys (
  tenant_id TEXT NOT NULL,
  key_id TEXT NOT NULL,
  pubkey TEXT NOT NULL,
  created_at TEXT NOT NULL,
  revoked_at TEXT,
  PRIMARY KEY (tenant_id, key_id),
  FOREIGN KEY (tenant_id) REFERENCES tenants(tenant_id)
);

-- Templates table for watermark templates
CREATE TABLE templates (
  template_id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  prompt TEXT NOT NULL,
  active INTEGER NOT NULL DEFAULT 1,
  tags TEXT,
  updated_at TEXT NOT NULL
);

-- Issuances table for tracking watermark generation
CREATE TABLE issuances (
  issuance_id TEXT PRIMARY KEY,
  tenant_id TEXT NOT NULL,
  template_id TEXT NOT NULL,
  scheme TEXT NOT NULL,
  algo_version TEXT NOT NULL,
  file_hash TEXT NOT NULL,
  payload_hash TEXT NOT NULL,
  issued_at TEXT NOT NULL,
  bit_capacity INTEGER NOT NULL,
  bit_used INTEGER NOT NULL,
  FOREIGN KEY (tenant_id) REFERENCES tenants(tenant_id),
  FOREIGN KEY (template_id) REFERENCES templates(template_id)
);

-- Index for efficient queries by tenant and time
CREATE INDEX idx_issuances_tenant_time ON issuances(tenant_id, issued_at);

-- Idempotency keys table for request deduplication
CREATE TABLE idempotency_keys (
  tenant_id TEXT NOT NULL,
  endpoint TEXT NOT NULL,
  key TEXT NOT NULL,
  request_fingerprint TEXT NOT NULL,
  response_fingerprint TEXT NOT NULL,
  created_at TEXT NOT NULL,
  status INTEGER NOT NULL,
  PRIMARY KEY (tenant_id, endpoint, key),
  FOREIGN KEY (tenant_id) REFERENCES tenants(tenant_id)
);

-- Verifications table for audit trail
CREATE TABLE verifications (
  verification_id TEXT PRIMARY KEY,
  tenant_id TEXT,
  present INTEGER NOT NULL,
  scheme TEXT,
  algo_version TEXT,
  bit_error_rate REAL,
  payload_hash TEXT,
  issuance_id TEXT,
  checked_at TEXT NOT NULL,
  FOREIGN KEY (tenant_id) REFERENCES tenants(tenant_id),
  FOREIGN KEY (issuance_id) REFERENCES issuances(issuance_id)
);
