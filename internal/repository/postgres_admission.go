package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"campuscore/internal/models"

	"github.com/lib/pq"
)

var (
	ErrAdmissionNotFound        = models.ErrAdmissionNotFound
	ErrAdmissionAlreadyReviewed = models.ErrAdmissionAlreadyReviewed
	ErrAdmissionNotApproved     = models.ErrAdmissionNotApproved
	ErrAdmissionStudentNotFound = models.ErrAdmissionStudentNotFound
)

type PostgresAdmissionRepository struct {
	db *sql.DB
}

func NewPostgresAdmissionRepository(db *sql.DB) *PostgresAdmissionRepository {
	return &PostgresAdmissionRepository{db: db}
}

func (r *PostgresAdmissionRepository) SubmitApplication(
	application *models.AdmissionApplication,
) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin application submission: %w", err)
	}
	defer tx.Rollback()

	const query = `
		INSERT INTO admission_applications (
			institution_id,
			application_no,
			applicant_name,
			email,
			phone,
			faculty_id,
			department_id,
			programme,
			session
		)
		SELECT $1, $2, $3, $4, $5, $6, $7, $8, $9
		WHERE EXISTS (
			SELECT 1
			FROM departments d
			WHERE d.institution_id = $1
			  AND d.id = $7
			  AND d.faculty_id = $6
		)
		AND EXISTS (
			SELECT 1
			FROM academic_sessions s
			WHERE s.institution_id = $1
			  AND s.session_name = $9
		)
		RETURNING id, created_at, updated_at;
	`
	err = tx.QueryRow(
		query,
		application.InstitutionID,
		application.ApplicationNo,
		application.ApplicantName,
		application.Email,
		application.Phone,
		application.FacultyID,
		application.DepartmentID,
		application.Programme,
		application.Session,
	).Scan(&application.ID, &application.CreatedAt, &application.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return models.ErrAdmissionReferencesInvalid
	}
	var pqErr *pq.Error
	if errors.As(err, &pqErr) && pqErr.Code == "23505" {
		return models.ErrAdmissionAlreadyExists
	}
	if err != nil {
		return fmt.Errorf("create admission application: %w", err)
	}

	_, err = tx.Exec(`
		INSERT INTO admission_application_events (
			institution_id, application_no, new_status
		) VALUES ($1, $2, $3)
	`, application.InstitutionID, application.ApplicationNo, models.AdmissionPending)
	if err != nil {
		return fmt.Errorf("record application submission: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit application submission: %w", err)
	}
	return nil
}

func (r *PostgresAdmissionRepository) FindByApplicationNo(
	institutionID int64,
	applicationNo string,
) (*models.AdmissionApplication, error) {
	const query = `
		SELECT
			id, institution_id, application_no, applicant_name, email, phone,
			faculty_id, department_id, programme, session, status, admission_date,
			acceptance_paid, created_at, updated_at, offer_letter_generated,
			acceptance_fee_amount, acceptance_paid_at, student_id
		FROM admission_applications
		WHERE institution_id = $1 AND application_no = $2;
	`
	application, err := scanAdmissionApplication(r.db.QueryRow(query, institutionID, applicationNo))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrAdmissionNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find admission application: %w", err)
	}
	return application, nil
}

func (r *PostgresAdmissionRepository) ListApplications(
	institutionID int64,
	limit, offset int,
) ([]models.AdmissionApplication, error) {
	const query = `
		SELECT
			id, institution_id, application_no, applicant_name, email, phone,
			faculty_id, department_id, programme, session, status, admission_date,
			acceptance_paid, created_at, updated_at, offer_letter_generated,
			acceptance_fee_amount, acceptance_paid_at, student_id
		FROM admission_applications
		WHERE institution_id = $1
		ORDER BY created_at DESC, id DESC
		LIMIT $2 OFFSET $3;
	`
	rows, err := r.db.Query(query, institutionID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list admission applications: %w", err)
	}
	defer rows.Close()

	applications := make([]models.AdmissionApplication, 0)
	for rows.Next() {
		application, err := scanAdmissionApplication(rows)
		if err != nil {
			return nil, fmt.Errorf("scan admission application: %w", err)
		}
		applications = append(applications, *application)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate admission applications: %w", err)
	}
	return applications, nil
}

func (r *PostgresAdmissionRepository) ApproveApplication(
	institutionID int64,
	applicationNo, actorID, note string,
) error {
	return r.transitionApplication(institutionID, applicationNo, actorID, note, models.AdmissionApproved)
}

func (r *PostgresAdmissionRepository) RejectApplication(
	institutionID int64,
	applicationNo, actorID, note string,
) error {
	return r.transitionApplication(institutionID, applicationNo, actorID, note, models.AdmissionRejected)
}

