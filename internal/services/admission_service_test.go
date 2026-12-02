package services

import (
	"errors"
	"strings"
	"testing"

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
		Session:       "2026/2027",
	})
	if !errors.Is(err, want) {
		t.Fatalf("expected repository error %v, got %v", want, err)
	}
}
