CREATE TABLE IF NOT EXISTS tenants (
    id VARCHAR(64) PRIMARY KEY,
    name VARCHAR(128) NOT NULL,
    api_key VARCHAR(64) NOT NULL UNIQUE,
    description TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    is_active BOOLEAN DEFAULT TRUE
);

CREATE TABLE IF NOT EXISTS retention_policies (
    id VARCHAR(64) PRIMARY KEY,
    tenant_id VARCHAR(64) NOT NULL REFERENCES tenants(id),
    name VARCHAR(128) NOT NULL,
    duration VARCHAR(32) NOT NULL,
    description TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    is_default BOOLEAN DEFAULT FALSE
);

CREATE INDEX idx_tenants_api_key ON tenants(api_key);
CREATE INDEX idx_retention_policies_tenant_id ON retention_policies(tenant_id);

INSERT INTO tenants (id, name, api_key, description, is_active) VALUES
('tenant-001', 'Demo Tenant 1', 'demo-key-12345', 'Demo tenant for testing purposes', TRUE),
('tenant-002', 'Demo Tenant 2', 'demo-key-67890', 'Another demo tenant', TRUE)
ON CONFLICT (id) DO NOTHING;

INSERT INTO retention_policies (id, tenant_id, name, duration, description, is_default) VALUES
('rp-001', 'tenant-001', '30_days', '30d', '30 days retention policy', TRUE),
('rp-002', 'tenant-001', '1_year', '365d', '1 year retention policy', FALSE),
('rp-003', 'tenant-002', '7_days', '7d', '7 days retention policy', TRUE)
ON CONFLICT (id) DO NOTHING;
