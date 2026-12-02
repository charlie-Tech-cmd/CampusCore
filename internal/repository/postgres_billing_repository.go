package repository

import (
	"database/sql"

	"campuscore/internal/models"
)

type PostgresBillingRepository struct {
	db *sql.DB
}

func NewPostgresBillingRepository(
	db *sql.DB,
) *PostgresBillingRepository {

	return &PostgresBillingRepository{
		db: db,
	}
}

func (r *PostgresBillingRepository) CreateInvoice(
	invoice *models.Invoice,
) error {

	query := `
		INSERT INTO invoices (
			institution_id,
			invoice_number,
			owner_id,
			owner_type,
			fee_type,
			session,
			amount,
			status,
			due_date,
			created_at,
			updated_at
		)
		VALUES (
			$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11
		)
	`

	_, err := r.db.Exec(
		query,
		invoice.InstitutionID,
		invoice.InvoiceNumber,
		invoice.OwnerID,
		invoice.OwnerType,
		invoice.FeeType,
		invoice.Session,
		invoice.Amount,
		invoice.Status,
		invoice.DueDate,
		invoice.CreatedAt,
		invoice.UpdatedAt,
	)

	return err
}

func (r *PostgresBillingRepository) FindInvoiceByID(
	institutionID int64,
	id int,
) (*models.Invoice, error) {

	query := `
		SELECT
			id,
			institution_id,
			invoice_number,
			owner_id,
			owner_type,
			fee_type,
			session,
			amount,
			status,
			due_date,
			created_at,
			updated_at
		FROM invoices
		WHERE institution_id = $1 AND id = $2
	`

	invoice := &models.Invoice{}

	err := r.db.QueryRow(
		query,
		institutionID,
		id,
	).Scan(
		&invoice.ID,
		&invoice.InstitutionID,
		&invoice.InvoiceNumber,
		&invoice.OwnerID,
		&invoice.OwnerType,
		&invoice.FeeType,
		&invoice.Session,
		&invoice.Amount,
		&invoice.Status,
		&invoice.DueDate,
		&invoice.CreatedAt,
		&invoice.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return invoice, nil
}

func (r *PostgresBillingRepository) FindOwnerInvoices(
	institutionID int64,
	ownerID string,
	ownerType string,
) ([]models.Invoice, error) {

	return r.FindInvoicesByOwner(institutionID, ownerID, ownerType)
}

func (r *PostgresBillingRepository) UpdateInvoice(
	invoice *models.Invoice,
) error {

	query := `
		UPDATE invoices
		SET
			owner_id = $2,
			owner_type = $3,
			fee_type = $4,
			session = $5,
			amount = $6,
			status = $7,
			due_date = $8,
			updated_at = $9
		WHERE institution_id = $1 AND id = $10
	`

	_, err := r.db.Exec(
		query,
		invoice.InstitutionID,
		invoice.OwnerID,
		invoice.OwnerType,
		invoice.FeeType,
		invoice.Session,
		invoice.Amount,
		invoice.Status,
		invoice.DueDate,
		invoice.UpdatedAt,
		invoice.ID,
	)

	return err
}

func (r *PostgresBillingRepository) MarkInvoicePaid(
	institutionID int64,
	id int,
) error {

	query := `
		UPDATE invoices
		SET
			status = $1,
			updated_at = NOW()
		WHERE institution_id = $2 AND id = $3
	`

	_, err := r.db.Exec(
		query,
		models.InvoicePaid,
		institutionID,
		id,
	)

	return err
}

func (r *PostgresBillingRepository) FindInvoiceByNumber(
	institutionID int64,
	invoiceNumber string,
) (*models.Invoice, error) {

	query := `
		SELECT
			id,
			institution_id,
			invoice_number,
			owner_id,
			owner_type,
			fee_type,
			session,
			amount,
			status,
			due_date,
			created_at,
			updated_at
		FROM invoices
		WHERE institution_id = $1 AND invoice_number = $2
	`

	invoice := &models.Invoice{}

	err := r.db.QueryRow(
		query,
		institutionID,
		invoiceNumber,
	).Scan(
		&invoice.ID,
		&invoice.InstitutionID,
		&invoice.InvoiceNumber,
		&invoice.OwnerID,
		&invoice.OwnerType,
		&invoice.FeeType,
		&invoice.Session,
		&invoice.Amount,
		&invoice.Status,
		&invoice.DueDate,
		&invoice.CreatedAt,
		&invoice.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return invoice, nil
}

func (r *PostgresBillingRepository) FindInvoicesByOwner(
	institutionID int64,
	ownerID string,
	ownerType string,
) ([]models.Invoice, error) {

	query := `
		SELECT
			id,
			institution_id,
			invoice_number,
			owner_id,
			owner_type,
			fee_type,
			session,
			amount,
			status,
			due_date,
			created_at,
			updated_at
		FROM invoices
		WHERE institution_id = $1
		AND owner_id = $2
		AND owner_type = $3
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(
		query,
		institutionID,
		ownerID,
		ownerType,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var invoices []models.Invoice

	for rows.Next() {

		var invoice models.Invoice

		err := rows.Scan(
			&invoice.ID,
			&invoice.InstitutionID,
			&invoice.InvoiceNumber,
			&invoice.OwnerID,
			&invoice.OwnerType,
			&invoice.FeeType,
			&invoice.Session,
			&invoice.Amount,
			&invoice.Status,
			&invoice.DueDate,
			&invoice.CreatedAt,
			&invoice.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		invoices = append(invoices, invoice)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return invoices, nil
}

func (r *PostgresBillingRepository) FindOutstandingInvoices(
	institutionID int64,
	ownerID string,
	ownerType string,
) ([]models.Invoice, error) {

	query := `
		SELECT
			id,
			institution_id,
			invoice_number,
			owner_id,
			owner_type,
			fee_type,
			session,
			amount,
			status,
			due_date,
			created_at,
			updated_at
		FROM invoices
		WHERE institution_id = $1
		AND owner_id = $2
		AND owner_type = $3
		AND status = $4
		ORDER BY due_date ASC
	`

	rows, err := r.db.Query(
		query,
		institutionID,
		ownerID,
		ownerType,
		models.InvoicePending,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var invoices []models.Invoice

	for rows.Next() {

		var invoice models.Invoice

		err := rows.Scan(
			&invoice.ID,
			&invoice.InstitutionID,
			&invoice.InvoiceNumber,
			&invoice.OwnerID,
			&invoice.OwnerType,
			&invoice.FeeType,
			&invoice.Session,
			&invoice.Amount,
			&invoice.Status,
			&invoice.DueDate,
			&invoice.CreatedAt,
			&invoice.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		invoices = append(invoices, invoice)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return invoices, nil
}
