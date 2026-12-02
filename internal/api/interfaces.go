package api

import (
	"context"

	"campuscore/internal/models"
	"campuscore/internal/payments"
	"campuscore/internal/services"
)

type AcademicService interface {
	RegisterCourse(
		institutionID int64,
		studentID string,
		courseCode string,
		session string,
		semester string,
	) error

	GetStudentProfile(institutionID int64, studentID string) (*models.User, error)

	UpdateStudentProfile(profile *models.User) error
}

type TicketService interface {
	SubmitHelpdeskTicket(
		ctx context.Context,
		ticket *models.SupportTicket,
	) error
}

type PaymentService interface {
	ProcessPayment(
		ctx context.Context,
		reference string,
	) error
}

type PaymentGatewayService interface {
	Providers() []payments.ProviderInfo
	GetStatus(institutionID int64) (*services.PaymentConfigStatus, error)
	SaveConfig(institutionID int64, actorID string, request services.PaymentConfigRequest) (*services.PaymentConfigStatus, error)
	TestConnection(institutionID int64) error
	Initialize(
		ctx context.Context,
		institutionID int64,
		studentID, invoiceNumber, feeType, session, currency, idempotencyKey, email, callbackURL string,
		amountMinor int64,
	) (*services.PaymentInitialization, error)
	ProcessWebhook(ctx context.Context, institutionID int64, request payments.WebhookRequest) error
	Refund(ctx context.Context, institutionID int64, reference string, amountMinor int64, idempotencyKey string) error
}

type GovernanceEngine interface {
	ProcessApprovalAdvance(
		institutionID int64,
		courseCode string,
		role models.UserRole,
		staffID string,
	) error

	ProcessApprovalRejection(
		institutionID int64,
		courseCode string,
		role models.UserRole,
		staffID string,
		remarks string,
	) error
}
