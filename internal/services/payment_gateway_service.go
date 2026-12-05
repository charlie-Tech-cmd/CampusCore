package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"campuscore/internal/models"
	"campuscore/internal/payments"
	"campuscore/internal/repository"
)

type PaymentGatewayService struct {
	registry *payments.Registry
	repo     *repository.PostgresPaymentGatewayRepository
	finance  models.FinancialRepository
	cipher   payments.Cipher
}

func NewPaymentGatewayService(
	registry *payments.Registry,
	repo *repository.PostgresPaymentGatewayRepository,
	finance models.FinancialRepository,
	cipher payments.Cipher,
) *PaymentGatewayService {
	return &PaymentGatewayService{
		registry: registry,
		repo:     repo,
		finance:  finance,
		cipher:   cipher,
	}
}

type PaymentInitialization struct {
	Reference      string `json:"reference"`
	IdempotencyKey string `json:"idempotency_key"`
	CheckoutURL    string `json:"checkout_url"`
	AccessCode     string `json:"access_code,omitempty"`
	Status         string `json:"status"`
}

type PaymentConfigRequest struct {
	ProviderID  string            `json:"provider"`
	Environment string            `json:"environment"`
	Credentials map[string]string `json:"credentials"`
	Currencies  []string          `json:"currencies"`
	Methods     []string          `json:"payment_methods"`
	Enabled     bool              `json:"enabled"`
}

type PaymentConfigStatus struct {
	ProviderID   string    `json:"provider"`
	Environment  string    `json:"environment"`
	Enabled      bool      `json:"enabled"`
	Currencies   []string  `json:"currencies"`
	Methods      []string  `json:"payment_methods"`
	UpdatedAt    time.Time `json:"updated_at"`
	SecretStored bool      `json:"secret_stored"`
}

func (s *PaymentGatewayService) Providers() []payments.ProviderInfo {
	if s.registry == nil {
		return nil
	}
	return s.registry.Providers()
}

func (s *PaymentGatewayService) GetStatus(institutionID int64) (*PaymentConfigStatus, error) {
	config, _, err := s.repo.GetConfig(institutionID)
	if errors.Is(err, sql.ErrNoRows) {
		return &PaymentConfigStatus{Enabled: false, Currencies: []string{}, Methods: []string{}}, nil
	}
	if err != nil {
		return nil, err
	}
	return &PaymentConfigStatus{
		ProviderID:   config.ProviderID,
		Environment:  config.Environment,
		Enabled:      config.Enabled,
		Currencies:   config.Currencies,
		Methods:      config.Methods,
		UpdatedAt:    config.UpdatedAt,
		SecretStored: true,
	}, nil
}

func (s *PaymentGatewayService) SaveConfig(
	institutionID int64,
	actorID string,
	request PaymentConfigRequest,
) (*PaymentConfigStatus, error) {
	if s.registry == nil || s.repo == nil || s.cipher == nil {
		return nil, errors.New("payment gateway service is not configured")
	}
	request.ProviderID = strings.ToLower(strings.TrimSpace(request.ProviderID))
	request.Environment = strings.ToLower(strings.TrimSpace(request.Environment))
	provider, ok := s.registry.Provider(request.ProviderID)
	if !ok {
		return nil, errors.New("unsupported payment provider")
	}
	if request.Environment != "test" && request.Environment != "live" {
		return nil, errors.New("payment environment must be test or live")
	}

	cleanCredentials := make(payments.Credentials)
	for key, value := range request.Credentials {
		if strings.TrimSpace(value) != "" {
			cleanCredentials[strings.TrimSpace(strings.ToLower(key))] = strings.TrimSpace(value)
		}
	}
	if err := provider.ValidateConfiguration(context.Background(), request.Environment, cleanCredentials); err != nil {
		return nil, err
	}
	if len(request.Currencies) == 0 {
		request.Currencies = []string{"NGN"}
	}
	for i, currency := range request.Currencies {
		request.Currencies[i] = strings.ToUpper(strings.TrimSpace(currency))
	}

	encoded, err := json.Marshal(cleanCredentials)
	if err != nil {
		return nil, errors.New("encode payment credentials")
	}
	encrypted, err := s.cipher.Encrypt(encoded)
	if err != nil {
		return nil, errors.New("encrypt payment credentials")
	}

	config := &models.PaymentProviderConfig{
		InstitutionID: institutionID,
		ProviderID:    request.ProviderID,
		Environment:   request.Environment,
		Enabled:       request.Enabled,
		Currencies:    request.Currencies,
		Methods:       request.Methods,
		UpdatedBy:     actorID,
	}
	if err := s.repo.SaveConfig(config, encrypted); err != nil {
		return nil, err
	}
	return s.GetStatus(institutionID)
}

