package repository

import (
	"database/sql"
	"errors"
	"regexp"
	"testing"
	"time"

	"campuscore/internal/models"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestAdmissionSubmitPersistsTenantAndInitialHistory(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	repo := NewPostgresAdmissionRepository(db)
	createdAt := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	application := &models.AdmissionApplication{
		InstitutionID:         1,
		ApplicationNo:         "APP-123",
		ApplicantName:         "Alex Student",
		FirstName:             "Alex",
		Surname:               "Student",
		Email:                 "alex@example.edu",
		FacultyID:             2,
		DepartmentID:          3,
		Programme:             "Computer Science",
		EntryLevel:            100,
		Session:               "2026/2027",
		PortalAccessTokenHash: "portal-token-hash",
		PortalTokenExpiresAt:  createdAt.Add(30 * 24 * time.Hour),
	}

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta("INSERT INTO admission_applications")).
		WithArgs(1, "APP-123", "Alex Student", "Alex", "Student", "", "alex@example.edu", "", 2, 3, "Computer Science", 100, "2026/2027").
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).AddRow(7, createdAt, createdAt))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO admission_application_events")).
		WithArgs(1, "APP-123", models.AdmissionPending).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO admission_tokens")).
		WithArgs(1, "APP-123", "portal-token-hash", application.PortalTokenExpiresAt).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	if err := repo.SubmitApplication(application); err != nil {
		t.Fatal(err)
	}
	if application.ID != 7 || !application.CreatedAt.Equal(createdAt) {
		t.Fatalf("application database values were not returned: %#v", application)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestAdmissionSubmitRejectsForeignDepartmentOrSession(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	repo := NewPostgresAdmissionRepository(db)
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta("INSERT INTO admission_applications")).
		WithArgs(int64(8), "APP-123", "Alex Student", "Alex", "Student", "", "alex@example.edu", "", 2, 3, "Computer Science", 100, "2026/2027").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()

	err = repo.SubmitApplication(&models.AdmissionApplication{
		InstitutionID:         8,
		ApplicationNo:         "APP-123",
		ApplicantName:         "Alex Student",
		FirstName:             "Alex",
		Surname:               "Student",
		Email:                 "alex@example.edu",
		FacultyID:             2,
		DepartmentID:          3,
		Programme:             "Computer Science",
		EntryLevel:            100,
		Session:               "2026/2027",
		PortalAccessTokenHash: "portal-token-hash",
		PortalTokenExpiresAt:  time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
	})
	if err == nil {
		t.Fatal("expected invalid institutional references to be rejected")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestAdmissionApprovalTransitionsAndWritesHistoryAtomically(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	repo := NewPostgresAdmissionRepository(db)
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT status")).
		WithArgs(int64(4), "APP-123").
		WillReturnRows(sqlmock.NewRows([]string{"status"}).AddRow(string(models.AdmissionPending)))
	mock.ExpectExec(regexp.QuoteMeta("UPDATE admission_applications")).
		WithArgs(int64(4), "APP-123", models.AdmissionApproved).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO admission_application_events")).
		WithArgs(int64(4), "APP-123", "admin-9", models.AdmissionPending, models.AdmissionApproved, "reviewed").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	if err := repo.ApproveApplication(4, "APP-123", "admin-9", "reviewed"); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestAdmissionReviewDoesNotAllowSecondDecision(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	repo := NewPostgresAdmissionRepository(db)
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT status")).
		WithArgs(int64(4), "APP-123").
		WillReturnRows(sqlmock.NewRows([]string{"status"}).AddRow(string(models.AdmissionRejected)))
	mock.ExpectRollback()

	err = repo.ApproveApplication(4, "APP-123", "admin-9", "retry")
	if !errors.Is(err, ErrAdmissionAlreadyReviewed) {
		t.Fatalf("expected reviewed-state conflict, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestAdmissionEnrollmentLinksExistingSameInstitutionStudent(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	repo := NewPostgresAdmissionRepository(db)
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT status, email, student_id")).
		WithArgs(int64(4), "APP-123").
		WillReturnRows(sqlmock.NewRows([]string{"status", "email", "student_id"}).
			AddRow(string(models.AdmissionApproved), "alex@example.edu", nil))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id")).
		WithArgs(int64(4), "STU-1", "alex@example.edu").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("STU-1"))
	mock.ExpectExec(regexp.QuoteMeta("UPDATE admission_applications")).
		WithArgs(int64(4), "APP-123", models.AdmissionEnrolled, "STU-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO admission_application_events")).
		WithArgs(int64(4), "APP-123", "admin-9", models.AdmissionApproved, models.AdmissionEnrolled, "matched account").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	if err := repo.EnrollApplication(4, "APP-123", "admin-9", "STU-1", "matched account"); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestAdmissionEnrollmentDoesNotCreateOrLinkDifferentStudent(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	repo := NewPostgresAdmissionRepository(db)
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT status, email, student_id")).
		WithArgs(int64(4), "APP-123").
		WillReturnRows(sqlmock.NewRows([]string{"status", "email", "student_id"}).
			AddRow(string(models.AdmissionApproved), "alex@example.edu", nil))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id")).
		WithArgs(int64(4), "STU-OTHER", "alex@example.edu").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()

	err = repo.EnrollApplication(4, "APP-123", "admin-9", "STU-OTHER", "")
	if !errors.Is(err, ErrAdmissionStudentNotFound) {
		t.Fatalf("expected same-applicant student account error, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
