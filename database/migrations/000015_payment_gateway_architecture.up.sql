BEGIN;

CREATE TABLE institution_payment_configs (
    institution_id BIGINT PRIMARY KEY REFERENCES institutions(id) ON DELETE CASCADE,
    provider_id VARCHAR(50) NOT NULL,
    environment VARCHAR(10) NOT NULL CHECK (environment IN ('test', 'live')),
    encrypted_credentials BYTEA NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    currencies TEXT[] NOT NULL DEFAULT ARRAY['NGN']::TEXT[],
    payment_methods TEXT[] NOT NULL DEFAULT ARRAY[]::TEXT[],
    updated_by VARCHAR(50),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE payment_attempts (
    id BIGSERIAL PRIMARY KEY,
    institution_id BIGINT NOT NULL REFERENCES institutions(id) ON DELETE CASCADE,
    provider_id VARCHAR(50) NOT NULL,
    invoice_number VARCHAR(100),
    student_id VARCHAR(50),
    reference VARCHAR(100) NOT NULL,
    idempotency_key VARCHAR(100) NOT NULL,
    amount_minor BIGINT NOT NULL CHECK (amount_minor > 0),
    currency CHAR(3) NOT NULL,
    fee_type VARCHAR(50) NOT NULL DEFAULT '',
    session VARCHAR(20) NOT NULL DEFAULT '',
    status VARCHAR(20) NOT NULL,
    checkout_url TEXT NOT NULL DEFAULT '',
    provider_transaction_id VARCHAR(150),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (institution_id, reference),
    UNIQUE (institution_id, idempotency_key)
);

CREATE INDEX idx_payment_attempts_status
    ON payment_attempts(institution_id, status, updated_at);

CREATE TABLE payment_webhook_events (
    id BIGSERIAL PRIMARY KEY,
    institution_id BIGINT NOT NULL REFERENCES institutions(id) ON DELETE CASCADE,
    provider_id VARCHAR(50) NOT NULL,
    event_id VARCHAR(64) NOT NULL,
    reference VARCHAR(100) NOT NULL,
    status VARCHAR(20) NOT NULL,
    payload BYTEA NOT NULL,
    processed BOOLEAN NOT NULL DEFAULT FALSE,
    received_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    processed_at TIMESTAMPTZ,
    UNIQUE (institution_id, provider_id, event_id)
);

CREATE INDEX idx_payment_webhook_events_reference
    ON payment_webhook_events(institution_id, reference);

ALTER TABLE fee_payments
    ADD COLUMN IF NOT EXISTS provider_id VARCHAR(50),
    ADD COLUMN IF NOT EXISTS provider_transaction_id VARCHAR(150),
    ADD COLUMN IF NOT EXISTS currency CHAR(3),
    ADD COLUMN IF NOT EXISTS payment_channel VARCHAR(50);

COMMIT;
