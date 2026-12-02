BEGIN;

ALTER TABLE notifications
    ADD CONSTRAINT notifications_institution_id_key UNIQUE (institution_id, id);

CREATE TABLE notification_channel_configs (
    institution_id BIGINT NOT NULL REFERENCES institutions(id) ON DELETE CASCADE,
    channel VARCHAR(10) NOT NULL CHECK (channel IN ('email', 'sms')),
    provider_id VARCHAR(50) NOT NULL DEFAULT '',
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    settings JSONB NOT NULL DEFAULT '{}'::JSONB,
    updated_by VARCHAR(50),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (institution_id, channel)
);

CREATE TABLE notification_templates (
    institution_id BIGINT NOT NULL REFERENCES institutions(id) ON DELETE CASCADE,
    template_key VARCHAR(60) NOT NULL,
    channel VARCHAR(10) NOT NULL CHECK (channel IN ('email', 'sms')),
    subject VARCHAR(200) NOT NULL DEFAULT '',
    body TEXT NOT NULL,
    updated_by VARCHAR(50),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (institution_id, template_key, channel)
);

CREATE TABLE notification_deliveries (
    id BIGSERIAL PRIMARY KEY,
    institution_id BIGINT NOT NULL REFERENCES institutions(id) ON DELETE CASCADE,
    notification_id BIGINT,
    user_id VARCHAR(50),
    channel VARCHAR(10) NOT NULL CHECK (channel IN ('email', 'sms')),
    recipient VARCHAR(320) NOT NULL,
    encrypted_payload BYTEA NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'processing', 'sent', 'dead_letter')),
    attempts INTEGER NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    max_attempts INTEGER NOT NULL DEFAULT 4 CHECK (max_attempts > 0),
    available_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_error TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    sent_at TIMESTAMPTZ,
    FOREIGN KEY (institution_id, notification_id)
        REFERENCES notifications(institution_id, id) ON DELETE CASCADE,
    FOREIGN KEY (institution_id, user_id)
        REFERENCES users(institution_id, id) ON DELETE CASCADE
);

CREATE INDEX idx_notification_deliveries_claim
    ON notification_deliveries(status, available_at, id);
CREATE UNIQUE INDEX idx_notification_deliveries_notification_channel
    ON notification_deliveries(institution_id, notification_id, channel)
    WHERE notification_id IS NOT NULL;

COMMIT;
