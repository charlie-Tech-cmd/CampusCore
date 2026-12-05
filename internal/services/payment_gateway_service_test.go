package services

import (
	"context"
	"regexp"
	"testing"
	"time"

	"campuscore/internal/models"
	"campuscore/internal/repository"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func paymentAttemptRows() *sqlmock.Rows {
	now := time.Now()
	return sqlmock.NewRows([]string{
		"id", "institution_id", "provider_id", "invoice_number", "student_id",
		"reference", "idempotency_key", "amount_minor", "currency", "fee_type",
		"session", "status", "checkout_url", "provider_transaction_id",
		"created_at", "updated_at",
	}).AddRow(
		1, int64(1), "paystack", "INV-001", "STU001",
		"PAY-001", "idem-001", int64(10000), "NGN", "tuition",
		"2025/2026", "pending", "https://checkout.example.test", nil,
		now, now,
	)
}

func expectPaymentAttemptByIdempotency(mock sqlmock.Sqlmock) {
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id, institution_id, provider_id, invoice_number, student_id,")+`[\s\S]+WHERE institution_id = \$1 AND idempotency_key = \$2`).
		WithArgs(int64(1), "idem-001").
		WillReturnRows(paymentAttemptRows())
}

func TestPaymentGatewayInitializeReturnsMatchingIdempotentAttempt(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	expectPaymentAttemptByIdempotency(mock)

	service := NewPaymentGatewayService(
		nil,
		repository.NewPostgresPaymentGatewayRepository(db),
		nil,
		nil,
	)
	result, err := service.Initialize(
		context.Background(),
		1,
		"STU001",
		"INV-001",
		"tuition",
		"2025/2026",
		"NGN",
		"idem-001",
		"student@example.test",
		"",
		10000,
	)
	if err != nil {
		t.Fatalf("Initialize() error = %v", err)
	}
	if result.Reference != "PAY-001" || result.Status != "pending" {
		t.Fatalf("unexpected idempotent result: %+v", result)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestPaymentGatewayInitializeRejectsIdempotencyKeyOwnedByAnotherStudent(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	expectPaymentAttemptByIdempotency(mock)

	service := NewPaymentGatewayService(
		nil,
		repository.NewPostgresPaymentGatewayRepository(db),
		nil,
		nil,
	)
	_, err = service.Initialize(
		context.Background(),
		1,
		"STU002",
		"INV-001",
		"tuition",
		"2025/2026",
		"NGN",
		"idem-001",
		"other@example.test",
		"",
		10000,
	)
	if err == nil {
		t.Fatal("expected idempotency-key reuse for another student to be rejected")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestPaymentGatewayInitializeRejectsIdempotencyKeyReusedForDifferentPayment(t *testing.T) {
	tests := []struct {
		name        string
		institution int64
		studentID   string
		amount      int64
		wantErr     bool
	}{
		{name: "another student", institution: 1, studentID: "STU002", amount: 10000, wantErr: true},
		{name: "another institution", institution: 2, studentID: "STU001", amount: 10000, wantErr: true},
		{name: "different amount", institution: 1, studentID: "STU001", amount: 20000, wantErr: true},
		{name: "same payment", institution: 1, studentID: "STU001", amount: 10000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			attempt := &models.PaymentAttempt{
				InstitutionID: 1,
				StudentID:     "STU001",
				InvoiceNumber: "INV-001",
				AmountMinor:   10000,
				Currency:      "NGN",
				FeeType:       "tuition",
				Session:       "2025/2026",
			}
			err := validateExistingPaymentAttempt(
				attempt,
				tt.institution,
				tt.studentID,
				"INV-001",
				tt.amount,
				"NGN",
				"tuition",
				"2025/2026",
			)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateExistingPaymentAttempt() error = %v, wantErr %t", err, tt.wantErr)
			}
		})
	}
}
