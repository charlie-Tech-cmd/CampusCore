package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"campuscore/internal/auth"
	"campuscore/internal/models"
	"campuscore/internal/notification"
)

const (
	DefaultAdmissionPageSize = 50
	MaxAdmissionPageSize     = 200
	MaxAdmissionDocumentSize = 5 << 20
)

type AdmissionOptions struct {
	EmailSender     notification.EmailSender
	EmailQueue      notification.EmailQueue
	MaxEmailRetries int
	PublicBaseURL   string
}

type AdmissionService struct {
	repo          models.AdmissionRepository
	emailSender   notification.EmailSender
	emailQueue    notification.EmailQueue
	emailAttempts int
	publicBaseURL string
}

func NewAdmissionService(repo models.AdmissionRepository, options ...AdmissionOptions) *AdmissionService {
	service := &AdmissionService{repo: repo, emailAttempts: 4}
	if len(options) > 0 {
		service.emailSender = options[0].EmailSender
		service.emailQueue = options[0].EmailQueue
		if options[0].MaxEmailRetries > 0 {
			service.emailAttempts = options[0].MaxEmailRetries + 1
		}
		service.publicBaseURL = strings.TrimRight(options[0].PublicBaseURL, "/")
	}
	return service
}

func (s *AdmissionService) sendEmail(ctx context.Context, institutionID int64, to, subject, body string) error {
	if s.emailQueue != nil {
		return s.emailQueue.EnqueueEmail(institutionID, to, subject, body, s.emailAttempts)
	}
	if s.emailSender == nil {
		return errors.New("email delivery is unavailable")
	}
	return s.emailSender.Send(ctx, to, subject, body)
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
	application.FirstName = strings.TrimSpace(application.FirstName)
	application.Surname = strings.TrimSpace(application.Surname)
	application.MiddleName = strings.TrimSpace(application.MiddleName)
	application.Email = strings.ToLower(strings.TrimSpace(application.Email))
	application.Phone = strings.TrimSpace(application.Phone)
	application.Programme = strings.TrimSpace(application.Programme)
	application.Session = strings.TrimSpace(application.Session)
	if application.FirstName == "" || application.Surname == "" {
		parts := strings.Fields(application.ApplicantName)
		if len(parts) >= 2 {
			if application.FirstName == "" {
				application.FirstName = parts[0]
			}
			if application.Surname == "" {
				application.Surname = strings.Join(parts[1:], " ")
			}
		}
	}
	if application.ApplicantName == "" {
		application.ApplicantName = strings.Join(
			strings.Fields(application.FirstName+" "+application.MiddleName+" "+application.Surname),
			" ",
		)
	}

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
	case application.EntryLevel < 100:
		return fmt.Errorf("%w: entry level must be at least 100", models.ErrInvalidAdmission)
	case application.FirstName == "" || application.Surname == "":
		return fmt.Errorf("%w: first name and surname are required", models.ErrInvalidAdmission)
	}
	if utf8.RuneCountInString(application.ApplicantName) > 150 ||
		utf8.RuneCountInString(application.FirstName) > 50 ||
		utf8.RuneCountInString(application.Surname) > 50 ||
		utf8.RuneCountInString(application.MiddleName) > 50 ||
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
	application.PortalAccessToken, err = newAdmissionToken()
	if err != nil {
		return fmt.Errorf("generate applicant access token: %w", err)
	}
	application.PortalAccessTokenHash = admissionTokenHash(application.PortalAccessToken)
	application.PortalTokenExpiresAt = time.Now().Add(30 * 24 * time.Hour)
	return s.repo.SubmitApplication(application)
}

