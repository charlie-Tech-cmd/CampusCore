package models

import (
	"errors"
	"time"
)

var (
	ErrInvalidAdmission           = errors.New("invalid admission application")
	ErrAdmissionReferencesInvalid = errors.New("admission references are invalid for this institution")
	ErrAdmissionAlreadyExists     = errors.New("an application already exists for this applicant and session")
	ErrAdmissionNotFound          = errors.New("admission application not found")
	ErrAdmissionAlreadyReviewed   = errors.New("admission application is no longer pending")
	ErrAdmissionNotApproved       = errors.New("admission application must be approved before enrollment")
	ErrAdmissionStudentNotFound   = errors.New("student account was not found for the applicant email")
)

// AdmissionStatus represents an application's current review state.
type AdmissionStatus string

const (
	AdmissionPending  AdmissionStatus = "pending"
	AdmissionApproved AdmissionStatus = "approved"
	AdmissionRejected AdmissionStatus = "rejected"
	AdmissionEnrolled AdmissionStatus = "enrolled"
)

// AdmissionApplication represents a student's admission application.
type AdmissionApplication struct {
	ID                   int             `json:"id"`
	InstitutionID        int64           `json:"-"`
	ApplicationNo        string          `json:"application_no"`
	ApplicantName        string          `json:"applicant_name"`
	Email                string          `json:"email"`
	Phone                string          `json:"phone"`
	FacultyID            int             `json:"faculty_id"`
	DepartmentID         int             `json:"department_id"`
	Programme            string          `json:"programme"`
	Session              string          `json:"session"`
	Status               AdmissionStatus `json:"status"`
	AdmissionDate        *time.Time      `json:"admission_date,omitempty"`
	AcceptancePaid       bool            `json:"acceptance_paid"`
	CreatedAt            time.Time       `json:"created_at"`
	UpdatedAt            time.Time       `json:"updated_at"`
	OfferLetterGenerated bool            `json:"offer_letter_generated"`
	AcceptanceFeeAmount  float64         `json:"acceptance_fee_amount"`
	AcceptancePaidAt     *time.Time      `json:"acceptance_paid_at,omitempty"`
	StudentID            string          `json:"student_id,omitempty"`
}

// AdmissionRepository defines institution-scoped admission operations.
type AdmissionRepository interface {
	SubmitApplication(*AdmissionApplication) error
	FindByApplicationNo(institutionID int64, applicationNo string) (*AdmissionApplication, error)
	ListApplications(institutionID int64, limit, offset int) ([]AdmissionApplication, error)
	ApproveApplication(institutionID int64, applicationNo, actorID, note string) error
	RejectApplication(institutionID int64, applicationNo, actorID, note string) error
	EnrollApplication(institutionID int64, applicationNo, actorID, studentID, note string) error
}
