BEGIN;

ALTER TABLE admission_applications
    DROP CONSTRAINT admission_applications_status_check,
    ADD COLUMN first_name VARCHAR(50) NOT NULL DEFAULT '',
    ADD COLUMN surname VARCHAR(50) NOT NULL DEFAULT '',
    ADD COLUMN middle_name VARCHAR(50),
    ADD COLUMN entry_level SMALLINT NOT NULL DEFAULT 100
        CHECK (entry_level >= 100),
    ADD COLUMN offer_expires_at TIMESTAMPTZ,
    ADD CONSTRAINT admission_applications_status_check
        CHECK (status IN (
            'pending', 'approved', 'rejected', 'offered', 'accepted',
            'enrolled', 'deferred', 'transferred', 'withdrawn', 'graduated'
        ));

ALTER TABLE admission_application_events
    DROP CONSTRAINT admission_application_events_new_status_check,
    ADD CONSTRAINT admission_application_events_new_status_check
        CHECK (new_status IN (
            'pending', 'approved', 'rejected', 'offered', 'accepted',
            'enrolled', 'deferred', 'transferred', 'withdrawn', 'graduated'
        ));

UPDATE admission_applications
SET first_name = COALESCE(
        NULLIF(split_part(btrim(applicant_name), ' ', 1), ''),
        'Applicant'
    ),
    surname = COALESCE(
        NULLIF(regexp_replace(btrim(applicant_name), '^\S+\s*', ''), ''),
        NULLIF(split_part(btrim(applicant_name), ' ', 1), ''),
        'Applicant'
    )
WHERE first_name = '' OR surname = '';

CREATE TABLE admission_tokens (
    id BIGSERIAL PRIMARY KEY,
    institution_id BIGINT NOT NULL,
    application_no VARCHAR(40) NOT NULL,
    purpose VARCHAR(30) NOT NULL
        CHECK (purpose IN ('applicant_portal', 'offer_acceptance', 'account_activation')),
    token_hash CHAR(64) NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    consumed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (institution_id, application_no)
        REFERENCES admission_applications(institution_id, application_no)
        ON DELETE CASCADE,
    UNIQUE (institution_id, token_hash)
);

CREATE INDEX idx_admission_tokens_application_purpose
    ON admission_tokens(institution_id, application_no, purpose, expires_at DESC);

CREATE TABLE admission_documents (
    id BIGSERIAL PRIMARY KEY,
    institution_id BIGINT NOT NULL,
    application_no VARCHAR(40) NOT NULL,
    document_type VARCHAR(40) NOT NULL,
    file_name VARCHAR(255) NOT NULL,
    media_type VARCHAR(100) NOT NULL,
    file_size BIGINT NOT NULL CHECK (file_size > 0),
    sha256 CHAR(64) NOT NULL,
    contents BYTEA NOT NULL,
    verification_status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (verification_status IN ('pending', 'verified', 'rejected')),
    reviewed_by VARCHAR(50),
    review_note TEXT NOT NULL DEFAULT '',
    reviewed_at TIMESTAMPTZ,
    uploaded_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (institution_id, application_no)
        REFERENCES admission_applications(institution_id, application_no)
        ON DELETE CASCADE,
    FOREIGN KEY (institution_id, reviewed_by)
        REFERENCES users(institution_id, id)
        ON DELETE RESTRICT
);

CREATE INDEX idx_admission_documents_application
    ON admission_documents(institution_id, application_no, uploaded_at DESC);

COMMIT;
