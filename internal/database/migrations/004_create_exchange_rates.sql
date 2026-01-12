CREATE TABLE IF NOT EXISTS exchange_rates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    from_currency VARCHAR(3) NOT NULL CHECK (from_currency IN ('USD', 'EUR', 'GBP')),
    to_currency VARCHAR(3) NOT NULL CHECK (to_currency IN ('USD', 'EUR', 'GBP')),
    rate DECIMAL(19, 8) NOT NULL CHECK (rate > 0),
    effective_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMP WITH TIME ZONE,
    source VARCHAR(100) DEFAULT 'manual',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_exchange_rate_pair_effective UNIQUE (from_currency, to_currency, effective_at)
);

CREATE INDEX IF NOT EXISTS idx_exchange_rates_currencies ON exchange_rates(from_currency, to_currency);
CREATE INDEX IF NOT EXISTS idx_exchange_rates_effective_at ON exchange_rates(effective_at DESC);

INSERT INTO exchange_rates (from_currency, to_currency, rate, source) VALUES
    ('USD', 'USD', 1.00000000, 'seed'),
    ('USD', 'EUR', 0.92150000, 'seed'),
    ('USD', 'GBP', 0.79230000, 'seed'),
    ('EUR', 'USD', 1.08520000, 'seed'),
    ('EUR', 'EUR', 1.00000000, 'seed'),
    ('EUR', 'GBP', 0.86010000, 'seed'),
    ('GBP', 'USD', 1.26210000, 'seed'),
    ('GBP', 'EUR', 1.16270000, 'seed'),
    ('GBP', 'GBP', 1.00000000, 'seed')
ON CONFLICT ON CONSTRAINT uq_exchange_rate_pair_effective DO NOTHING;
