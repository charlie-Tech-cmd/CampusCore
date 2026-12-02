package repository

import (
	"context"
	"database/sql"
	"errors"

	"campuscore/internal/models"
	"campuscore/internal/tenant"
)

// PostgresFinancialRepository stores financial data in PostgreSQL.
type PostgresFinancialRepository struct {
	db *sql.DB
}

// NewPostgresFinancialRepository creates a new financial repository.
func NewPostgresFinancialRepository(db *sql.DB) *PostgresFinancialRepository {
	return &PostgresFinancialRepository{
		db: db,
	}
}

// GetFeeStructure returns the fee structure for a department and level.
func (r *PostgresFinancialRepository) GetFeeStructure(
	ctx context.Context,
	departmentID, level int,
	feeType, session string,
) (*models.FeeStructure, error) {
	institutionID, ok := tenant.InstitutionID(ctx)
	if !ok {
		return nil, errors.New("institution context is required")
	}

	query := `
		SELECT
			id,
			institution_id,
			department_id,
			level,
			fee_type,
			amount_required,
			session
		FROM fee_structures
		WHERE institution_id = $1
			AND department_id = $2
			AND level = $3
			AND fee_type = $4
			AND session = $5
	`

	var fee models.FeeStructure

	err := r.db.QueryRowContext(
		ctx,
		query,
		institutionID,
		departmentID,
		level,
		feeType,
		session,
	).Scan(
		&fee.ID,
		&fee.InstitutionID,
		&fee.DepartmentID,
		&fee.Level,
		&fee.FeeType,
		&fee.AmountRequired,
		&fee.Session,
	)

	if err != nil {
		return nil, err
	}

	return &fee, nil
}

// RecordPayment saves a payment.
func (r *PostgresFinancialRepository) RecordPayment(
	ctx context.Context,
	payment *models.FeePayment,
) error {
	institutionID, ok := tenant.InstitutionID(ctx)
	if !ok {
		return errors.New("institution context is required")
	}

	query := `
		INSERT INTO fee_payments
			(institution_id,
			 student_id,
			 gateway_reference,
			 amount_paid,
			 fee_type,
			 session,
			 status)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		institutionID,
		payment.StudentID,
		payment.GatewayReference,
		payment.AmountPaid,
		payment.FeeType,
		payment.Session,
		payment.Status,
	)

	return err
}

// CheckPaymentExists checks whether a payment already exists.
func (r *PostgresFinancialRepository) CheckPaymentExists(
	ctx context.Context,
	gatewayRef string,
) (bool, error) {
	institutionID, ok := tenant.InstitutionID(ctx)
	if !ok {
		return false, errors.New("institution context is required")
	}

	query := `
		SELECT EXISTS(
			SELECT 1
			FROM fee_payments
			WHERE institution_id = $1 AND gateway_reference = $2
		)
	`

	var exists bool

	err := r.db.QueryRowContext(ctx, query, institutionID, gatewayRef).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

// GetStudentClearanceStatus returns a student's clearance records.
func (r *PostgresFinancialRepository) GetStudentClearanceStatus(
	ctx context.Context,
	studentID string,
) ([]models.StudentClearance, error) {
	institutionID, ok := tenant.InstitutionID(ctx)
	if !ok {
		return nil, errors.New("institution context is required")
	}

	query := `
		SELECT
			sc.id,
			sc.institution_id,
			sc.student_id,
			sc.office_id,
			co.office_name,
			sc.status,
			sc.assigned_staff_id,
			sc.updated_at
		FROM student_clearances sc
		JOIN clearance_offices co
			ON sc.office_id = co.id AND co.institution_id = sc.institution_id
		WHERE sc.institution_id = $1 AND sc.student_id = $2
	`

	rows, err := r.db.QueryContext(ctx, query, institutionID, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var clearances []models.StudentClearance

	for rows.Next() {
		var clearance models.StudentClearance

		err := rows.Scan(
			&clearance.ID,
			&clearance.InstitutionID,
			&clearance.StudentID,
			&clearance.OfficeID,
			&clearance.OfficeName,
			&clearance.Status,
			&clearance.AssignedStaff,
			&clearance.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		clearances = append(clearances, clearance)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return clearances, nil
}

// UpdateClearanceStatus updates one clearance record.
func (r *PostgresFinancialRepository) UpdateClearanceStatus(
	ctx context.Context,
	studentID string,
	officeID int,
	status models.ClearanceStatus,
	staffID string,
) error {
	institutionID, ok := tenant.InstitutionID(ctx)
	if !ok {
		return errors.New("institution context is required")
	}

	query := `
		UPDATE student_clearances
		SET
			status = $3,
			assigned_staff_id = $4,
			updated_at = NOW()
		WHERE institution_id = $1
			AND student_id = $2
			AND office_id = $5
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		institutionID,
		studentID,
		status,
		staffID,
		officeID,
	)

	return err
}

// CreateTicket saves a support ticket.
func (r *PostgresFinancialRepository) CreateTicket(
	ctx context.Context,
	ticket *models.SupportTicket,
) error {
	institutionID, ok := tenant.InstitutionID(ctx)
	if !ok {
		return errors.New("institution context is required")
	}

	query := `
		INSERT INTO support_tickets
			(institution_id,
			 student_id,
			 category,
			 status,
			 subject,
			 message)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		institutionID,
		ticket.StudentID,
		ticket.Category,
		ticket.Status,
		ticket.Subject,
		ticket.Message,
	)

	return err
}
