package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"campuscore/internal/auth"
	"campuscore/internal/middleware"
	"campuscore/internal/models"
	"campuscore/internal/repository"
	"campuscore/internal/services"
	"campuscore/internal/tenant"

	"github.com/DATA-DOG/go-sqlmock"
)

type attendanceRepositorySpy struct {
	requestedStudentID  string
	requestedLecturerID string
	studentQueryCalled  bool
	recordByID          *models.Attendance
	createdRecord       *models.Attendance
	updatedRecord       *models.Attendance
}

func (r *attendanceRepositorySpy) FindByID(int64, int) (*models.Attendance, error) {
	return r.recordByID, nil
}

func (r *attendanceRepositorySpy) Create(record *models.Attendance) error {
	r.createdRecord = record
	return nil
}

func (r *attendanceRepositorySpy) GetAll(int64) ([]models.Attendance, error) {
	return nil, nil
}

func (r *attendanceRepositorySpy) GetByStudent(_ int64, studentID string) ([]models.Attendance, error) {
	r.studentQueryCalled = true
	r.requestedStudentID = studentID
	return []models.Attendance{}, nil
}

func (r *attendanceRepositorySpy) GetByCourse(int64, string) ([]models.Attendance, error) {
	return nil, nil
}

func (r *attendanceRepositorySpy) GetByLecturer(_ int64, lecturerID string) ([]models.Attendance, error) {
	r.requestedLecturerID = lecturerID
	return nil, nil
}

func (r *attendanceRepositorySpy) ListAllPage(_ context.Context, _ int64, page models.PageRequest) (models.PageResult[models.Attendance], error) {
	return models.PageResult[models.Attendance]{Items: []models.Attendance{}, Limit: page.Limit, Offset: page.Offset}, nil
}

func (r *attendanceRepositorySpy) ListByStudentPage(_ context.Context, _ int64, studentID string, page models.PageRequest) (models.PageResult[models.Attendance], error) {
	r.studentQueryCalled = true
	r.requestedStudentID = studentID
	return models.PageResult[models.Attendance]{Items: []models.Attendance{}, Limit: page.Limit, Offset: page.Offset}, nil
}

func (r *attendanceRepositorySpy) ListByCoursePage(_ context.Context, _ int64, _ string, page models.PageRequest) (models.PageResult[models.Attendance], error) {
	return models.PageResult[models.Attendance]{Items: []models.Attendance{}, Limit: page.Limit, Offset: page.Offset}, nil
}

func (r *attendanceRepositorySpy) ListByLecturerPage(_ context.Context, _ int64, lecturerID string, page models.PageRequest) (models.PageResult[models.Attendance], error) {
	r.requestedLecturerID = lecturerID
	return models.PageResult[models.Attendance]{Items: []models.Attendance{}, Limit: page.Limit, Offset: page.Offset}, nil
}

func (r *attendanceRepositorySpy) Update(record *models.Attendance) error {
	r.updatedRecord = record
	return nil
}

func (r *attendanceRepositorySpy) Delete(int64, int) error {
	return nil
}

func attendanceRequest(studentID string) *http.Request {
	url := "/api/v1/attendance/student"
	if studentID != "" {
		url += "?student_id=" + studentID
	}
	return attendanceRequestForRole(url, "STU001", "student")
}

func attendanceRequestForRole(path, userID, role string) *http.Request {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	ctx := context.WithValue(
		req.Context(),
		middleware.UserContextKey,
		&auth.Session{UserID: userID, Role: role, InstitutionID: 1},
	)
	ctx = tenant.WithInstitutionID(ctx, 1)
	return req.WithContext(ctx)
}

func TestListStudentAttendance_RejectsAnotherStudentsRecords(t *testing.T) {
	repo := &attendanceRepositorySpy{}
	handler := NewAttendanceHandler(services.NewAttendanceService(repo))
	rec := httptest.NewRecorder()

	handler.ListStudentAttendance(rec, attendanceRequest("STU002"))

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d", http.StatusForbidden, rec.Code)
	}
	if repo.studentQueryCalled {
		t.Fatal("repository must not be queried for another student's records")
	}
}

