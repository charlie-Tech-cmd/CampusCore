package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"campuscore/internal/api"
	"campuscore/internal/auth"
	"campuscore/internal/middleware"
	"campuscore/internal/tenant"
)

func securityTestRouter(t *testing.T) (*http.ServeMux, *auth.SessionManager) {
	t.Helper()
	sessionManager := auth.NewSessionManager()
	router := registerRoutes(
		middleware.NewAuthGatekeeper(sessionManager, auth.NewMemorySessionRevocationStore()),
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		api.NewRegistrationHandler(nil),
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
	)
	return router, sessionManager
}

func TestSecuritySensitiveRoutesRejectUnauthorizedRoles(t *testing.T) {
	router, sessions := securityTestRouter(t)
	tests := []struct {
		name   string
		method string
		path   string
		role   string
	}{
		{name: "student cannot record payments", path: "/api/v1/payments", role: "student"},
		{name: "lecturer cannot submit results", path: "/api/v1/results/submit", role: "lecturer"},
		{name: "lecturer cannot update results", path: "/api/v1/results/update", role: "lecturer"},
		{name: "lecturer cannot delete results", path: "/api/v1/results/delete", role: "lecturer"},
		{name: "lecturer cannot read unassigned course results", path: "/api/v1/results/course", role: "lecturer"},
		{name: "lecturer cannot mark attendance without course assignments", method: http.MethodPost, path: "/api/v1/attendance/mark", role: "lecturer"},
		{name: "lecturer cannot update attendance without course assignments", method: http.MethodPut, path: "/api/v1/attendance/update", role: "lecturer"},
		{name: "lecturer cannot list all attendance", path: "/api/v1/attendance/list", role: "lecturer"},
		{name: "lecturer cannot read course attendance", path: "/api/v1/attendance/course", role: "lecturer"},
		{name: "student cannot read lecturer attendance", path: "/api/v1/attendance/lecturer", role: "student"},
		{name: "student cannot list admission applications", path: "/admission", role: "student"},
		{name: "student cannot read an admission application", path: "/admission/application?application_no=APP-1", role: "student"},
		{name: "student cannot change notification channels", path: "/api/v1/notifications/settings/channels", role: "student"},
		{name: "student cannot change notification templates", path: "/api/v1/notifications/settings/templates", role: "student"},
		{name: "student cannot manage notification dead letters", path: "/api/v1/notifications/settings/dead-letter", role: "student"},
		{name: "lecturer cannot register courses", method: http.MethodPost, path: "/api/v1/student/courses/register", role: "lecturer"},
		{name: "lecturer cannot list student courses", path: "/api/v1/student/courses", role: "lecturer"},
		{name: "lecturer cannot drop courses", method: http.MethodDelete, path: "/api/v1/student/courses?course=CSC401&session=2025%2F2026&semester=First", role: "lecturer"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := sessions.CreateSession("user-1", tt.role, 1)
			if err != nil {
				t.Fatalf("create test session: %v", err)
			}
			method := tt.method
			if method == "" {
				method = http.MethodGet
			}
			req := httptest.NewRequest(method, tt.path, nil)
			req = req.WithContext(tenant.WithInstitutionID(req.Context(), 1))
			req.AddCookie(&http.Cookie{Name: "session_token", Value: token})
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusForbidden {
				t.Fatalf("expected status %d, got %d", http.StatusForbidden, rec.Code)
			}
		})
	}
}

func TestStudentProfileRouteRequiresAuthentication(t *testing.T) {
	router, _ := securityTestRouter(t)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/students/profile?id=OTHER", nil))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}
}

func TestCookieSessionCannotAccessAttendanceFromAnotherInstitution(t *testing.T) {
	router, sessions := securityTestRouter(t)
	token, err := sessions.CreateSession("student-1", "student", 1)
	if err != nil {
		t.Fatalf("create test session: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/attendance/get?id=42", nil)
	req = req.WithContext(tenant.WithInstitutionID(req.Context(), 2))
	req.AddCookie(&http.Cookie{Name: "session_token", Value: token})
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d", http.StatusForbidden, rec.Code)
	}
}

func TestStudentCourseRoutesRequireAuthentication(t *testing.T) {
	router, _ := securityTestRouter(t)
	tests := []struct {
		method string
		path   string
	}{
		{method: http.MethodPost, path: "/api/v1/student/courses/register"},
		{method: http.MethodGet, path: "/api/v1/student/courses"},
		{method: http.MethodDelete, path: "/api/v1/student/courses?course=CSC401&session=2025%2F2026&semester=First"},
	}

	for _, tt := range tests {
		req := httptest.NewRequest(tt.method, tt.path, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s: expected status %d, got %d", tt.method, tt.path, http.StatusUnauthorized, rec.Code)
		}
	}
}

func TestAdmissionReviewAndEnrollmentRequireAdmin(t *testing.T) {
	router, sessions := securityTestRouter(t)
	token, err := sessions.CreateSession("student-1", "student", 1)
	if err != nil {
		t.Fatalf("create test session: %v", err)
	}

	for _, path := range []string{"/admission/approve", "/admission/reject", "/admission/enroll"} {
		t.Run(path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, path, nil)
			req = req.WithContext(tenant.WithInstitutionID(req.Context(), 1))
			req.AddCookie(&http.Cookie{Name: "session_token", Value: token})
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusForbidden {
				t.Fatalf("expected status %d, got %d", http.StatusForbidden, rec.Code)
			}
		})
	}
}

func TestResultApprovalRoutesRejectUnsupportedRoles(t *testing.T) {
	router, sessions := securityTestRouter(t)

	for _, role := range []string{"HOD", "dean", "student", "bursar", "librarian"} {
		t.Run(role, func(t *testing.T) {
			token, err := sessions.CreateSession("user-1", role, 1)
			if err != nil {
				t.Fatalf("create test session: %v", err)
			}

			for _, path := range []string{
				"/api/v1/faculty/results/advance",
				"/api/v1/faculty/results/reject",
			} {
				req := httptest.NewRequest(http.MethodPost, path, nil)
				req = req.WithContext(tenant.WithInstitutionID(req.Context(), 1))
				req.AddCookie(&http.Cookie{Name: "session_token", Value: token})
				rec := httptest.NewRecorder()

				router.ServeHTTP(rec, req)

				if rec.Code != http.StatusForbidden {
					t.Errorf("%s %s: expected status %d, got %d", role, path, http.StatusForbidden, rec.Code)
				}
			}
		})
	}
}
