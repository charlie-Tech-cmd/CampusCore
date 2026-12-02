package services

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/mail"
	"strings"
	"unicode/utf8"

	"campuscore/internal/models"
)

const (
	DefaultAdmissionPageSize = 50
	MaxAdmissionPageSize     = 200
)

type AdmissionService struct {
	repo models.AdmissionRepository
}

func NewAdmissionService(repo models.AdmissionRepository) *AdmissionService {
	return &AdmissionService{repo: repo}
}

func (s *AdmissionService) SubmitApplication(
	application *models.AdmissionApplication,
) error {
	if application == nil {
		return fmt.Errorf("%w: application is required", models.ErrInvalidAdmission)
	}
	if application.InstitutionID <= 0 {
		return fmt.Errorf("%w: institution ID is required", models.ErrInvalidAdmission)
	}

	application.ApplicantName = strings.TrimSpace(application.ApplicantName)
	application.Email = strings.ToLower(strings.TrimSpace(application.Email))
	application.Phone = strings.TrimSpace(application.Phone)
	application.Programme = strings.TrimSpace(application.Programme)
	application.Session = strings.TrimSpace(application.Session)

	switch {
	case application.ApplicantName == "":
		return fmt.Errorf("%w: applicant name is required", models.ErrInvalidAdmission)
	case application.Email == "":
		return fmt.Errorf("%w: email is required", models.ErrInvalidAdmission)
	case application.Programme == "":
		return fmt.Errorf("%w: programme is required", models.ErrInvalidAdmission)
	case application.Session == "":
		return fmt.Errorf("%w: session is required", models.ErrInvalidAdmission)
	case application.FacultyID <= 0:
		return fmt.Errorf("%w: faculty is required", models.ErrInvalidAdmission)
	case application.DepartmentID <= 0:
		return fmt.Errorf("%w: department is required", models.ErrInvalidAdmission)
	}
	if utf8.RuneCountInString(application.ApplicantName) > 150 ||
		utf8.RuneCountInString(application.Phone) > 30 ||
		utf8.RuneCountInString(application.Programme) > 150 ||
		utf8.RuneCountInString(application.Session) > 20 {
		return fmt.Errorf("%w: one or more fields exceed the allowed length", models.ErrInvalidAdmission)
	}
	if len(application.Email) > 254 {
		return fmt.Errorf("%w: email address is too long", models.ErrInvalidAdmission)
	}
	parsedEmail, err := mail.ParseAddress(application.Email)
	if err != nil || parsedEmail.Address != application.Email {
		return fmt.Errorf("%w: email address is invalid", models.ErrInvalidAdmission)
	}

	applicationNo, err := newApplicationNumber()
	if err != nil {
		return fmt.Errorf("generate application number: %w", err)
	}
	application.ApplicationNo = applicationNo
	application.Status = models.AdmissionPending
	return s.repo.SubmitApplication(application)
}

func (s *AdmissionService) GetApplication(
	institutionID int64,
	applicationNo string,
) (*models.AdmissionApplication, error) {
	if institutionID <= 0 {
		return nil, fmt.Errorf("%w: institution ID is required", models.ErrInvalidAdmission)
	}
	applicationNo = strings.TrimSpace(applicationNo)
	if applicationNo == "" {
		return nil, fmt.Errorf("%w: application number is required", models.ErrInvalidAdmission)
	}
	return s.repo.FindByApplicationNo(institutionID, applicationNo)
}

func (s *AdmissionService) ListApplications(
	institutionID int64,
	limit, offset int,
) ([]models.AdmissionApplication, error) {
	if institutionID <= 0 {
		return nil, fmt.Errorf("%w: institution ID is required", models.ErrInvalidAdmission)
	}
	if limit == 0 {
		limit = DefaultAdmissionPageSize
	}
	if limit < 1 || limit > MaxAdmissionPageSize {
		return nil, fmt.Errorf("%w: limit must be between 1 and %d", models.ErrInvalidAdmission, MaxAdmissionPageSize)
	}
	if offset < 0 {
		return nil, fmt.Errorf("%w: offset cannot be negative", models.ErrInvalidAdmission)
	}
	return s.repo.ListApplications(institutionID, limit, offset)
}

func (s *AdmissionService) ApproveApplication(
	institutionID int64,
	applicationNo, actorID, note string,
) error {
	return s.reviewApplication(institutionID, applicationNo, actorID, note, true)
}

func (s *AdmissionService) RejectApplication(
	institutionID int64,
	applicationNo, actorID, note string,
) error {
	return s.reviewApplication(institutionID, applicationNo, actorID, note, false)
}

func (s *AdmissionService) EnrollApplication(
	institutionID int64,
	applicationNo, actorID, studentID, note string,
) error {
	if institutionID <= 0 {
		return fmt.Errorf("%w: institution ID is required", models.ErrInvalidAdmission)
	}
	if strings.TrimSpace(applicationNo) == "" {
		return fmt.Errorf("%w: application number is required", models.ErrInvalidAdmission)
	}
	if strings.TrimSpace(actorID) == "" {
		return fmt.Errorf("%w: reviewing user is required", models.ErrInvalidAdmission)
	}
	if strings.TrimSpace(studentID) == "" {
		return fmt.Errorf("%w: student ID is required", models.ErrInvalidAdmission)
	}
	return s.repo.EnrollApplication(
		institutionID,
		strings.TrimSpace(applicationNo),
		strings.TrimSpace(actorID),
		strings.TrimSpace(studentID),
		strings.TrimSpace(note),
	)
}

func (s *AdmissionService) reviewApplication(
	institutionID int64,
	applicationNo, actorID, note string,
	approve bool,
) error {
	if institutionID <= 0 {
		return fmt.Errorf("%w: institution ID is required", models.ErrInvalidAdmission)
	}
	if strings.TrimSpace(applicationNo) == "" {
		return fmt.Errorf("%w: application number is required", models.ErrInvalidAdmission)
	}
	if strings.TrimSpace(actorID) == "" {
		return fmt.Errorf("%w: reviewing user is required", models.ErrInvalidAdmission)
	}
	if approve {
		return s.repo.ApproveApplication(
			institutionID,
			strings.TrimSpace(applicationNo),
			strings.TrimSpace(actorID),
			strings.TrimSpace(note),
		)
	}
	return s.repo.RejectApplication(
		institutionID,
		strings.TrimSpace(applicationNo),
		strings.TrimSpace(actorID),
		strings.TrimSpace(note),
	)
}

func newApplicationNumber() (string, error) {
	randomBytes := make([]byte, 16)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", err
	}
	return "APP-" + strings.ToUpper(hex.EncodeToString(randomBytes)), nil
}