func TestListStudentAttendance_AllowsOwnRecords(t *testing.T) {
	repo := &attendanceRepositorySpy{}
	handler := NewAttendanceHandler(services.NewAttendanceService(repo))
	rec := httptest.NewRecorder()

	handler.ListStudentAttendance(rec, attendanceRequest("STU001"))

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	if !repo.studentQueryCalled || repo.requestedStudentID != "STU001" {
		t.Fatalf("expected query for STU001; called=%v, studentID=%q",
			repo.studentQueryCalled, repo.requestedStudentID)
	}
}

func TestListStudentAttendance_DefaultsToAuthenticatedStudent(t *testing.T) {
	repo := &attendanceRepositorySpy{}
	handler := NewAttendanceHandler(services.NewAttendanceService(repo))
	rec := httptest.NewRecorder()

	handler.ListStudentAttendance(rec, attendanceRequest(""))

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	if !repo.studentQueryCalled || repo.requestedStudentID != "STU001" {
		t.Fatalf("expected query for STU001; called=%v, studentID=%q",
			repo.studentQueryCalled, repo.requestedStudentID)
	}
}

func TestGetAttendance_RejectsAnotherStudentsRecord(t *testing.T) {
	repo := &attendanceRepositorySpy{
		recordByID: &models.Attendance{ID: 42, StudentID: "STU002"},
	}
	handler := NewAttendanceHandler(services.NewAttendanceService(repo))
	rec := httptest.NewRecorder()

	handler.GetAttendance(
		rec,
		attendanceRequestForRole("/api/v1/attendance/get?id=42", "STU001", "student"),
	)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d; body: %s",
			http.StatusForbidden, rec.Code, rec.Body.String())
	}
}

func TestGetAttendanceDoesNotExposeRecordByIDFromAnotherInstitution(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create SQL mock: %v", err)
	}
	defer db.Close()

	mock.ExpectQuery(`SELECT[\s\S]+FROM attendance\s+WHERE institution_id = \$1 AND id = \$2\s+LIMIT 1;`).
		WithArgs(int64(2), 42).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "institution_id", "student_id", "course_code", "lecturer_id",
			"session", "semester", "class_date", "status", "marked_at",
		}))

	handler := NewAttendanceHandler(services.NewAttendanceService(
		repository.NewPostgresAttendanceRepository(db),
	))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/attendance/get?id=42", nil)
	ctx := context.WithValue(
		req.Context(),
		middleware.UserContextKey,
		&auth.Session{UserID: "STU001", Role: "student", InstitutionID: 2},
	)
	req = req.WithContext(tenant.WithInstitutionID(ctx, 2))
	rec := httptest.NewRecorder()

	handler.GetAttendance(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d; body: %s",
			http.StatusNotFound, rec.Code, rec.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("attendance lookup did not use the expected tenant scope: %v", err)
	}
}

func TestGetAttendance_AllowsOwnRecord(t *testing.T) {
	repo := &attendanceRepositorySpy{
		recordByID: &models.Attendance{ID: 42, StudentID: "STU001"},
	}
	handler := NewAttendanceHandler(services.NewAttendanceService(repo))
	rec := httptest.NewRecorder()

	handler.GetAttendance(
		rec,
		attendanceRequestForRole("/api/v1/attendance/get?id=42", "STU001", "student"),
	)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d; body: %s",
			http.StatusOK, rec.Code, rec.Body.String())
	}
	var record models.Attendance
	if err := json.NewDecoder(rec.Body).Decode(&record); err != nil {
		t.Fatalf("decode attendance response: %v", err)
	}
	if record.ID != 42 || record.StudentID != "STU001" {
		t.Fatalf("expected record 42 for STU001, got ID=%d, StudentID=%q",
			record.ID, record.StudentID)
	}
}

func TestGetAttendance_RejectsLecturerOutsideOwnRecords(t *testing.T) {
	repo := &attendanceRepositorySpy{
		recordByID: &models.Attendance{
			ID:         42,
			StudentID:  "STU001",
			LecturerID: "LEC002",
		},
	}
	handler := NewAttendanceHandler(services.NewAttendanceService(repo))
	rec := httptest.NewRecorder()

	handler.GetAttendance(
		rec,
		attendanceRequestForRole("/api/v1/attendance/get?id=42", "LEC001", "lecturer"),
	)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d", http.StatusForbidden, rec.Code)
	}
}

