BEGIN;

CREATE TABLE institutions (
    id BIGSERIAL PRIMARY KEY,
    slug VARCHAR(63) NOT NULL UNIQUE,
    name VARCHAR(150) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT institutions_slug_format CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$')
);

INSERT INTO institutions (slug, name)
VALUES ('campuscore-demo-university', 'CampusCore Demo University');

CREATE TABLE faculties (
    id BIGSERIAL PRIMARY KEY,
    institution_id BIGINT NOT NULL REFERENCES institutions(id) ON DELETE CASCADE,
    code VARCHAR(20) NOT NULL,
    name VARCHAR(100) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (institution_id, id),
    UNIQUE (institution_id, code),
    UNIQUE (institution_id, name)
);

INSERT INTO faculties (institution_id, code, name)
SELECT id, 'GEN', 'General Faculty'
FROM institutions;

ALTER TABLE departments
    ADD COLUMN code VARCHAR(20),
    ADD COLUMN faculty_id BIGINT,
    ADD COLUMN description TEXT NOT NULL DEFAULT '',
    ADD COLUMN is_active BOOLEAN NOT NULL DEFAULT TRUE,
    ADD COLUMN institution_id BIGINT;

UPDATE departments
SET
    code = 'DEP-' || id,
    faculty_id = (SELECT id FROM faculties WHERE code = 'GEN' AND institution_id = (SELECT id FROM institutions WHERE slug = 'campuscore-demo-university')),
    institution_id = (SELECT id FROM institutions WHERE slug = 'campuscore-demo-university');

ALTER TABLE departments
    ALTER COLUMN code SET NOT NULL,
    ALTER COLUMN faculty_id SET NOT NULL,
    ALTER COLUMN institution_id SET NOT NULL,
    ADD CONSTRAINT departments_institution_fk
        FOREIGN KEY (institution_id) REFERENCES institutions(id) ON DELETE CASCADE,
    ADD CONSTRAINT departments_faculty_tenant_fk
        FOREIGN KEY (institution_id, faculty_id) REFERENCES faculties(institution_id, id) ON DELETE RESTRICT,
    ADD CONSTRAINT departments_institution_id_key UNIQUE (institution_id, id),
    ADD CONSTRAINT departments_institution_code_key UNIQUE (institution_id, code),
    ADD CONSTRAINT departments_institution_name_key UNIQUE (institution_id, name);

ALTER TABLE departments DROP CONSTRAINT departments_name_key;

ALTER TABLE academic_sessions ADD COLUMN institution_id BIGINT;
UPDATE academic_sessions
SET institution_id = (SELECT id FROM institutions WHERE slug = 'campuscore-demo-university');
ALTER TABLE academic_sessions
    ALTER COLUMN institution_id SET NOT NULL,
    ADD CONSTRAINT academic_sessions_institution_fk
        FOREIGN KEY (institution_id) REFERENCES institutions(id) ON DELETE CASCADE,
    ADD CONSTRAINT academic_sessions_institution_id_key UNIQUE (institution_id, id),
    ADD CONSTRAINT academic_sessions_institution_name_semester_key
        UNIQUE (institution_id, session_name, semester);
ALTER TABLE academic_sessions DROP CONSTRAINT academic_sessions_session_name_key;

ALTER TABLE users ADD COLUMN institution_id BIGINT;
UPDATE users
SET institution_id = (SELECT id FROM institutions WHERE slug = 'campuscore-demo-university');
ALTER TABLE users
    ALTER COLUMN institution_id SET NOT NULL,
    ADD CONSTRAINT users_institution_fk
        FOREIGN KEY (institution_id) REFERENCES institutions(id) ON DELETE CASCADE,
    ADD CONSTRAINT users_institution_id_key UNIQUE (institution_id, id),
    ADD CONSTRAINT users_institution_email_key UNIQUE (institution_id, email),
    ADD CONSTRAINT users_department_tenant_fk
        FOREIGN KEY (institution_id, department_id)
        REFERENCES departments(institution_id, id);
