package services

import (
	"context"
	"errors"
	"testing"

	"campuscore/internal/models"
	"campuscore/internal/tenant"
)

func paymentTestContext() context.Context {
	return tenant.WithInstitutionID(context.Background(), 1)
}

type paymentVerifierStub struct {
	payment       *models.FeePayment
	err           error
	referenceSeen string
}

func (s *paymentVerifierStub) VerifyPayment(
	_ context.Context,
	reference string,
) (*models.FeePayment, error) {
	s.referenceSeen = reference
	return s.payment, s.err
}

func TestProcessPayment_FailsClosedWithoutVerifier(t *testing.T) {
	service := NewPaymentService(&mockFinancialRepository{}, nil, nil)

	err := service.ProcessPayment(paymentTestContext(), "PAY123")
	if !errors.Is(err, ErrPaymentVerifierUnavailable) {
		t.Fatalf("expected verifier unavailable error, got %v", err)
	}
}

func TestProcessPayment_RecordsProviderVerifiedDetails(t *testing.T) {
	verified := &models.FeePayment{
		StudentID:        " STU001 ",
		GatewayReference: " PAY123 ",
		AmountPaid:       50000,
		FeeType:          " SCHOOL_FEES ",
		Session:          " 2025/2026 ",
		Status:           " SUCCESSFUL ",
	}
	verifier := &paymentVerifierStub{payment: verified}
	var recorded *models.FeePayment
	repo := &mockFinancialRepository{
		checkPaymentExistsFn: func(_ context.Context, reference string) (bool, error) {
			if reference != "PAY123" {
				t.Fatalf("expected normalized reference PAY123, got %q", reference)
			}
			return false, nil
		},
		recordPaymentFn: func(_ context.Context, payment *models.FeePayment) error {
			recorded = payment
			return nil
		},
	}
	service := NewPaymentService(repo, nil, verifier)

	if err := service.ProcessPayment(paymentTestContext(), " PAY123 "); err != nil {
		t.Fatalf("ProcessPayment() error = %v", err)
	}
	if verifier.referenceSeen != "PAY123" {
		t.Fatalf("verifier received reference %q", verifier.referenceSeen)
	}
	if recorded == nil {
		t.Fatal("expected verified payment to be recorded")
	}
	if recorded.StudentID != "STU001" ||
		recorded.GatewayReference != "PAY123" ||
		recorded.AmountPaid != 50000 ||
		recorded.FeeType != "school_fees" ||
		recorded.Session != "2025/2026" ||
		recorded.Status != "successful" {
		t.Fatalf("recorded payment does not match normalized provider details: %+v", recorded)
	}
}

func TestProcessPayment_RejectsUnsuccessfulProviderPayment(t *testing.T) {
	repo := &mockFinancialRepository{}
	verifier := &paymentVerifierStub{
		payment: &models.FeePayment{
			StudentID:        "STU001",
			GatewayReference: "PAY123",
			AmountPaid:       50000,
			FeeType:          "school_fees",
			Session:          "2025/2026",
			Status:           "pending",
		},
	}
	service := NewPaymentService(repo, nil, verifier)

	if err := service.ProcessPayment(paymentTestContext(), "PAY123"); err == nil {
		t.Fatal("expected unsuccessful provider payment to be rejected")
	}
}

func TestProcessPayment_RejectsProviderReferenceMismatch(t *testing.T) {
	repo := &mockFinancialRepository{}
	verifier := &paymentVerifierStub{
		payment: &models.FeePayment{
			StudentID:        "STU001",
			GatewayReference: "OTHER",
			AmountPaid:       50000,
			FeeType:          "school_fees",
			Session:          "2025/2026",
			Status:           "successful",
		},
	}
	service := NewPaymentService(repo, nil, verifier)

	if err := service.ProcessPayment(paymentTestContext(), "PAY123"); err == nil {
		t.Fatal("expected mismatched provider reference to be rejected")
	}
}

func TestProcessPayment_RejectsIncompleteProviderDetails(t *testing.T) {
	recordCalled := false
	repo := &mockFinancialRepository{
		recordPaymentFn: func(context.Context, *models.FeePayment) error {
			recordCalled = true
			return nil
		},
	}
	verifier := &paymentVerifierStub{
		payment: &models.FeePayment{
			GatewayReference: "PAY123",
			AmountPaid:       50000,
			FeeType:          "school_fees",
			Session:          "2025/2026",
			Status:           "successful",
		},
	}
	service := NewPaymentService(repo, nil, verifier)

	if err := service.ProcessPayment(paymentTestContext(), "PAY123"); err == nil {
		t.Fatal("expected incomplete provider details to be rejected")
	}
	if recordCalled {
		t.Fatal("incomplete provider details must not be recorded")
	}
}

func TestProcessPayment_RejectsDuplicateBeforeProviderCall(t *testing.T) {
	repo := &mockFinancialRepository{
		checkPaymentExistsFn: func(context.Context, string) (bool, error) {
			return true, nil
		},
	}
	verifier := &paymentVerifierStub{}
	service := NewPaymentService(repo, nil, verifier)

	if err := service.ProcessPayment(paymentTestContext(), "PAY123"); err == nil {
		t.Fatal("expected duplicate reference to be rejected")
	}
	if verifier.referenceSeen != "" {
		t.Fatal("duplicate reference must not be sent to provider")
	}
}

func TestProcessPayment_PropagatesProviderError(t *testing.T) {
	providerErr := errors.New("provider unavailable")
	service := NewPaymentService(
		&mockFinancialRepository{},
		nil,
		&paymentVerifierStub{err: providerErr},
	)

	err := service.ProcessPayment(paymentTestContext(), "PAY123")
	if !errors.Is(err, providerErr) {
		t.Fatalf("expected provider error %v, got %v", providerErr, err)
	}
}