func (s *AdmissionService) UploadDocument(
	institutionID int64,
	portalToken string,
	document *models.AdmissionDocument,
) error {
	if institutionID <= 0 || strings.TrimSpace(portalToken) == "" || document == nil {
		return fmt.Errorf("%w: institution, access token, and document are required", models.ErrInvalidAdmission)
	}
	if document.ApplicationNo == "" || document.DocumentType == "" ||
		document.FileName == "" || document.FileSize <= 0 ||
		document.FileSize > MaxAdmissionDocumentSize {
		return fmt.Errorf("%w: document metadata or size is invalid", models.ErrInvalidAdmission)
	}
	switch document.MediaType {
	case "application/pdf", "image/jpeg", "image/png":
	default:
		return fmt.Errorf("%w: only PDF, JPEG, and PNG documents are accepted", models.ErrInvalidAdmission)
	}
	if int64(len(document.Contents)) != document.FileSize {
		return fmt.Errorf("%w: document content length does not match metadata", models.ErrInvalidAdmission)
	}
	digest := sha256.Sum256(document.Contents)
	document.SHA256 = hex.EncodeToString(digest[:])
	document.InstitutionID = institutionID
	return s.repo.UploadDocument(institutionID, admissionTokenHash(portalToken), document)
}

func (s *AdmissionService) ListDocuments(institutionID int64, applicationNo string) ([]models.AdmissionDocument, error) {
	if institutionID <= 0 || strings.TrimSpace(applicationNo) == "" {
		return nil, fmt.Errorf("%w: institution and application number are required", models.ErrInvalidAdmission)
	}
	return s.repo.ListDocuments(institutionID, strings.TrimSpace(applicationNo))
}

func (s *AdmissionService) GetDocument(institutionID, documentID int64) (*models.AdmissionDocument, error) {
	if institutionID <= 0 || documentID <= 0 {
		return nil, fmt.Errorf("%w: institution and document ID are required", models.ErrInvalidAdmission)
	}
	return s.repo.GetDocument(institutionID, documentID)
}

func (s *AdmissionService) ReviewDocument(
	institutionID, documentID int64,
	actorID, status, note string,
) error {
	if institutionID <= 0 || documentID <= 0 || strings.TrimSpace(actorID) == "" {
		return fmt.Errorf("%w: institution, document, and reviewer are required", models.ErrInvalidAdmission)
	}
	if status != "verified" && status != "rejected" {
		return fmt.Errorf("%w: document decision must be verified or rejected", models.ErrInvalidAdmission)
	}
	return s.repo.ReviewDocument(institutionID, documentID, strings.TrimSpace(actorID), status, strings.TrimSpace(note))
}

func (s *AdmissionService) IssueOffer(
	ctx context.Context,
	institutionID int64,
	applicationNo, actorID, note string,
) error {
	if (s.emailSender == nil && s.emailQueue == nil) || s.publicBaseURL == "" {
		return fmt.Errorf("offer delivery is unavailable: SMTP and PUBLIC_BASE_URL must be configured")
	}
	if strings.TrimSpace(actorID) == "" {
		return fmt.Errorf("%w: reviewing user is required", models.ErrInvalidAdmission)
	}
	application, err := s.GetApplication(institutionID, applicationNo)
	if err != nil {
		return err
	}
	token, err := newAdmissionToken()
	if err != nil {
		return fmt.Errorf("generate offer token: %w", err)
	}
	expiresAt := time.Now().Add(14 * 24 * time.Hour)
	if err := s.repo.IssueOffer(
		institutionID,
		application.ApplicationNo,
		actorID,
		note,
		admissionTokenHash(token),
		expiresAt,
	); err != nil {
		return err
	}
	link := s.publicBaseURL + "/admission/offer/accept?token=" + url.QueryEscape(token)
	return s.sendEmail(
		ctx,
		institutionID,
		application.Email,
		"CampusCore admission offer",
		fmt.Sprintf("Your admission offer is ready. Accept it using this secure link before %s:\n%s", expiresAt.Format(time.RFC1123), link),
	)
}