ALTER TABLE users DROP CONSTRAINT users_email_key;

ALTER TABLE system_configs ADD COLUMN institution_id BIGINT;
UPDATE system_configs
SET institution_id = (SELECT id FROM institutions WHERE slug = 'campuscore-demo-university');
ALTER TABLE system_configs
    ALTER COLUMN institution_id SET NOT NULL,
    ADD CONSTRAINT system_configs_institution_fk
        FOREIGN KEY (institution_id) REFERENCES institutions(id) ON DELETE CASCADE;
ALTER TABLE system_configs DROP CONSTRAINT system_configs_pkey;
ALTER TABLE system_configs ADD CONSTRAINT system_configs_pkey PRIMARY KEY (institution_id, config_key);

ALTER TABLE courses ADD COLUMN institution_id BIGINT;
UPDATE courses
SET institution_id = (SELECT id FROM institutions WHERE slug = 'campuscore-demo-university');
ALTER TABLE courses
    ALTER COLUMN institution_id SET NOT NULL,
    ADD CONSTRAINT courses_institution_fk
        FOREIGN KEY (institution_id) REFERENCES institutions(id) ON DELETE CASCADE,
    ADD CONSTRAINT courses_institution_code_key UNIQUE (institution_id, code),
    ADD CONSTRAINT courses_department_tenant_fk
        FOREIGN KEY (institution_id, department_id)
        REFERENCES departments(institution_id, id);

ALTER TABLE course_prerequisites ADD COLUMN institution_id BIGINT;
UPDATE course_prerequisites
SET institution_id = (SELECT id FROM institutions WHERE slug = 'campuscore-demo-university');
ALTER TABLE course_prerequisites
    ALTER COLUMN institution_id SET NOT NULL,
    ADD CONSTRAINT course_prerequisites_institution_fk
        FOREIGN KEY (institution_id) REFERENCES institutions(id) ON DELETE CASCADE,
    ADD CONSTRAINT course_prerequisites_course_tenant_fk
        FOREIGN KEY (institution_id, course_code) REFERENCES courses(institution_id, code) ON DELETE CASCADE,
    ADD CONSTRAINT course_prerequisites_prerequisite_tenant_fk
        FOREIGN KEY (institution_id, prerequisite_code) REFERENCES courses(institution_id, code) ON DELETE CASCADE;

ALTER TABLE student_courses ADD COLUMN institution_id BIGINT;
UPDATE student_courses
SET institution_id = (SELECT id FROM institutions WHERE slug = 'campuscore-demo-university');
ALTER TABLE student_courses
    ALTER COLUMN institution_id SET NOT NULL,
    ADD CONSTRAINT student_courses_institution_fk
        FOREIGN KEY (institution_id) REFERENCES institutions(id) ON DELETE CASCADE,
    ADD CONSTRAINT student_courses_student_tenant_fk
        FOREIGN KEY (institution_id, student_id) REFERENCES users(institution_id, id) ON DELETE CASCADE,
    ADD CONSTRAINT student_courses_course_tenant_fk
        FOREIGN KEY (institution_id, course_code) REFERENCES courses(institution_id, code) ON DELETE CASCADE,
    ADD CONSTRAINT student_courses_session_tenant_fk
        FOREIGN KEY (institution_id, session_id) REFERENCES academic_sessions(institution_id, id) ON DELETE RESTRICT,
    ADD CONSTRAINT student_courses_tenant_unique
        UNIQUE (institution_id, student_id, course_code, session_id);

ALTER TABLE results
    ADD COLUMN institution_id BIGINT,
    ADD COLUMN session VARCHAR(20),
    ADD COLUMN semester VARCHAR(20),
    ADD COLUMN grade_point NUMERIC(3,2),
    ADD COLUMN credit_units SMALLINT,
    ADD COLUMN approved BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN approved_by VARCHAR(50),
    ADD COLUMN updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();