func (s *PaymentGatewayService) TestConnection(institutionID int64) error {
	provider, credentials, err := s.loadProvider(institutionID)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return provider.CheckAvailability(ctx, credentials)
}

func validateExistingPaymentAttempt(
	existing *models.PaymentAttempt,
	institutionID int64,
	studentID, invoiceNumber string,
	amountMinor int64,
	currency, feeType, session string,
) error {
	if existing == nil {
		return errors.New("existing payment attempt is required")
	}
	if existing.InstitutionID != institutionID {
		return errors.New("idempotency key belongs to another institution")
	}
	if strings.TrimSpace(existing.StudentID) != strings.TrimSpace(studentID) {
		return errors.New("idempotency key belongs to another student")
	}
	if strings.TrimSpace(existing.InvoiceNumber) != strings.TrimSpace(invoiceNumber) ||
		existing.AmountMinor != amountMinor ||
		!strings.EqualFold(strings.TrimSpace(existing.Currency), strings.TrimSpace(currency)) ||
		!strings.EqualFold(strings.TrimSpace(existing.FeeType), strings.TrimSpace(feeType)) ||
		strings.TrimSpace(existing.Session) != strings.TrimSpace(session) {
		return errors.New("idempotency key conflicts with existing payment attempt")
	}
	return nil
}

