BEGIN;

ALTER TABLE departments
    ADD CONSTRAINT departments_institution_id_faculty_key
    UNIQUE (institution_id, id, faculty_id);

CREATE TABLE admission_applications (
    id BIGSERIAL PRIMARY KEY,
    institution_id BIGINT NOT NULL REFERENCES institutions(id) ON DELETE CASCADE,
    application_no VARCHAR(40) NOT NULL,
    applicant_name VARCHAR(150) NOT NULL,
    email VARCHAR(254) NOT NULL,
    phone VARCHAR(30) NOT NULL DEFAULT '',
    faculty_id BIGINT NOT NULL,
    department_id BIGINT NOT NULL,
    programme VARCHAR(150) NOT NULL,
    session VARCHAR(20) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'approved', 'rejected', 'enrolled')),
    admission_date DATE,
    acceptance_paid BOOLEAN NOT NULL DEFAULT FALSE,
    acceptance_fee_amount NUMERIC(12,2) NOT NULL DEFAULT 0
        CHECK (acceptance_fee_amount >= 0),
    acceptance_paid_at TIMESTAMPTZ,
    offer_letter_generated BOOLEAN NOT NULL DEFAULT FALSE,
    student_id VARCHAR(50),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (institution_id, application_no),
    UNIQUE (institution_id, id),
    UNIQUE (institution_id, student_id),
    FOREIGN KEY (institution_id, department_id, faculty_id)
        REFERENCES departments(institution_id, id, faculty_id)
        ON DELETE RESTRICT,
    FOREIGN KEY (institution_id, student_id)
        REFERENCES users(institution_id, id)
        ON DELETE RESTRICT
);

CREATE UNIQUE INDEX admission_applications_institution_email_session_key
    ON admission_applications(institution_id, LOWER(email), session);

CREATE INDEX idx_admission_applications_institution_status_created
    ON admission_applications(institution_id, status, created_at DESC);

CREATE TABLE admission_application_events (
    id BIGSERIAL PRIMARY KEY,
    institution_id BIGINT NOT NULL REFERENCES institutions(id) ON DELETE CASCADE,
    application_no VARCHAR(40) NOT NULL,
    actor_id VARCHAR(50),
    previous_status VARCHAR(20),
    new_status VARCHAR(20) NOT NULL
        CHECK (new_status IN ('pending', 'approved', 'rejected', 'enrolled')),
    note TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (institution_id, application_no)
        REFERENCES admission_applications(institution_id, application_no)
        ON DELETE CASCADE,
    FOREIGN KEY (institution_id, actor_id)
        REFERENCES users(institution_id, id)
        ON DELETE RESTRICT
);

CREATE INDEX idx_admission_application_events_application
    ON admission_application_events(institution_id, application_no, created_at);

COMMIT;