func (r *PostgresAdmissionRepository) EnrollApplication(
	institutionID int64,
	applicationNo, actorID, studentID, note string,
) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin application enrollment: %w", err)
	}
	defer tx.Rollback()

	var status models.AdmissionStatus
	var email string
	var linkedStudentID sql.NullString
	err = tx.QueryRow(`
		SELECT status, email, student_id
		FROM admission_applications
		WHERE institution_id = $1 AND application_no = $2
		FOR UPDATE
	`, institutionID, applicationNo).Scan(&status, &email, &linkedStudentID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrAdmissionNotFound
	}
	if err != nil {
		return fmt.Errorf("load application for enrollment: %w", err)
	}
	if status != models.AdmissionApproved || linkedStudentID.Valid {
		return ErrAdmissionNotApproved
	}

	var matchedStudentID string
	err = tx.QueryRow(`
		SELECT id
		FROM users
		WHERE institution_id = $1
		  AND id = $2
		  AND LOWER(email) = $3
		  AND role = 'student'
		FOR SHARE
	`, institutionID, studentID, email).Scan(&matchedStudentID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrAdmissionStudentNotFound
	}
	if err != nil {
		return fmt.Errorf("verify applicant student account: %w", err)
	}

	if _, err := tx.Exec(`
		UPDATE admission_applications
		SET status = $3, student_id = $4, updated_at = NOW()
		WHERE institution_id = $1 AND application_no = $2
	`, institutionID, applicationNo, models.AdmissionEnrolled, matchedStudentID); err != nil {
		return fmt.Errorf("link student to admission application: %w", err)
	}
	if _, err := tx.Exec(`
		INSERT INTO admission_application_events (
			institution_id, application_no, actor_id, previous_status, new_status, note
		) VALUES ($1, $2, $3, $4, $5, $6)
	`, institutionID, applicationNo, actorID, status, models.AdmissionEnrolled, strings.TrimSpace(note)); err != nil {
		return fmt.Errorf("record application enrollment: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit application enrollment: %w", err)
	}
	return nil
}

func (r *PostgresAdmissionRepository) transitionApplication(
	institutionID int64,
	applicationNo, actorID, note string,
	newStatus models.AdmissionStatus,
) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin application review: %w", err)
	}
	defer tx.Rollback()

	var previousStatus models.AdmissionStatus
	err = tx.QueryRow(`
		SELECT status
		FROM admission_applications
		WHERE institution_id = $1 AND application_no = $2
		FOR UPDATE
	`, institutionID, applicationNo).Scan(&previousStatus)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrAdmissionNotFound
	}
	if err != nil {
		return fmt.Errorf("load application for review: %w", err)
	}
	if previousStatus != models.AdmissionPending {
		return ErrAdmissionAlreadyReviewed
	}

	updateQuery := `
		UPDATE admission_applications
		SET status = $3, updated_at = NOW(),
		    admission_date = CASE WHEN $3 = 'approved' THEN CURRENT_DATE ELSE admission_date END
		WHERE institution_id = $1 AND application_no = $2;
	`
	if _, err := tx.Exec(updateQuery, institutionID, applicationNo, newStatus); err != nil {
		return fmt.Errorf("update application status: %w", err)
	}

	if _, err := tx.Exec(`
		INSERT INTO admission_application_events (
			institution_id, application_no, actor_id, previous_status, new_status, note
		) VALUES ($1, $2, $3, $4, $5, $6)
	`, institutionID, applicationNo, actorID, previousStatus, newStatus, strings.TrimSpace(note)); err != nil {
		return fmt.Errorf("record application review: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit application review: %w", err)
	}
	return nil
}

type admissionRow interface {
	Scan(dest ...any) error
}

func scanAdmissionApplication(row admissionRow) (*models.AdmissionApplication, error) {
	var application models.AdmissionApplication
	var admissionDate, acceptancePaidAt sql.NullTime
	var studentID sql.NullString
	err := row.Scan(
		&application.ID,
		&application.InstitutionID,
		&application.ApplicationNo,
		&application.ApplicantName,
		&application.Email,
		&application.Phone,
		&application.FacultyID,
		&application.DepartmentID,
		&application.Programme,
		&application.Session,
		&application.Status,
		&admissionDate,
		&application.AcceptancePaid,
		&application.CreatedAt,
		&application.UpdatedAt,
		&application.OfferLetterGenerated,
		&application.AcceptanceFeeAmount,
		&acceptancePaidAt,
		&studentID,
	)
	if err != nil {
		return nil, err
	}
	if admissionDate.Valid {
		application.AdmissionDate = &admissionDate.Time
	}
	if acceptancePaidAt.Valid {
		application.AcceptancePaidAt = &acceptancePaidAt.Time
	}
	if studentID.Valid {
		application.StudentID = studentID.String
	}
	return &application, nil
}
