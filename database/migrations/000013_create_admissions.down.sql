BEGIN;

DROP TABLE admission_application_events;
DROP TABLE admission_applications;
ALTER TABLE departments
    DROP CONSTRAINT departments_institution_id_faculty_key;

COMMIT;
