CREATE TABLE IF NOT EXISTS idempotency_keys (
    key VARCHAR(255) PRIMARY KEY,
    transaction_id UUID REFERENCES transactions(id) ON DELETE CASCADE,
    request_hash VARCHAR(64) NOT NULL,
    response_status INTEGER NOT NULL,
    response_body JSONB,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_idempotency_keys_expires_at ON idempotency_keys(expires_at);

INSERT INTO users (id, email, full_name, status) VALUES
    ('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'alice@example.com', 'Alice Johnson', 'active'),
    ('b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a22', 'bob@example.com', 'Bob Smith', 'active'),
    ('c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a33', 'charlie@example.com', 'Charlie Brown', 'active')
ON CONFLICT (id) DO NOTHING;

INSERT INTO accounts (id, user_id, account_number, currency, balance, account_type, is_external, external_bank_code, external_account_number, external_account_name, status) VALUES
    ('d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a44', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'ACC-USD-001', 'USD', 10000.0000, 'checking', FALSE, NULL, NULL, NULL, 'active'),
    ('d1eebc99-9c0b-4ef8-bb6d-6bb9bd380a45', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'ACC-EUR-001', 'EUR', 5000.0000, 'checking', FALSE, NULL, NULL, NULL, 'active'),
    ('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a55', 'b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a22', 'ACC-USD-002', 'USD', 7500.0000, 'checking', FALSE, NULL, NULL, NULL, 'active'),
    ('e1eebc99-9c0b-4ef8-bb6d-6bb9bd380a56', 'b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a22', 'ACC-GBP-001', 'GBP', 3000.0000, 'checking', FALSE, NULL, NULL, NULL, 'active'),
    ('f0eebc99-9c0b-4ef8-bb6d-6bb9bd380a66', 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a33', 'ACC-EUR-002', 'EUR', 8000.0000, 'checking', FALSE, NULL, NULL, NULL, 'active'),
    ('f1eebc99-9c0b-4ef8-bb6d-6bb9bd380a67', NULL, 'EXT-USD-001', 'USD', 0.0000, 'external', TRUE, 'CHASE', '****1234', 'External Vendor LLC', 'active')
ON CONFLICT (id) DO NOTHING;
