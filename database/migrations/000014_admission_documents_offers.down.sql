BEGIN;

DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM admission_applications
        WHERE status NOT IN ('pending', 'approved', 'rejected', 'enrolled')
    ) OR EXISTS (
        SELECT 1
        FROM admission_application_events
        WHERE new_status NOT IN ('pending', 'approved', 'rejected', 'enrolled')
    ) THEN
        RAISE EXCEPTION 'cannot revert admission workflow while applications or history use newer statuses';
    END IF;
END
$$;

DROP TABLE admission_documents;
DROP TABLE admission_tokens;

ALTER TABLE admission_application_events
    DROP CONSTRAINT admission_application_events_new_status_check,
    ADD CONSTRAINT admission_application_events_new_status_check
        CHECK (new_status IN ('pending', 'approved', 'rejected', 'enrolled'));

ALTER TABLE admission_applications
    DROP CONSTRAINT admission_applications_status_check,
    DROP COLUMN first_name,
    DROP COLUMN surname,
    DROP COLUMN middle_name,
    DROP COLUMN entry_level,
    DROP COLUMN offer_expires_at,
    ADD CONSTRAINT admission_applications_status_check
        CHECK (status IN ('pending', 'approved', 'rejected', 'enrolled'));

COMMIT;
