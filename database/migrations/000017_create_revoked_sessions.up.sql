CREATE TABLE revoked_sessions (
    session_id VARCHAR(128) PRIMARY KEY,
    expires_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_revoked_sessions_expires_at
    ON revoked_sessions(expires_at);