func TestListLecturerAttendanceDefaultsToAuthenticatedLecturer(t *testing.T) {
	repo := &attendanceRepositorySpy{}
	handler := NewAttendanceHandler(services.NewAttendanceService(repo))
	rec := httptest.NewRecorder()

	handler.ListLecturerAttendance(
		rec,
		attendanceRequestForRole("/api/v1/attendance/lecturer", "LEC001", "lecturer"),
	)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	if repo.requestedLecturerID != "LEC001" {
		t.Fatalf("expected query for LEC001, got %q", repo.requestedLecturerID)
	}
}

func TestListLecturerAttendanceRejectsAnotherLecturer(t *testing.T) {
	repo := &attendanceRepositorySpy{}
	handler := NewAttendanceHandler(services.NewAttendanceService(repo))
	rec := httptest.NewRecorder()

	handler.ListLecturerAttendance(
		rec,
		attendanceRequestForRole(
			"/api/v1/attendance/lecturer?lecturer_id=LEC002",
			"LEC001",
			"lecturer",
		),
	)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d", http.StatusForbidden, rec.Code)
	}
	if repo.requestedLecturerID != "" {
		t.Fatal("repository must not be queried for another lecturer's records")
	}
}

func TestCourseAttendanceRejectsLecturerWithoutAssignmentData(t *testing.T) {
	handler := NewAttendanceHandler(services.NewAttendanceService(&attendanceRepositorySpy{}))
	rec := httptest.NewRecorder()

	handler.ListCourseAttendance(
		rec,
		attendanceRequestForRole(
			"/api/v1/attendance/course?course_code=CS101",
			"LEC001",
			"lecturer",
		),
	)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d", http.StatusForbidden, rec.Code)
	}
}

func TestMarkAttendanceRejectsLecturerForgingIdentity(t *testing.T) {
	repo := &attendanceRepositorySpy{}
	handler := NewAttendanceHandler(services.NewAttendanceService(repo))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/attendance/mark", strings.NewReader(
		`{"student_id":"STU002","course_code":"CS101","lecturer_id":"LEC002","session":"2025","semester":"1","status":"present"}`,
	))
	ctx := context.WithValue(
		req.Context(),
		middleware.UserContextKey,
		&auth.Session{UserID: "LEC001", Role: "lecturer", InstitutionID: 1},
	)
	req = req.WithContext(tenant.WithInstitutionID(ctx, 1))
	rec := httptest.NewRecorder()

	handler.MarkAttendance(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d", http.StatusForbidden, rec.Code)
	}
	if repo.createdRecord != nil {
		t.Fatal("repository must not create attendance for an unverified lecturer assignment")
	}
}

func TestUpdateAttendanceRejectsLecturerForgingIdentity(t *testing.T) {
	repo := &attendanceRepositorySpy{}
	handler := NewAttendanceHandler(services.NewAttendanceService(repo))
	req := httptest.NewRequest(http.MethodPut, "/api/v1/attendance/update", strings.NewReader(
		`{"id":42,"student_id":"STU002","course_code":"CS101","lecturer_id":"LEC002","session":"2025","semester":"1","status":"present"}`,
	))
	ctx := context.WithValue(
		req.Context(),
		middleware.UserContextKey,
		&auth.Session{UserID: "LEC001", Role: "lecturer", InstitutionID: 1},
	)
	req = req.WithContext(tenant.WithInstitutionID(ctx, 1))
	rec := httptest.NewRecorder()

	handler.UpdateAttendance(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d", http.StatusForbidden, rec.Code)
	}
	if repo.updatedRecord != nil {
		t.Fatal("repository must not update attendance for an unverified lecturer assignment")
	}
}

func TestAdminCanMarkAttendance(t *testing.T) {
	repo := &attendanceRepositorySpy{}
	handler := NewAttendanceHandler(services.NewAttendanceService(repo))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/attendance/mark", strings.NewReader(
		`{"student_id":"STU002","course_code":"CS101","lecturer_id":"LEC002","session":"2025","semester":"1","status":"present"}`,
	))
	ctx := context.WithValue(
		req.Context(),
		middleware.UserContextKey,
		&auth.Session{UserID: "ADM001", Role: attendanceRoleAdmin, InstitutionID: 1},
	)
	req = req.WithContext(tenant.WithInstitutionID(ctx, 1))
	rec := httptest.NewRecorder()

	handler.MarkAttendance(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d: %s", http.StatusCreated, rec.Code, rec.Body.String())
	}
	if repo.createdRecord == nil || repo.createdRecord.LecturerID != "LEC002" {
		t.Fatal("expected admin-created attendance record to be persisted")
	}
}