func (s *PaymentGatewayService) Initialize(
	ctx context.Context,
	institutionID int64,
	studentID, invoiceNumber, feeType, session, currency, idempotencyKey, email, callbackURL string,
	amountMinor int64,
) (*PaymentInitialization, error) {
	if amountMinor <= 0 {
		return nil, errors.New("payment amount must be greater than zero")
	}
	if strings.TrimSpace(idempotencyKey) == "" {
		return nil, errors.New("idempotency key is required")
	}
	if existing, err := s.repo.FindAttemptByIdempotency(ctx, institutionID, idempotencyKey); err == nil {
		if err := validateExistingPaymentAttempt(existing, institutionID, studentID, invoiceNumber, amountMinor, currency, feeType, session); err != nil {
			return nil, err
		}
		return &PaymentInitialization{
			Reference:      existing.Reference,
			IdempotencyKey: existing.IdempotencyKey,
			CheckoutURL:    existing.CheckoutURL,
			Status:         existing.Status,
		}, nil
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	provider, credentials, err := s.loadProvider(institutionID)
	if err != nil {
		return nil, err
	}
	reference := fmt.Sprintf("CC-%d-%s", institutionID, strings.ReplaceAll(idempotencyKey, "-", ""))
	reference = reference[:min(len(reference), 100)]
	checkout, err := provider.InitializePayment(ctx, credentials, payments.InitializeRequest{
		Reference:      reference,
		IdempotencyKey: idempotencyKey,
		AmountMinor:    amountMinor,
		Currency:       strings.ToUpper(currency),
		Email:          email,
		CallbackURL:    callbackURL,
		Metadata: map[string]any{
			"institution_id": institutionID,
			"invoice_number": invoiceNumber,
			"student_id":     studentID,
		},
	})
	if err != nil {
		return nil, err
	}
	attempt := &models.PaymentAttempt{
		InstitutionID:  institutionID,
		ProviderID:     provider.ID(),
		InvoiceNumber:  strings.TrimSpace(invoiceNumber),
		StudentID:      strings.TrimSpace(studentID),
		Reference:      checkout.Reference,
		IdempotencyKey: idempotencyKey,
		AmountMinor:    amountMinor,
		Currency:       strings.ToUpper(currency),
		FeeType:        strings.TrimSpace(strings.ToLower(feeType)),
		Session:        strings.TrimSpace(session),
		Status:         string(payments.StatusPending),
		CheckoutURL:    checkout.CheckoutURL,
	}
	if err := s.repo.CreateAttempt(ctx, attempt); err != nil {
		return nil, err
	}
	return &PaymentInitialization{
		Reference:      checkout.Reference,
		IdempotencyKey: idempotencyKey,
		CheckoutURL:    checkout.CheckoutURL,
		AccessCode:     checkout.AccessCode,
		Status:         string(payments.StatusPending),
	}, nil
}

func (s *PaymentGatewayService) Verify(ctx context.Context, institutionID int64, reference string) error {
	provider, credentials, err := s.loadProvider(institutionID)
	if err != nil {
		return err
	}
	transaction, err := provider.VerifyPayment(ctx, credentials, reference)
	if err != nil {
		return err
	}
	if transaction.Status != payments.StatusSuccessful {
		return errors.New("payment has not been successfully verified")
	}
	attempt, err := s.repo.FindAttemptByReference(ctx, institutionID, reference)
	if err != nil {
		return errors.New("payment reference was not initialized by this institution")
	}
	if attempt.Reference != reference {
		return errors.New("verified payment reference does not match")
	}
	if transaction.AmountMinor != attempt.AmountMinor ||
		!strings.EqualFold(transaction.Currency, attempt.Currency) {
		return errors.New("verified payment amount or currency does not match")
	}
	if s.finance == nil {
		return errors.New("finance repository is not configured")
	}
	exists, err := s.finance.CheckPaymentExists(ctx, reference)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	paidAt := transaction.PaidAt
	if paidAt.IsZero() {
		paidAt = time.Now()
	}
	if err := s.finance.RecordPayment(ctx, &models.FeePayment{
		InstitutionID:    institutionID,
		StudentID:        attempt.StudentID,
		GatewayReference: transaction.Reference,
		AmountPaid:       float64(transaction.AmountMinor) / 100,
		FeeType:          attempt.FeeType,
		Session:          attempt.Session,
		Status:           "successful",
		PaidAt:           paidAt,
	}); err != nil {
		return err
	}
	return s.repo.UpdateAttemptStatus(
		ctx,
		institutionID,
		reference,
		string(payments.StatusSuccessful),
		transaction.ProviderTransactionID,
	)
}

func (s *PaymentGatewayService) ProcessWebhook(
	ctx context.Context,
	institutionID int64,
	request payments.WebhookRequest,
) error {
	provider, credentials, err := s.loadProvider(institutionID)
	if err != nil {
		return err
	}
	event, err := provider.ProcessWebhook(ctx, credentials, request)
	if err != nil {
		return err
	}
	inserted, err := s.repo.InsertWebhook(
		ctx,
		institutionID,
		provider.ID(),
		event.ID,
		event.Reference,
		string(event.Status),
		request.Body,
	)
	if err != nil {
		return err
	}
	if !inserted {
		return nil
	}
	if event.Status == payments.StatusSuccessful {
		if err := s.Verify(ctx, institutionID, event.Reference); err != nil {
			return err
		}
	} else {
		if err := s.repo.UpdateAttemptStatus(
			ctx,
			institutionID,
			event.Reference,
			string(event.Status),
			"",
		); err != nil {
			return err
		}
	}
	return s.repo.MarkWebhookProcessed(ctx, institutionID, provider.ID(), event.ID)
}

func (s *PaymentGatewayService) Refund(
	ctx context.Context,
	institutionID int64,
	reference string,
	amountMinor int64,
	idempotencyKey string,
) error {
	provider, credentials, err := s.loadProvider(institutionID)
	if err != nil {
		return err
	}
	if !provider.Capabilities().SupportsRefunds {
		return payments.ErrUnsupportedOperation
	}
	attempt, err := s.repo.FindAttemptByReference(ctx, institutionID, reference)
	if err != nil {
		return errors.New("payment reference was not found")
	}
	if attempt.Status != string(payments.StatusSuccessful) {
		return errors.New("only successful payments can be refunded")
	}
	if amountMinor > attempt.AmountMinor || amountMinor < 0 {
		return errors.New("refund amount is invalid")
	}
	if strings.TrimSpace(idempotencyKey) == "" {
		return errors.New("refund idempotency key is required")
	}
	refund, err := provider.RefundPayment(ctx, credentials, payments.RefundRequest{
		Reference:             reference,
		ProviderTransactionID: attempt.ProviderTransactionID,
		AmountMinor:           amountMinor,
		IdempotencyKey:        idempotencyKey,
	})
	if err != nil {
		return err
	}
	return s.repo.UpdateAttemptStatus(
		ctx,
		institutionID,
		reference,
		string(refund.Status),
		attempt.ProviderTransactionID,
	)
}

func (s *PaymentGatewayService) loadProvider(institutionID int64) (payments.Provider, payments.Credentials, error) {
	if s.registry == nil || s.repo == nil || s.cipher == nil {
		return nil, nil, errors.New("payment gateway service is not configured")
	}
	config, encrypted, err := s.repo.GetConfig(institutionID)
	if err != nil {
		return nil, nil, fmt.Errorf("institution payment provider is not configured")
	}
	if !config.Enabled {
		return nil, nil, errors.New("institution payment provider is disabled")
	}
	provider, ok := s.registry.Provider(config.ProviderID)
	if !ok {
		return nil, nil, errors.New("institution payment provider is unavailable")
	}
	encoded, err := s.cipher.Decrypt(encrypted)
	if err != nil {
		return nil, nil, err
	}
	var credentials payments.Credentials
	if err := json.Unmarshal(encoded, &credentials); err != nil {
		return nil, nil, errors.New("institution payment credentials are invalid")
	}
	return provider, credentials, nil
}
