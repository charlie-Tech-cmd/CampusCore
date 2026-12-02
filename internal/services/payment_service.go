package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"campuscore/internal/models"
	"campuscore/internal/tenant"
)

var ErrPaymentVerifierUnavailable = errors.New("payment verification is not configured")

// PaymentVerifier retrieves authoritative payment details from the configured provider.
type PaymentVerifier interface {
	VerifyPayment(ctx context.Context, gatewayRef string) (*models.FeePayment, error)
}

// PaymentService handles payment operations.
type PaymentService struct {
	repo         models.FinancialRepository
	notification *NotificationService
	verifier     PaymentVerifier
}

// NewPaymentService creates a PaymentService.
func NewPaymentService(
	repo models.FinancialRepository,
	notification *NotificationService,
	verifier PaymentVerifier,
) *PaymentService {

	return &PaymentService{
		repo:         repo,
		notification: notification,
		verifier:     verifier,
	}
}

// ProcessPayment verifies a provider reference and records only provider-confirmed details.
func (s *PaymentService) ProcessPayment(
	ctx context.Context,
	gatewayRef string,
) error {
	gatewayRef = strings.TrimSpace(gatewayRef)
	if gatewayRef == "" {
		return errors.New("payment reference is required")
	}
	if s.verifier == nil {
		return ErrPaymentVerifierUnavailable
	}
	institutionID, ok := tenant.InstitutionID(ctx)
	if !ok {
		return errors.New("institution context is required")
	}

	exists, err := s.repo.CheckPaymentExists(ctx, gatewayRef)
	if err != nil {
		return fmt.Errorf("failed to verify payment: %w", err)
	}

	if exists {
		return fmt.Errorf("payment reference %q already exists", gatewayRef)
	}

	payment, err := s.verifier.VerifyPayment(ctx, gatewayRef)
	if err != nil {
		return fmt.Errorf("failed to verify payment with provider: %w", err)
	}
	if payment == nil {
		return errors.New("payment provider returned no payment")
	}

	payment = &models.FeePayment{
		InstitutionID:    institutionID,
		StudentID:        strings.TrimSpace(payment.StudentID),
		GatewayReference: strings.TrimSpace(payment.GatewayReference),
		AmountPaid:       payment.AmountPaid,
		FeeType:          strings.TrimSpace(strings.ToLower(payment.FeeType)),
		Session:          strings.TrimSpace(payment.Session),
		Status:           strings.TrimSpace(strings.ToLower(payment.Status)),
		PaidAt:           payment.PaidAt,
	}
	if payment.GatewayReference != gatewayRef {
		return errors.New("payment provider returned a different reference")
	}
	if payment.Status != "successful" {
		return errors.New("payment has not been successfully verified")
	}
	if payment.StudentID == "" || payment.AmountPaid <= 0 ||
		payment.FeeType == "" || payment.Session == "" {
		return errors.New("payment provider returned incomplete payment details")
	}

	if err := s.repo.RecordPayment(ctx, payment); err != nil {
		return fmt.Errorf("failed to save payment: %w", err)
	}

	if s.notification != nil {
		if err := s.notification.NotifyPayment(
			institutionID,
			payment.StudentID,
			payment.AmountPaid,
		); err != nil {
			// Don't fail the payment because a notification failed.
			fmt.Printf("notification error: %v\n", err)
		}
	}

	return nil
}