UPDATE results r
SET
    institution_id = i.id,
    session = s.session_name,
    semester = s.semester::text,
    grade_point = r.gp,
    credit_units = c.credit_units
FROM institutions i, academic_sessions s, courses c
WHERE i.slug = 'campuscore-demo-university'
  AND r.session_id = s.id
  AND r.course_code = c.code;
ALTER TABLE results
    ALTER COLUMN institution_id SET NOT NULL,
    ALTER COLUMN session SET NOT NULL,
    ALTER COLUMN semester SET NOT NULL,
    ALTER COLUMN credit_units SET NOT NULL,
    ADD CONSTRAINT results_institution_fk
        FOREIGN KEY (institution_id) REFERENCES institutions(id) ON DELETE CASCADE,
    ADD CONSTRAINT results_student_tenant_fk
        FOREIGN KEY (institution_id, student_id) REFERENCES users(institution_id, id) ON DELETE CASCADE,
    ADD CONSTRAINT results_course_tenant_fk
        FOREIGN KEY (institution_id, course_code) REFERENCES courses(institution_id, code) ON DELETE CASCADE,
    ADD CONSTRAINT results_session_tenant_fk
        FOREIGN KEY (institution_id, session_id) REFERENCES academic_sessions(institution_id, id) ON DELETE RESTRICT,
    ADD CONSTRAINT results_tenant_unique
        UNIQUE (institution_id, student_id, course_code, session_id);

ALTER TABLE approvals ADD COLUMN institution_id BIGINT;
UPDATE approvals
SET institution_id = (SELECT id FROM institutions WHERE slug = 'campuscore-demo-university');
ALTER TABLE approvals
    ALTER COLUMN institution_id SET NOT NULL,
    ADD CONSTRAINT approvals_institution_fk
        FOREIGN KEY (institution_id) REFERENCES institutions(id) ON DELETE CASCADE,
    ADD CONSTRAINT approvals_institution_id_key UNIQUE (institution_id, id),
    ADD CONSTRAINT approvals_course_tenant_fk
        FOREIGN KEY (institution_id, course_code) REFERENCES courses(institution_id, code) ON DELETE CASCADE,
    ADD CONSTRAINT approvals_session_tenant_fk
        FOREIGN KEY (institution_id, session_id) REFERENCES academic_sessions(institution_id, id) ON DELETE RESTRICT,
    ADD CONSTRAINT approvals_tenant_unique UNIQUE (institution_id, course_code, session_id);

ALTER TABLE approval_history ADD COLUMN institution_id BIGINT;
UPDATE approval_history
SET institution_id = (SELECT id FROM institutions WHERE slug = 'campuscore-demo-university');
ALTER TABLE approval_history
    ALTER COLUMN institution_id SET NOT NULL,
    ADD CONSTRAINT approval_history_institution_fk
        FOREIGN KEY (institution_id) REFERENCES institutions(id) ON DELETE CASCADE,
    ADD CONSTRAINT approval_history_approval_tenant_fk
        FOREIGN KEY (institution_id, approval_id) REFERENCES approvals(institution_id, id) ON DELETE CASCADE;

ALTER TABLE attendance ADD COLUMN institution_id BIGINT;
UPDATE attendance
SET institution_id = (SELECT id FROM institutions WHERE slug = 'campuscore-demo-university');
ALTER TABLE attendance
    ALTER COLUMN institution_id SET NOT NULL,
    ADD CONSTRAINT attendance_institution_fk
        FOREIGN KEY (institution_id) REFERENCES institutions(id) ON DELETE CASCADE,
    ADD CONSTRAINT attendance_student_tenant_fk
        FOREIGN KEY (institution_id, student_id) REFERENCES users(institution_id, id) ON DELETE CASCADE,
    ADD CONSTRAINT attendance_course_tenant_fk
        FOREIGN KEY (institution_id, course_code) REFERENCES courses(institution_id, code) ON DELETE CASCADE,
    ADD CONSTRAINT attendance_lecturer_tenant_fk
        FOREIGN KEY (institution_id, lecturer_id) REFERENCES users(institution_id, id),
    ADD CONSTRAINT attendance_tenant_unique
        UNIQUE (institution_id, student_id, course_code, session, semester, class_date);

