package api

import (
	"context"

	"campuscore/internal/models"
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
