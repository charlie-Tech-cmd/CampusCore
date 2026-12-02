package services

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"campuscore/internal/models"
)

type admissionRepositoryStub struct {
	submitted             *models.AdmissionApplication
	listed                []models.AdmissionApplication
	approvedInstitutionID int64
	approvedArgs          []string
	rejectedInstitutionID int64
	rejectedArgs          []string
	err                   error
	acceptEmail           string
	needsActivation       bool
}

func (r *admissionRepositoryStub) SubmitApplication(application *models.AdmissionApplication) error {
	r.submitted = application
	return r.err
}

func (r *admissionRepositoryStub) FindByApplicationNo(int64, string) (*models.AdmissionApplication, error) {
	return nil, r.err
}

func (r *admissionRepositoryStub) ListApplications(int64, int, int) ([]models.AdmissionApplication, error) {
	return r.listed, r.err
}

func (r *admissionRepositoryStub) ApproveApplication(institutionID int64, applicationNo, actorID, note string) error {
	r.approvedInstitutionID = institutionID
	r.approvedArgs = []string{applicationNo, actorID, note}
	return r.err
}

func (r *admissionRepositoryStub) RejectApplication(institutionID int64, applicationNo, actorID, note string) error {
	r.rejectedInstitutionID = institutionID
	r.rejectedArgs = []string{applicationNo, actorID, note}
	return r.err
}

func (r *admissionRepositoryStub) EnrollApplication(institutionID int64, applicationNo, actorID, studentID, note string) error {
	r.rejectedInstitutionID = institutionID
	r.rejectedArgs = []string{applicationNo, actorID, studentID, note}
	return r.err
}

func (r *admissionRepositoryStub) UploadDocument(int64, string, *models.AdmissionDocument) error {
	return r.err
}

func (r *admissionRepositoryStub) ListDocuments(int64, string) ([]models.AdmissionDocument, error) {
	return nil, r.err
}

func (r *admissionRepositoryStub) ReviewDocument(int64, int64, string, string, string) error {
	return r.err
}

func (r *admissionRepositoryStub) GetDocument(int64, int64) (*models.AdmissionDocument, error) {
	return nil, r.err
}

func (r *admissionRepositoryStub) IssueOffer(int64, string, string, string, string, time.Time) error {
	return r.err
}

func (r *admissionRepositoryStub) IssueActivation(int64, string, string, string, string, time.Time) (string, error) {
	return "", r.err
}

func (r *admissionRepositoryStub) AcceptOffer(int64, string, *models.User, string, time.Time) (string, bool, error) {
	return r.acceptEmail, r.needsActivation, r.err
}

func (r *admissionRepositoryStub) ActivateStudent(int64, string, string) error {
	return r.err
}

type admissionEmailSenderStub struct {
	sent int
}

func (s *admissionEmailSenderStub) Send(context.Context, string, string, string) error {
	s.sent++
	return nil
}

func TestAdmissionServiceSubmitGeneratesNumberAndScopesApplication(t *testing.T) {
	repo := &admissionRepositoryStub{}
	service := NewAdmissionService(repo)
	application := &models.AdmissionApplication{
		InstitutionID: 1,
		ApplicantName: "  Alex Student ",
		Email:         " ALEX@EXAMPLE.EDU ",
		FacultyID:     2,
		DepartmentID:  3,
		Programme:     " Computer Science ",
		EntryLevel:    100,
		Session:       " 2026/2027 ",
	}

	if err := service.SubmitApplication(application); err != nil {
		t.Fatal(err)
	}
	if repo.submitted != application {
		t.Fatal("expected application to be submitted")
	}
	if !strings.HasPrefix(application.ApplicationNo, "APP-") || len(application.ApplicationNo) != 36 {
		t.Fatalf("unexpected generated application number %q", application.ApplicationNo)
	}
	if application.Status != models.AdmissionPending {
		t.Fatalf("expected pending status, got %q", application.Status)
	}
	if application.ApplicantName != "Alex Student" || application.Email != "alex@example.edu" {
		t.Fatalf("applicant fields were not normalized: %#v", application)
	}
}

