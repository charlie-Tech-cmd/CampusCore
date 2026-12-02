package repository

import (
	"context"
	"database/sql"

	"campuscore/internal/models"
)

type PostgresPaymentGatewayRepository struct {
	db *sql.DB
}

func NewPostgresPaymentGatewayRepository(db *sql.DB) *PostgresPaymentGatewayRepository {
	return &PostgresPaymentGatewayRepository{db: db}
}

func (r *PostgresPaymentGatewayRepository) GetConfig(institutionID int64) (*models.PaymentProviderConfig, []byte, error) {
	var config models.PaymentProviderConfig
	var credentials []byte
	err := r.db.QueryRow(`
		SELECT institution_id, provider_id, environment, encrypted_credentials,
		       enabled, currencies, payment_methods, COALESCE(updated_by, ''), updated_at
		FROM institution_payment_configs
		WHERE institution_id = $1`,
		institutionID,
	).Scan(
		&config.InstitutionID,
		&config.ProviderID,
		&config.Environment,
		&credentials,
		&config.Enabled,
		&config.Currencies,
		&config.Methods,
		&config.UpdatedBy,
		&config.UpdatedAt,
	)
	if err != nil {
		return nil, nil, err
	}
	return &config, credentials, nil
}

func (r *PostgresPaymentGatewayRepository) SaveConfig(
	config *models.PaymentProviderConfig,
	encryptedCredentials []byte,
) error {
	_, err := r.db.Exec(`
		INSERT INTO institution_payment_configs (
			institution_id, provider_id, environment, encrypted_credentials,
			enabled, currencies, payment_methods, updated_by, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,NOW())
		ON CONFLICT (institution_id) DO UPDATE SET
			provider_id = EXCLUDED.provider_id,
			environment = EXCLUDED.environment,
			encrypted_credentials = EXCLUDED.encrypted_credentials,
			enabled = EXCLUDED.enabled,
			currencies = EXCLUDED.currencies,
			payment_methods = EXCLUDED.payment_methods,
			updated_by = EXCLUDED.updated_by,
			updated_at = NOW()`,
		config.InstitutionID,
		config.ProviderID,
		config.Environment,
		encryptedCredentials,
		config.Enabled,
		config.Currencies,
		config.Methods,
		config.UpdatedBy,
	)
	return err
}

func (r *PostgresPaymentGatewayRepository) CreateAttempt(ctx context.Context, attempt *models.PaymentAttempt) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO payment_attempts (
			institution_id, provider_id, invoice_number, student_id, reference,
			idempotency_key, amount_minor, currency, fee_type, session, status, checkout_url
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		ON CONFLICT (institution_id, idempotency_key) DO NOTHING`,
		attempt.InstitutionID,
		attempt.ProviderID,
		nullString(attempt.InvoiceNumber),
		nullString(attempt.StudentID),
		attempt.Reference,
		attempt.IdempotencyKey,
		attempt.AmountMinor,
		attempt.Currency,
		attempt.FeeType,
		attempt.Session,
		attempt.Status,
		attempt.CheckoutURL,
	)
	return err
}

func nullString(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func (r *PostgresPaymentGatewayRepository) FindAttemptByIdempotency(
	ctx context.Context,
	institutionID int64,
	idempotencyKey string,
) (*models.PaymentAttempt, error) {
	var attempt models.PaymentAttempt
	var invoiceNumber, studentID, checkoutURL, providerTransactionID sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT id, institution_id, provider_id, invoice_number, student_id,
		       reference, idempotency_key, amount_minor, currency, fee_type, session, status,
		       checkout_url, provider_transaction_id, created_at, updated_at
		FROM payment_attempts
		WHERE institution_id = $1 AND idempotency_key = $2
		LIMIT 1`,
		institutionID,
		idempotencyKey,
	).Scan(
		&attempt.ID,
		&attempt.InstitutionID,
		&attempt.ProviderID,
		&invoiceNumber,
		&studentID,
		&attempt.Reference,
		&attempt.IdempotencyKey,
		&attempt.AmountMinor,
		&attempt.Currency,
		&attempt.FeeType,
		&attempt.Session,
		&attempt.Status,
		&checkoutURL,
		&providerTransactionID,
		&attempt.CreatedAt,
		&attempt.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	attempt.InvoiceNumber = invoiceNumber.String
	attempt.StudentID = studentID.String
	attempt.CheckoutURL = checkoutURL.String
	attempt.ProviderTransactionID = providerTransactionID.String
	return &attempt, nil
}

func (r *PostgresPaymentGatewayRepository) FindAttemptByReference(
	ctx context.Context,
	institutionID int64,
	reference string,
) (*models.PaymentAttempt, error) {
	var attempt models.PaymentAttempt
	var invoiceNumber, studentID, checkoutURL, providerTransactionID sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT id, institution_id, provider_id, invoice_number, student_id,
		       reference, idempotency_key, amount_minor, currency, fee_type, session, status,
		       checkout_url, provider_transaction_id, created_at, updated_at
		FROM payment_attempts
		WHERE institution_id = $1 AND reference = $2
		LIMIT 1`,
		institutionID,
		reference,
	).Scan(
		&attempt.ID,
		&attempt.InstitutionID,
		&attempt.ProviderID,
		&invoiceNumber,
		&studentID,
		&attempt.Reference,
		&attempt.IdempotencyKey,
		&attempt.AmountMinor,
		&attempt.Currency,
		&attempt.FeeType,
		&attempt.Session,
		&attempt.Status,
		&checkoutURL,
		&providerTransactionID,
		&attempt.CreatedAt,
		&attempt.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	attempt.InvoiceNumber = invoiceNumber.String
	attempt.StudentID = studentID.String
	attempt.CheckoutURL = checkoutURL.String
	attempt.ProviderTransactionID = providerTransactionID.String
	return &attempt, nil
}

func (r *PostgresPaymentGatewayRepository) UpdateAttemptStatus(
	ctx context.Context,
	institutionID int64,
	reference, status, providerTransactionID string,
) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE payment_attempts
		SET status = $3,
		    provider_transaction_id = NULLIF($4, ''),
		    updated_at = NOW()
		WHERE institution_id = $1 AND reference = $2`,
		institutionID,
		reference,
		status,
		providerTransactionID,
	)
	return err
}

func (r *PostgresPaymentGatewayRepository) InsertWebhook(
	ctx context.Context,
	institutionID int64,
	providerID, eventID, reference, status string,
	payload []byte,
) (bool, error) {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO payment_webhook_events (
			institution_id, provider_id, event_id, reference, status, payload, processed
		) VALUES ($1,$2,$3,$4,$5,$6,FALSE)
		ON CONFLICT (institution_id, provider_id, event_id) DO NOTHING`,
		institutionID,
		providerID,
		eventID,
		reference,
		status,
		payload,
	)
	if err != nil {
		return false, err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	return rows > 0, nil
}

func (r *PostgresPaymentGatewayRepository) MarkWebhookProcessed(
	ctx context.Context,
	institutionID int64,
	providerID, eventID string,
) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE payment_webhook_events
		SET processed = TRUE, processed_at = NOW()
		WHERE institution_id = $1 AND provider_id = $2 AND event_id = $3`,
		institutionID,
		providerID,
		eventID,
	)
	return err
}