ALTER TABLE fee_structures ADD COLUMN institution_id BIGINT;
UPDATE fee_structures
SET institution_id = (SELECT id FROM institutions WHERE slug = 'campuscore-demo-university');
ALTER TABLE fee_structures
    ALTER COLUMN institution_id SET NOT NULL,
    ADD CONSTRAINT fee_structures_institution_fk
        FOREIGN KEY (institution_id) REFERENCES institutions(id) ON DELETE CASCADE,
    ADD CONSTRAINT fee_structures_department_tenant_fk
        FOREIGN KEY (institution_id, department_id) REFERENCES departments(institution_id, id);
ALTER TABLE fee_structures DROP CONSTRAINT fee_structures_department_id_level_fee_type_session_key;
ALTER TABLE fee_structures
    ADD CONSTRAINT fee_structures_tenant_unique
    UNIQUE (institution_id, department_id, level, fee_type, session);

ALTER TABLE fee_payments ADD COLUMN institution_id BIGINT;
UPDATE fee_payments
SET institution_id = (SELECT id FROM institutions WHERE slug = 'campuscore-demo-university');
ALTER TABLE fee_payments
    ALTER COLUMN institution_id SET NOT NULL,
    ADD CONSTRAINT fee_payments_institution_fk
        FOREIGN KEY (institution_id) REFERENCES institutions(id) ON DELETE CASCADE,
    ADD CONSTRAINT fee_payments_student_tenant_fk
        FOREIGN KEY (institution_id, student_id) REFERENCES users(institution_id, id) ON DELETE CASCADE;

ALTER TABLE clearance_offices ADD COLUMN institution_id BIGINT;
UPDATE clearance_offices
SET institution_id = (SELECT id FROM institutions WHERE slug = 'campuscore-demo-university');
ALTER TABLE clearance_offices
    ALTER COLUMN institution_id SET NOT NULL,
    ADD CONSTRAINT clearance_offices_institution_fk
        FOREIGN KEY (institution_id) REFERENCES institutions(id) ON DELETE CASCADE,
    ADD CONSTRAINT clearance_offices_tenant_id_key UNIQUE (institution_id, id),
    ADD CONSTRAINT clearance_offices_tenant_name_key UNIQUE (institution_id, office_name);
ALTER TABLE clearance_offices DROP CONSTRAINT clearance_offices_office_name_key;

ALTER TABLE student_clearances ADD COLUMN institution_id BIGINT;
UPDATE student_clearances
SET institution_id = (SELECT id FROM institutions WHERE slug = 'campuscore-demo-university');
ALTER TABLE student_clearances
    ALTER COLUMN institution_id SET NOT NULL,
    ADD CONSTRAINT student_clearances_institution_fk
        FOREIGN KEY (institution_id) REFERENCES institutions(id) ON DELETE CASCADE,
    ADD CONSTRAINT student_clearances_student_tenant_fk
        FOREIGN KEY (institution_id, student_id) REFERENCES users(institution_id, id) ON DELETE CASCADE,
    ADD CONSTRAINT student_clearances_office_tenant_fk
        FOREIGN KEY (institution_id, office_id) REFERENCES clearance_offices(institution_id, id) ON DELETE CASCADE,
    ADD CONSTRAINT student_clearances_tenant_unique UNIQUE (institution_id, student_id, office_id);
ALTER TABLE student_clearances
    ADD CONSTRAINT student_clearances_institution_id_key UNIQUE (institution_id, id);

