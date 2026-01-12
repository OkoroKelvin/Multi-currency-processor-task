CREATE TABLE IF NOT EXISTS accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE RESTRICT,
    account_number VARCHAR(50) NOT NULL UNIQUE,
    currency VARCHAR(3) NOT NULL CHECK (currency IN ('USD', 'EUR', 'GBP')),
    balance DECIMAL(19, 4) NOT NULL DEFAULT 0 CHECK (balance >= 0),
    account_type VARCHAR(50) NOT NULL CHECK (account_type IN ('checking', 'savings', 'external')),
    is_external BOOLEAN NOT NULL DEFAULT FALSE,
    external_bank_code VARCHAR(50),
    external_account_number VARCHAR(100),
    external_account_name VARCHAR(255),
    status VARCHAR(50) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'frozen', 'closed')),
    version INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_accounts_user_id ON accounts(user_id);
CREATE INDEX IF NOT EXISTS idx_accounts_currency ON accounts(currency);
CREATE INDEX IF NOT EXISTS idx_accounts_status ON accounts(status);
CREATE INDEX IF NOT EXISTS idx_accounts_is_external ON accounts(is_external);

DROP TRIGGER IF EXISTS update_accounts_updated_at ON accounts;
CREATE TRIGGER update_accounts_updated_at 
    BEFORE UPDATE ON accounts 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();

ALTER TABLE accounts DROP CONSTRAINT IF EXISTS chk_external_account_details;
ALTER TABLE accounts ADD CONSTRAINT chk_external_account_details 
    CHECK (
        (is_external = FALSE) OR 
        (is_external = TRUE AND external_bank_code IS NOT NULL AND external_account_number IS NOT NULL)
    );
