package models

import (
	"errors"
	"time"
)

var (
	ErrInvalidAdmission                = errors.New("invalid admission application")
	ErrAdmissionReferencesInvalid      = errors.New("admission references are invalid for this institution")
	ErrAdmissionAlreadyExists          = errors.New("an application already exists for this applicant and session")
	ErrAdmissionNotFound               = errors.New("admission application not found")
	ErrAdmissionAlreadyReviewed        = errors.New("admission application is no longer pending")
	ErrAdmissionNotApproved            = errors.New("admission application must be approved before enrollment")
	ErrAdmissionStudentNotFound        = errors.New("student account was not found for the applicant email")
	ErrAdmissionPortalTokenInvalid     = errors.New("applicant access token is invalid or expired")
	ErrAdmissionOfferTokenInvalid      = errors.New("offer acceptance token is invalid or expired")
	ErrAdmissionActivationTokenInvalid = errors.New("account activation token is invalid or expired")
	ErrAdmissionActivationNotPending   = errors.New("student account is not awaiting activation")
	ErrAdmissionAccountConflict        = errors.New("applicant email is already used by a non-student account")
	ErrAdmissionOfferNotReady          = errors.New("application documents must be verified before an offer can be issued")
	ErrAdmissionDocumentNotFound       = errors.New("admission document not found")
)

// AdmissionStatus represents an application's current review state.
type AdmissionStatus string

const (
	AdmissionPending     AdmissionStatus = "pending"
	AdmissionApproved    AdmissionStatus = "approved"
	AdmissionRejected    AdmissionStatus = "rejected"
	AdmissionOffered     AdmissionStatus = "offered"
	AdmissionAccepted    AdmissionStatus = "accepted"
	AdmissionEnrolled    AdmissionStatus = "enrolled"
	AdmissionDeferred    AdmissionStatus = "deferred"
	AdmissionTransferred AdmissionStatus = "transferred"
	AdmissionWithdrawn   AdmissionStatus = "withdrawn"
	AdmissionGraduated   AdmissionStatus = "graduated"
)

// AdmissionApplication represents a student's admission application.
type AdmissionApplication struct {
	ID                    int             `json:"id"`
	InstitutionID         int64           `json:"-"`
	ApplicationNo         string          `json:"application_no"`
	ApplicantName         string          `json:"applicant_name"`
	FirstName             string          `json:"first_name"`
	Surname               string          `json:"surname"`
	MiddleName            string          `json:"middle_name,omitempty"`
	Email                 string          `json:"email"`
	Phone                 string          `json:"phone"`
	FacultyID             int             `json:"faculty_id"`
	DepartmentID          int             `json:"department_id"`
	Programme             string          `json:"programme"`
	EntryLevel            int             `json:"entry_level"`
	Session               string          `json:"session"`
	Status                AdmissionStatus `json:"status"`
	AdmissionDate         *time.Time      `json:"admission_date,omitempty"`
	OfferExpiresAt        *time.Time      `json:"offer_expires_at,omitempty"`
	AcceptancePaid        bool            `json:"acceptance_paid"`
	CreatedAt             time.Time       `json:"created_at"`
	UpdatedAt             time.Time       `json:"updated_at"`
	OfferLetterGenerated  bool            `json:"offer_letter_generated"`
	AcceptanceFeeAmount   float64         `json:"acceptance_fee_amount"`
	AcceptancePaidAt      *time.Time      `json:"acceptance_paid_at,omitempty"`
	StudentID             string          `json:"student_id,omitempty"`
	PortalAccessToken     string          `json:"-"`
	PortalAccessTokenHash string          `json:"-"`
	PortalTokenExpiresAt  time.Time       `json:"-"`
}

type AdmissionDocument struct {
	ID                 int64      `json:"id"`
	InstitutionID      int64      `json:"-"`
	ApplicationNo      string     `json:"application_no"`
	DocumentType       string     `json:"document_type"`
	FileName           string     `json:"file_name"`
	MediaType          string     `json:"media_type"`
	FileSize           int64      `json:"file_size"`
	SHA256             string     `json:"sha256"`
	VerificationStatus string     `json:"verification_status"`
	ReviewedBy         string     `json:"reviewed_by,omitempty"`
	ReviewNote         string     `json:"review_note,omitempty"`
	ReviewedAt         *time.Time `json:"reviewed_at,omitempty"`
	UploadedAt         time.Time  `json:"uploaded_at"`
	Contents           []byte     `json:"-"`
}

// AdmissionRepository defines institution-scoped admission operations.
type AdmissionRepository interface {
	SubmitApplication(*AdmissionApplication) error
	FindByApplicationNo(institutionID int64, applicationNo string) (*AdmissionApplication, error)
	ListApplications(institutionID int64, limit, offset int) ([]AdmissionApplication, error)
	ApproveApplication(institutionID int64, applicationNo, actorID, note string) error
	RejectApplication(institutionID int64, applicationNo, actorID, note string) error
	EnrollApplication(institutionID int64, applicationNo, actorID, studentID, note string) error
	UploadDocument(institutionID int64, portalTokenHash string, document *AdmissionDocument) error
	ListDocuments(institutionID int64, applicationNo string) ([]AdmissionDocument, error)
	ReviewDocument(institutionID int64, documentID int64, actorID, status, note string) error
	GetDocument(institutionID int64, documentID int64) (*AdmissionDocument, error)
	IssueOffer(institutionID int64, applicationNo, actorID, note, tokenHash string, expiresAt time.Time) error
	IssueActivation(institutionID int64, applicationNo, actorID, note, tokenHash string, expiresAt time.Time) (email string, err error)
	AcceptOffer(institutionID int64, tokenHash string, student *User, activationTokenHash string, activationExpires time.Time) (email string, needsActivation bool, err error)
	ActivateStudent(institutionID int64, tokenHash, passwordHash string) error
}