ALTER TABLE clearance_attachments ADD COLUMN institution_id BIGINT;
UPDATE clearance_attachments
SET institution_id = (SELECT id FROM institutions WHERE slug = 'campuscore-demo-university');
ALTER TABLE clearance_attachments
    ALTER COLUMN institution_id SET NOT NULL,
    ADD CONSTRAINT clearance_attachments_institution_fk
        FOREIGN KEY (institution_id) REFERENCES institutions(id) ON DELETE CASCADE,
    ADD CONSTRAINT clearance_attachments_clearance_tenant_fk
        FOREIGN KEY (institution_id, clearance_id) REFERENCES student_clearances(institution_id, id) ON DELETE CASCADE;

ALTER TABLE support_tickets ADD COLUMN institution_id BIGINT;
UPDATE support_tickets
SET institution_id = (SELECT id FROM institutions WHERE slug = 'campuscore-demo-university');
ALTER TABLE support_tickets
    ALTER COLUMN institution_id SET NOT NULL,
    ADD CONSTRAINT support_tickets_institution_fk
        FOREIGN KEY (institution_id) REFERENCES institutions(id) ON DELETE CASCADE,
    ADD CONSTRAINT support_tickets_student_tenant_fk
        FOREIGN KEY (institution_id, student_id) REFERENCES users(institution_id, id) ON DELETE CASCADE;

ALTER TABLE invoices ADD COLUMN institution_id BIGINT;
UPDATE invoices
SET institution_id = (SELECT id FROM institutions WHERE slug = 'campuscore-demo-university');
ALTER TABLE invoices
    ALTER COLUMN institution_id SET NOT NULL,
    ADD CONSTRAINT invoices_institution_fk
        FOREIGN KEY (institution_id) REFERENCES institutions(id) ON DELETE CASCADE,
    ADD CONSTRAINT invoices_owner_tenant_fk
        FOREIGN KEY (institution_id, owner_id) REFERENCES users(institution_id, id) ON DELETE CASCADE,
    ADD CONSTRAINT invoices_institution_number_key UNIQUE (institution_id, invoice_number);
ALTER TABLE invoices DROP CONSTRAINT invoices_invoice_number_key;

ALTER TABLE notifications ADD COLUMN institution_id BIGINT;
UPDATE notifications
SET institution_id = (SELECT id FROM institutions WHERE slug = 'campuscore-demo-university');
ALTER TABLE notifications
    ALTER COLUMN institution_id SET NOT NULL,
    ADD CONSTRAINT notifications_institution_fk
        FOREIGN KEY (institution_id) REFERENCES institutions(id) ON DELETE CASCADE,
    ADD CONSTRAINT notifications_user_tenant_fk
        FOREIGN KEY (institution_id, user_id) REFERENCES users(institution_id, id) ON DELETE CASCADE;

ALTER TABLE audit_trails ADD COLUMN institution_id BIGINT;
UPDATE audit_trails
SET institution_id = (SELECT id FROM institutions WHERE slug = 'campuscore-demo-university');
ALTER TABLE audit_trails
    ALTER COLUMN institution_id SET NOT NULL,
    ADD CONSTRAINT audit_trails_institution_fk
        FOREIGN KEY (institution_id) REFERENCES institutions(id) ON DELETE CASCADE;

CREATE INDEX idx_users_institution_role ON users(institution_id, role);
CREATE INDEX idx_departments_institution_name ON departments(institution_id, name);
CREATE INDEX idx_courses_institution_department ON courses(institution_id, department_id);
CREATE INDEX idx_student_courses_institution_student ON student_courses(institution_id, student_id);
CREATE INDEX idx_results_institution_student ON results(institution_id, student_id);
CREATE INDEX idx_attendance_institution_student ON attendance(institution_id, student_id);
CREATE INDEX idx_invoices_institution_owner ON invoices(institution_id, owner_id, owner_type);
CREATE INDEX idx_notifications_institution_user ON notifications(institution_id, user_id, created_at);

COMMIT;