func (s *AdmissionService) ResendActivation(
	ctx context.Context,
	institutionID int64,
	applicationNo, actorID, note string,
) error {
	if (s.emailSender == nil && s.emailQueue == nil) || s.publicBaseURL == "" {
		return errors.New("account activation email is unavailable: SMTP and PUBLIC_BASE_URL must be configured")
	}
	if strings.TrimSpace(actorID) == "" || strings.TrimSpace(applicationNo) == "" {
		return fmt.Errorf("%w: application and reviewing user are required", models.ErrInvalidAdmission)
	}
	token, err := newAdmissionToken()
	if err != nil {
		return fmt.Errorf("generate replacement activation token: %w", err)
	}
	expiresAt := time.Now().Add(24 * time.Hour)
	email, err := s.repo.IssueActivation(
		institutionID,
		strings.TrimSpace(applicationNo),
		strings.TrimSpace(actorID),
		strings.TrimSpace(note),
		admissionTokenHash(token),
		expiresAt,
	)
	if err != nil {
		return err
	}
	link := s.publicBaseURL + "/admission/account/activate?token=" + url.QueryEscape(token)
	return s.sendEmail(
		ctx,
		institutionID,
		email,
		"Activate your CampusCore student account",
		fmt.Sprintf("Set your account password using this one-time link within 24 hours:\n%s", link),
	)
}

func (s *AdmissionService) AcceptOffer(ctx context.Context, institutionID int64, token string) (models.AdmissionStatus, error) {
	if institutionID <= 0 || strings.TrimSpace(token) == "" {
		return "", fmt.Errorf("%w: institution and offer token are required", models.ErrInvalidAdmission)
	}
	if (s.emailSender == nil && s.emailQueue == nil) || s.publicBaseURL == "" {
		return "", errors.New("account activation email is unavailable: SMTP and PUBLIC_BASE_URL must be configured")
	}
	idBytes := make([]byte, 12)
	if _, err := rand.Read(idBytes); err != nil {
		return "", fmt.Errorf("generate student ID: %w", err)
	}
	placeholderPassword, err := newAdmissionToken()
	if err != nil {
		return "", fmt.Errorf("generate initial credential: %w", err)
	}
	passwordHash, err := auth.HashPassword(placeholderPassword)
	if err != nil {
		return "", fmt.Errorf("secure initial credential: %w", err)
	}
	activationToken, err := newAdmissionToken()
	if err != nil {
		return "", fmt.Errorf("generate activation token: %w", err)
	}
	student := &models.User{
		ID:            "STU-" + strings.ToUpper(hex.EncodeToString(idBytes)),
		InstitutionID: institutionID,
		PasswordHash:  passwordHash,
		Role:          models.RoleStudent,
	}
	activationExpiry := time.Now().Add(24 * time.Hour)
	email, needsActivation, err := s.repo.AcceptOffer(
		institutionID,
		admissionTokenHash(token),
		student,
		admissionTokenHash(activationToken),
		activationExpiry,
	)
	if err != nil {
		return "", err
	}
	if !needsActivation {
		return models.AdmissionEnrolled, nil
	}
	link := s.publicBaseURL + "/admission/account/activate?token=" + url.QueryEscape(activationToken)
	if err := s.sendEmail(
		ctx,
		institutionID,
		email,
		"Activate your CampusCore student account",
		fmt.Sprintf("Set your account password using this one-time link within 24 hours:\n%s", link),
	); err != nil {
		return models.AdmissionAccepted, err
	}
	return models.AdmissionAccepted, nil
}

func (s *AdmissionService) ActivateStudent(
	institutionID int64,
	token, password string,
) error {
	if institutionID <= 0 || strings.TrimSpace(token) == "" {
		return fmt.Errorf("%w: institution and activation token are required", models.ErrInvalidAdmission)
	}
	if len(password) < 12 {
		return fmt.Errorf("%w: password must be at least 12 characters", models.ErrInvalidAdmission)
	}
	passwordHash, err := auth.HashPassword(password)
	if err != nil {
		return fmt.Errorf("secure student password: %w", err)
	}
	return s.repo.ActivateStudent(institutionID, admissionTokenHash(token), passwordHash)
}

func newAdmissionToken() (string, error) {
	randomBytes := make([]byte, 32)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(randomBytes), nil
}

func admissionTokenHash(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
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
