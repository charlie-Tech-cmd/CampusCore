package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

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
			first_name,
			surname,
			middle_name,
			email,
			phone,
			faculty_id,
			department_id,
			programme,
			entry_level,
			session
		)
		SELECT $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13
		WHERE EXISTS (
			SELECT 1
			FROM departments d
			WHERE d.institution_id = $1
			  AND d.id = $10
			  AND d.faculty_id = $9
		)
		AND EXISTS (
			SELECT 1
			FROM academic_sessions s
			WHERE s.institution_id = $1
			  AND s.session_name = $13
		)
		RETURNING id, created_at, updated_at;
	`
	err = tx.QueryRow(
		query,
		application.InstitutionID,
		application.ApplicationNo,
		application.ApplicantName,
		application.FirstName,
		application.Surname,
		application.MiddleName,
		application.Email,
		application.Phone,
		application.FacultyID,
		application.DepartmentID,
		application.Programme,
		application.EntryLevel,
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
	_, err = tx.Exec(`
		INSERT INTO admission_tokens (
			institution_id, application_no, purpose, token_hash, expires_at
		) VALUES ($1, $2, 'applicant_portal', $3, $4)
	`, application.InstitutionID, application.ApplicationNo, application.PortalAccessTokenHash, application.PortalTokenExpiresAt)
	if err != nil {
		return fmt.Errorf("store applicant access token: %w", err)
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
			id, institution_id, application_no, applicant_name, first_name, surname,
			middle_name, email, phone, faculty_id, department_id, programme, entry_level,
			session, status, admission_date, offer_expires_at,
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
			id, institution_id, application_no, applicant_name, first_name, surname,
			middle_name, email, phone, faculty_id, department_id, programme, entry_level,
			session, status, admission_date, offer_expires_at,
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

func (r *PostgresAdmissionRepository) UploadDocument(
	institutionID int64,
	portalTokenHash string,
	document *models.AdmissionDocument,
) error {
	err := r.db.QueryRow(`
		INSERT INTO admission_documents (
			institution_id, application_no, document_type, file_name,
			media_type, file_size, sha256, contents
		)
		SELECT $1, $2, $3, $4, $5, $6, $7, $8
		WHERE EXISTS (
			SELECT 1
			FROM admission_tokens t
			JOIN admission_applications a
			  ON a.institution_id = t.institution_id
			 AND a.application_no = t.application_no
			WHERE t.institution_id = $1
			  AND t.application_no = $2
			  AND t.purpose = 'applicant_portal'
			  AND t.token_hash = $9
			  AND t.consumed_at IS NULL
			  AND t.expires_at > NOW()
			  AND a.status NOT IN ('rejected', 'withdrawn', 'graduated')
		)
		RETURNING id, uploaded_at
	`, institutionID, document.ApplicationNo, document.DocumentType, document.FileName,
		document.MediaType, document.FileSize, document.SHA256, document.Contents, portalTokenHash,
	).Scan(&document.ID, &document.UploadedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return models.ErrAdmissionPortalTokenInvalid
	}
	if err != nil {
		return fmt.Errorf("save admission document: %w", err)
	}
	return nil
}

func (r *PostgresAdmissionRepository) ListDocuments(
	institutionID int64,
	applicationNo string,
) ([]models.AdmissionDocument, error) {
	rows, err := r.db.Query(`
		SELECT id, institution_id, application_no, document_type, file_name,
		       media_type, file_size, sha256, verification_status, reviewed_by,
		       review_note, reviewed_at, uploaded_at
		FROM admission_documents
		WHERE institution_id = $1 AND application_no = $2
		ORDER BY uploaded_at DESC, id DESC
	`, institutionID, applicationNo)
	if err != nil {
		return nil, fmt.Errorf("list admission documents: %w", err)
	}
	defer rows.Close()

	documents := make([]models.AdmissionDocument, 0)
	for rows.Next() {
		var document models.AdmissionDocument
		var reviewedBy sql.NullString
		var reviewedAt sql.NullTime
		if err := rows.Scan(
			&document.ID,
			&document.InstitutionID,
			&document.ApplicationNo,
			&document.DocumentType,
			&document.FileName,
			&document.MediaType,
			&document.FileSize,
			&document.SHA256,
			&document.VerificationStatus,
			&reviewedBy,
			&document.ReviewNote,
			&reviewedAt,
			&document.UploadedAt,
		); err != nil {
			return nil, fmt.Errorf("scan admission document: %w", err)
		}
		if reviewedBy.Valid {
			document.ReviewedBy = reviewedBy.String
		}
		if reviewedAt.Valid {
			document.ReviewedAt = &reviewedAt.Time
		}
		documents = append(documents, document)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate admission documents: %w", err)
	}
	return documents, nil
}

func (r *PostgresAdmissionRepository) GetDocument(
	institutionID int64,
	documentID int64,
) (*models.AdmissionDocument, error) {
	var document models.AdmissionDocument
	var reviewedBy, reviewNote sql.NullString
	var reviewedAt sql.NullTime
	err := r.db.QueryRow(`
		SELECT id, institution_id, application_no, document_type, file_name,
		       media_type, file_size, sha256, contents, verification_status,
		       reviewed_by, review_note, reviewed_at, uploaded_at
		FROM admission_documents
		WHERE institution_id = $1 AND id = $2
	`, institutionID, documentID).Scan(
		&document.ID,
		&document.InstitutionID,
		&document.ApplicationNo,
		&document.DocumentType,
		&document.FileName,
		&document.MediaType,
		&document.FileSize,
		&document.SHA256,
		&document.Contents,
		&document.VerificationStatus,
		&reviewedBy,
		&reviewNote,
		&reviewedAt,
		&document.UploadedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, models.ErrAdmissionDocumentNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get admission document: %w", err)
	}
	if reviewedBy.Valid {
		document.ReviewedBy = reviewedBy.String
	}
	if reviewNote.Valid {
		document.ReviewNote = reviewNote.String
	}
	if reviewedAt.Valid {
		document.ReviewedAt = &reviewedAt.Time
	}
	return &document, nil
}

func (r *PostgresAdmissionRepository) ReviewDocument(
	institutionID int64,
	documentID int64,
	actorID, status, note string,
) error {
	result, err := r.db.Exec(`
		UPDATE admission_documents
		SET verification_status = $3, reviewed_by = $4, review_note = $5, reviewed_at = NOW()
		WHERE institution_id = $1 AND id = $2 AND verification_status = 'pending'
	`, institutionID, documentID, status, actorID, strings.TrimSpace(note))
	if err != nil {
		return fmt.Errorf("review admission document: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check reviewed admission document: %w", err)
	}
	if rows == 0 {
		return models.ErrAdmissionDocumentNotFound
	}
	return nil
}

func (r *PostgresAdmissionRepository) IssueOffer(
	institutionID int64,
	applicationNo, actorID, note, tokenHash string,
	expiresAt time.Time,
) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin offer issuance: %w", err)
	}
	defer tx.Rollback()

	var status models.AdmissionStatus
	var documentsNotReady bool
	err = tx.QueryRow(`
		SELECT a.status,
		       EXISTS (
		           SELECT 1 FROM admission_documents d
		           WHERE d.institution_id = a.institution_id
		             AND d.application_no = a.application_no
		             AND d.verification_status <> 'verified'
		             AND NOT EXISTS (
		                 SELECT 1 FROM admission_documents newer
		                 WHERE newer.institution_id = d.institution_id
		                   AND newer.application_no = d.application_no
		                   AND newer.document_type = d.document_type
		                   AND (newer.uploaded_at, newer.id) > (d.uploaded_at, d.id)
		             )
		       )
		FROM admission_applications a
		WHERE a.institution_id = $1 AND a.application_no = $2
		FOR UPDATE
	`, institutionID, applicationNo).Scan(&status, &documentsNotReady)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrAdmissionNotFound
	}
	if err != nil {
		return fmt.Errorf("load application for offer: %w", err)
	}
	if status != models.AdmissionApproved && status != models.AdmissionOffered {
		return ErrAdmissionAlreadyReviewed
	}
	if documentsNotReady {
		return models.ErrAdmissionOfferNotReady
	}

	if _, err := tx.Exec(`
		UPDATE admission_tokens
		SET consumed_at = NOW()
		WHERE institution_id = $1 AND application_no = $2
		  AND purpose = 'offer_acceptance' AND consumed_at IS NULL
	`, institutionID, applicationNo); err != nil {
		return fmt.Errorf("invalidate prior offer tokens: %w", err)
	}
	if _, err := tx.Exec(`
		UPDATE admission_applications
		SET status = $3, offer_expires_at = $4, updated_at = NOW()
		WHERE institution_id = $1 AND application_no = $2
	`, institutionID, applicationNo, models.AdmissionOffered, expiresAt); err != nil {
		return fmt.Errorf("update application offer status: %w", err)
	}
	if _, err := tx.Exec(`
		INSERT INTO admission_tokens (
			institution_id, application_no, purpose, token_hash, expires_at
		) VALUES ($1, $2, 'offer_acceptance', $3, $4)
	`, institutionID, applicationNo, tokenHash, expiresAt); err != nil {
		return fmt.Errorf("store offer acceptance token: %w", err)
	}
	if _, err := tx.Exec(`
		INSERT INTO admission_application_events (
			institution_id, application_no, actor_id, previous_status, new_status, note
		) VALUES ($1, $2, $3, $4, $5, $6)
	`, institutionID, applicationNo, actorID, status, models.AdmissionOffered, strings.TrimSpace(note)); err != nil {
		return fmt.Errorf("record offer issuance: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit offer issuance: %w", err)
	}
	return nil
}

func (r *PostgresAdmissionRepository) IssueActivation(
	institutionID int64,
	applicationNo, actorID, note, tokenHash string,
	expiresAt time.Time,
) (string, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return "", fmt.Errorf("begin activation email issuance: %w", err)
	}
	defer tx.Rollback()

	var email, studentID string
	var status models.AdmissionStatus
	var isActive bool
	err = tx.QueryRow(`
		SELECT a.email, a.student_id, a.status, u.is_active
		FROM admission_applications a
		JOIN users u
		  ON u.institution_id = a.institution_id
		 AND u.id = a.student_id
		WHERE a.institution_id = $1 AND a.application_no = $2
		FOR UPDATE OF a, u
	`, institutionID, applicationNo).Scan(&email, &studentID, &status, &isActive)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrAdmissionNotFound
	}
	if err != nil {
		return "", fmt.Errorf("load student for activation email: %w", err)
	}
	if status != models.AdmissionAccepted || isActive {
		return "", models.ErrAdmissionActivationNotPending
	}
	if _, err := tx.Exec(`
		UPDATE admission_tokens
		SET consumed_at = NOW()
		WHERE institution_id = $1 AND application_no = $2
		  AND purpose = 'account_activation' AND consumed_at IS NULL
	`, institutionID, applicationNo); err != nil {
		return "", fmt.Errorf("invalidate prior activation token: %w", err)
	}
	if _, err := tx.Exec(`
		INSERT INTO admission_tokens (
			institution_id, application_no, purpose, token_hash, expires_at
		) VALUES ($1, $2, 'account_activation', $3, $4)
	`, institutionID, applicationNo, tokenHash, expiresAt); err != nil {
		return "", fmt.Errorf("store replacement activation token: %w", err)
	}
	if _, err := tx.Exec(`
		INSERT INTO admission_application_events (
			institution_id, application_no, actor_id, previous_status, new_status, note
		) VALUES ($1, $2, $3, $4, $4, $5)
	`, institutionID, applicationNo, actorID, status, strings.TrimSpace(note)); err != nil {
		return "", fmt.Errorf("record activation email resend: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("commit activation email issuance: %w", err)
	}
	return email, nil
}

func (r *PostgresAdmissionRepository) AcceptOffer(
	institutionID int64,
	tokenHash string,
	student *models.User,
	activationTokenHash string,
	activationExpires time.Time,
) (string, bool, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return "", false, fmt.Errorf("begin offer acceptance: %w", err)
	}
	defer tx.Rollback()

	var applicationNo, email, firstName, surname string
	var middleName sql.NullString
	var status models.AdmissionStatus
	var departmentID, entryLevel int
	err = tx.QueryRow(`
		SELECT a.application_no, a.email, a.first_name, a.surname, a.middle_name,
		       a.department_id, a.entry_level, a.status
		FROM admission_tokens t
		JOIN admission_applications a
		  ON a.institution_id = t.institution_id
		 AND a.application_no = t.application_no
		WHERE t.institution_id = $1
		  AND t.token_hash = $2
		  AND t.purpose = 'offer_acceptance'
		  AND t.consumed_at IS NULL
		  AND t.expires_at > NOW()
		FOR UPDATE OF t, a
	`, institutionID, tokenHash).Scan(
		&applicationNo,
		&email,
		&firstName,
		&surname,
		&middleName,
		&departmentID,
		&entryLevel,
		&status,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, models.ErrAdmissionOfferTokenInvalid
	}
	if err != nil {
		return "", false, fmt.Errorf("load offer for acceptance: %w", err)
	}
	if status != models.AdmissionOffered {
		return "", false, models.ErrAdmissionOfferTokenInvalid
	}

	var studentID, role string
	var isActive bool
	err = tx.QueryRow(`
		SELECT id, role, is_active
		FROM users
		WHERE institution_id = $1 AND LOWER(email) = $2
		FOR UPDATE
	`, institutionID, email).Scan(&studentID, &role, &isActive)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", false, fmt.Errorf("check existing applicant account: %w", err)
	}
	needsActivation := true
	if errors.Is(err, sql.ErrNoRows) {
		student.InstitutionID = institutionID
		student.Email = email
		student.FirstName = firstName
		student.Surname = surname
		if middleName.Valid {
			student.MiddleName = middleName.String
		}
		student.DepartmentID = departmentID
		student.Level = entryLevel
		student.Role = models.RoleStudent
		student.IsActive = false
		_, err = tx.Exec(`
			INSERT INTO users (
				id, institution_id, surname, first_name, middle_name, email,
				phone, password_hash, role, department_id, level, is_active
			) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,FALSE)
		`, student.ID, student.InstitutionID, student.Surname, student.FirstName, student.MiddleName,
			student.Email, student.Phone, student.PasswordHash, student.Role, student.DepartmentID, student.Level)
		if err != nil {
			return "", false, fmt.Errorf("create pending student account: %w", err)
		}
		studentID = student.ID
	} else {
		if role != string(models.RoleStudent) {
			return "", false, models.ErrAdmissionAccountConflict
		}
		needsActivation = !isActive
	}

	if _, err := tx.Exec(`
		UPDATE admission_tokens
		SET consumed_at = NOW()
		WHERE institution_id = $1 AND token_hash = $2 AND consumed_at IS NULL
	`, institutionID, tokenHash); err != nil {
		return "", false, fmt.Errorf("consume offer acceptance token: %w", err)
	}

	newStatus := models.AdmissionEnrolled
	if needsActivation {
		newStatus = models.AdmissionAccepted
		if _, err := tx.Exec(`
			INSERT INTO admission_tokens (
				institution_id, application_no, purpose, token_hash, expires_at
			) VALUES ($1, $2, 'account_activation', $3, $4)
		`, institutionID, applicationNo, activationTokenHash, activationExpires); err != nil {
			return "", false, fmt.Errorf("store account activation token: %w", err)
		}
	}
	if _, err := tx.Exec(`
		UPDATE admission_applications
		SET status = $3, student_id = $4, updated_at = NOW()
		WHERE institution_id = $1 AND application_no = $2
	`, institutionID, applicationNo, newStatus, studentID); err != nil {
		return "", false, fmt.Errorf("link student account to application: %w", err)
	}
	if _, err := tx.Exec(`
		INSERT INTO admission_application_events (
			institution_id, application_no, previous_status, new_status, note
		) VALUES ($1, $2, $3, $4, 'offer accepted')
	`, institutionID, applicationNo, models.AdmissionOffered, newStatus); err != nil {
		return "", false, fmt.Errorf("record offer acceptance: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return "", false, fmt.Errorf("commit offer acceptance: %w", err)
	}
	return email, needsActivation, nil
}

func (r *PostgresAdmissionRepository) ActivateStudent(
	institutionID int64,
	tokenHash, passwordHash string,
) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin account activation: %w", err)
	}
	defer tx.Rollback()

	var applicationNo, studentID string
	var status models.AdmissionStatus
	err = tx.QueryRow(`
		SELECT a.application_no, a.student_id, a.status
		FROM admission_tokens t
		JOIN admission_applications a
		  ON a.institution_id = t.institution_id
		 AND a.application_no = t.application_no
		WHERE t.institution_id = $1
		  AND t.token_hash = $2
		  AND t.purpose = 'account_activation'
		  AND t.consumed_at IS NULL
		  AND t.expires_at > NOW()
		FOR UPDATE OF t, a
	`, institutionID, tokenHash).Scan(&applicationNo, &studentID, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return models.ErrAdmissionActivationTokenInvalid
	}
	if err != nil {
		return fmt.Errorf("load activation token: %w", err)
	}
	if status != models.AdmissionAccepted {
		return models.ErrAdmissionActivationNotPending
	}

	result, err := tx.Exec(`
		UPDATE users
		SET password_hash = $3, is_active = TRUE, updated_at = NOW()
		WHERE institution_id = $1 AND id = $2 AND is_active = FALSE
	`, institutionID, studentID, passwordHash)
	if err != nil {
		return fmt.Errorf("activate student account: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check activated student account: %w", err)
	}
	if rows != 1 {
		return models.ErrAdmissionActivationNotPending
	}
	if _, err := tx.Exec(`
		UPDATE admission_tokens
		SET consumed_at = NOW()
		WHERE institution_id = $1 AND token_hash = $2 AND consumed_at IS NULL
	`, institutionID, tokenHash); err != nil {
		return fmt.Errorf("consume account activation token: %w", err)
	}
	if _, err := tx.Exec(`
		UPDATE admission_applications
		SET status = $3, updated_at = NOW()
		WHERE institution_id = $1 AND application_no = $2
		  AND status = 'accepted' AND student_id = $4
	`, institutionID, applicationNo, models.AdmissionEnrolled, studentID); err != nil {
		return fmt.Errorf("complete admission enrollment: %w", err)
	}
	if _, err := tx.Exec(`
		INSERT INTO admission_application_events (
			institution_id, application_no, actor_id, previous_status, new_status, note
		) VALUES ($1, $2, $3, $4, $5, 'account activated')
	`, institutionID, applicationNo, studentID, models.AdmissionAccepted, models.AdmissionEnrolled); err != nil {
		return fmt.Errorf("record account activation: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit account activation: %w", err)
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
	var admissionDate, offerExpiresAt, acceptancePaidAt sql.NullTime
	var middleName, studentID sql.NullString
	err := row.Scan(
		&application.ID,
		&application.InstitutionID,
		&application.ApplicationNo,
		&application.ApplicantName,
		&application.FirstName,
		&application.Surname,
		&middleName,
		&application.Email,
		&application.Phone,
		&application.FacultyID,
		&application.DepartmentID,
		&application.Programme,
		&application.EntryLevel,
		&application.Session,
		&application.Status,
		&admissionDate,
		&offerExpiresAt,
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
	if offerExpiresAt.Valid {
		application.OfferExpiresAt = &offerExpiresAt.Time
	}
	if acceptancePaidAt.Valid {
		application.AcceptancePaidAt = &acceptancePaidAt.Time
	}
	if studentID.Valid {
		application.StudentID = studentID.String
	}
	if middleName.Valid {
		application.MiddleName = middleName.String
	}
	return &application, nil
}