func TestAdmissionServiceSubmitRejectsMissingInstitutionAndInvalidEmail(t *testing.T) {
	service := NewAdmissionService(&admissionRepositoryStub{})
	application := &models.AdmissionApplication{
		ApplicantName: "Alex Student",
		Email:         "alex@example.edu",
		FacultyID:     2,
		DepartmentID:  3,
		Programme:     "Computer Science",
		EntryLevel:    100,
		Session:       "2026/2027",
	}
	if err := service.SubmitApplication(application); err == nil {
		t.Fatal("expected institution validation error")
	}

	application.InstitutionID = 1
	application.Email = "not-an-email"
	if err := service.SubmitApplication(application); err == nil {
		t.Fatal("expected email validation error")
	}
}

func TestAdmissionServiceSubmitRejectsOversizedFields(t *testing.T) {
	service := NewAdmissionService(&admissionRepositoryStub{})
	application := &models.AdmissionApplication{
		InstitutionID: 1,
		ApplicantName: strings.Repeat("a", 151),
		Email:         "alex@example.edu",
		FacultyID:     2,
		DepartmentID:  3,
		Programme:     "Computer Science",
		EntryLevel:    100,
		Session:       "2026/2027",
	}
	if err := service.SubmitApplication(application); err == nil {
		t.Fatal("expected oversized applicant field to be rejected")
	}
}

func TestAdmissionServiceListBoundsAndReviewActor(t *testing.T) {
	repo := &admissionRepositoryStub{}
	service := NewAdmissionService(repo)
	if _, err := service.ListApplications(1, MaxAdmissionPageSize+1, 0); err == nil {
		t.Fatal("expected excessive page size to be rejected")
	}
	if err := service.ApproveApplication(1, " APP-1 ", " admin-1 ", " approved "); err != nil {
		t.Fatal(err)
	}
	if repo.approvedInstitutionID != 1 || len(repo.approvedArgs) != 3 ||
		repo.approvedArgs[0] != "APP-1" || repo.approvedArgs[1] != "admin-1" || repo.approvedArgs[2] != "approved" {
		t.Fatalf("unexpected approval arguments: %#v", repo.approvedArgs)
	}
	if err := service.RejectApplication(1, "APP-1", "", "reason"); err == nil {
		t.Fatal("expected empty review actor to be rejected")
	}
	if err := service.EnrollApplication(1, "APP-1", "admin-1", "STU-1", ""); err != nil {
		t.Fatal(err)
	}
	if len(repo.rejectedArgs) != 4 || repo.rejectedArgs[2] != "STU-1" {
		t.Fatalf("unexpected enrollment arguments: %#v", repo.rejectedArgs)
	}
}

func TestAdmissionServicePropagatesRepositoryError(t *testing.T) {
	want := errors.New("database unavailable")
	service := NewAdmissionService(&admissionRepositoryStub{err: want})
	err := service.SubmitApplication(&models.AdmissionApplication{
		InstitutionID: 1,
		ApplicantName: "Alex Student",
		Email:         "alex@example.edu",
		FacultyID:     2,
		DepartmentID:  3,
		Programme:     "Computer Science",
		EntryLevel:    100,
		Session:       "2026/2027",
	})
	if !errors.Is(err, want) {
		t.Fatalf("expected repository error %v, got %v", want, err)
	}
}

func TestAdmissionServiceAcceptOfferReturnsEnrollmentState(t *testing.T) {
	tests := []struct {
		name            string
		needsActivation bool
		wantStatus      models.AdmissionStatus
		wantEmailsSent  int
	}{
		{
			name:            "new inactive account",
			needsActivation: true,
			wantStatus:      models.AdmissionAccepted,
			wantEmailsSent:  1,
		},
		{
			name:            "existing active account",
			needsActivation: false,
			wantStatus:      models.AdmissionEnrolled,
			wantEmailsSent:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &admissionRepositoryStub{
				acceptEmail:     "alex@example.edu",
				needsActivation: tt.needsActivation,
			}
			sender := &admissionEmailSenderStub{}
			service := NewAdmissionService(repo, AdmissionOptions{
				EmailSender:   sender,
				PublicBaseURL: "https://campus.example.edu",
			})

			status, err := service.AcceptOffer(context.Background(), 1, "offer-token")
			if err != nil {
				t.Fatal(err)
			}
			if status != tt.wantStatus {
				t.Fatalf("AcceptOffer() status = %q, want %q", status, tt.wantStatus)
			}
			if sender.sent != tt.wantEmailsSent {
				t.Fatalf("sent %d activation emails, want %d", sender.sent, tt.wantEmailsSent)
			}
		})
	}
}
