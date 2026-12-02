package repository

import (
	"campuscore/internal/models"
	"database/sql"
	"errors"
	"fmt"

	"github.com/lib/pq"
)

var ErrDuplicateEnrollment = errors.New(
	"student is already registered for this course",
)

// PostgresEnrollmentRepository implements models.EnrollmentRepository.
type PostgresEnrollmentRepository struct {
	db *sql.DB
}

// NewPostgresEnrollmentRepository creates a new enrollment repository.
func NewPostgresEnrollmentRepository(db *sql.DB) *PostgresEnrollmentRepository {
	return &PostgresEnrollmentRepository{db: db}
}

// Register registers a student for a course.
func (r *PostgresEnrollmentRepository) Register(
	enrollment *models.Enrollment,
) error {
	query := `
        INSERT INTO student_courses (
            institution_id,
            student_id,
            course_code,
            session_id,
            status
        )
        SELECT
            $1,
            $2,
            $3,
            id,
            $6
        FROM academic_sessions
        WHERE institution_id = $1
          AND session_name = $4
          AND semester = $5
          AND registration_open = true
          AND is_active = true;
    `

	result, err := r.db.Exec(
		query,
		enrollment.InstitutionID,
		enrollment.StudentID,
		enrollment.CourseCode,
		enrollment.Session,
		enrollment.Semester,
		enrollment.Status,
	)
	if err != nil {
		var pqErr *pq.Error

		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return ErrDuplicateEnrollment
		}

		return fmt.Errorf("failed to register course: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf(
			"failed to verify course registration: %w",
			err,
		)
	}

	if rowsAffected == 0 {
		return fmt.Errorf(
			"academic session %s / %s is not active or registration is closed",
			enrollment.Session,
			enrollment.Semester,
		)
	}

	return nil
}

// FindByStudent returns every enrollment belonging to a student.
func (r *PostgresEnrollmentRepository) FindByStudent(institutionID int64, studentID string) ([]models.Enrollment, error) {
	query := `
SELECT
    sc.id,
    sc.institution_id,
    sc.student_id,
    sc.course_code,
    c.credit_units,
    sc.session_id,
    asess.session_name,
    asess.semester::text,
    sc.status,
    sc.registered_at
			FROM student_courses sc
		JOIN courses c
			ON c.code = sc.course_code AND c.institution_id = sc.institution_id
		JOIN academic_sessions asess
			ON asess.id = sc.session_id AND asess.institution_id = sc.institution_id
		WHERE sc.institution_id = $1 AND sc.student_id = $2
		ORDER BY sc.registered_at DESC;
	`

	rows, err := r.db.Query(query, institutionID, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var enrollments []models.Enrollment

	for rows.Next() {
		var e models.Enrollment

		if err := rows.Scan(
			&e.ID,
			&e.InstitutionID,
			&e.StudentID,
			&e.CourseCode,
			&e.CreditUnits,
			&e.SessionID,
			&e.Session,
			&e.Semester,
			&e.Status,
			&e.CreatedAt,
		); err != nil {
			return nil, err
		}
		enrollments = append(enrollments, e)
	}

	return enrollments, rows.Err()
}

// FindByCourse returns all students enrolled in a course.
func (r *PostgresEnrollmentRepository) FindByCourse(institutionID int64, courseCode string) ([]models.Enrollment, error) {
	query := `
SELECT
    sc.id,
    sc.institution_id,
    sc.student_id,
    sc.course_code,
    c.credit_units,
    sc.session_id,
    asess.session_name,
    asess.semester::text,
    sc.status,
    sc.registered_at
	FROM student_courses sc
		JOIN courses c
		ON c.code = sc.course_code AND c.institution_id = sc.institution_id
		JOIN academic_sessions asess
		ON asess.id = sc.session_id AND asess.institution_id = sc.institution_id
		WHERE sc.institution_id = $1 AND sc.course_code = $2
		ORDER BY sc.registered_at DESC;
	`

	rows, err := r.db.Query(query, institutionID, courseCode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var enrollments []models.Enrollment

	for rows.Next() {
		var e models.Enrollment

		if err := rows.Scan(
			&e.ID,
			&e.InstitutionID,
			&e.StudentID,
			&e.CourseCode,
			&e.CreditUnits,
			&e.SessionID,
			&e.Session,
			&e.Semester,
			&e.Status,
			&e.CreatedAt,
		); err != nil {
			return nil, err
		}
		enrollments = append(enrollments, e)
	}

	return enrollments, rows.Err()
}

// UpdateStatus updates an enrollment status.

func (r *PostgresEnrollmentRepository) UpdateStatus(
	institutionID int64,
	studentID, courseCode, session, semester, status string,
) error {
	query := `
		UPDATE student_courses
		SET status = $6
		WHERE institution_id = $1
		  AND student_id = $2
		  AND course_code = $3
		  AND session_id = (
		      SELECT id
		      FROM academic_sessions
		      WHERE institution_id = $1
		        AND session_name = $4
		        AND semester = $5
		  );
	`

	result, err := r.db.Exec(
		query,
		institutionID,
		studentID,
		courseCode,
		session,
		semester,
		status,
	)
	if err != nil {
		return fmt.Errorf("update enrollment status: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check updated enrollment rows: %w", err)
	}
	if rows == 0 {
		return errors.New("enrollment not found")
	}

	return nil
}

// Delete removes an enrollment.
func (r *PostgresEnrollmentRepository) Delete(
	institutionID int64,
	studentID,
	courseCode,
	session,
	semester string,
) error {
	query := `
        DELETE FROM student_courses
        WHERE institution_id = $1
          AND student_id = $2
          AND course_code = $3
          AND session_id = (
              SELECT id
              FROM academic_sessions
              WHERE institution_id = $1
                AND session_name = $4
                AND semester = $5
          );
    `

	result, err := r.db.Exec(
		query,
		institutionID,
		studentID,
		courseCode,
		session,
		semester,
	)
	if err != nil {
		return fmt.Errorf("failed to delete enrollment: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf(
			"failed to verify enrollment deletion: %w",
			err,
		)
	}

	if rows == 0 {
		return errors.New("enrollment not found")
	}

	return nil
}
