package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"campuscore/internal/api"
	"campuscore/internal/auth"
	"campuscore/internal/middleware"
	"campuscore/internal/models"
	"campuscore/internal/payments"
	"campuscore/internal/services"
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

type fullRouterInstitutionLookup struct {
	ids map[string]int64
}

func (l *fullRouterInstitutionLookup) FindActiveIDBySlug(slug string) (int64, error) {
	id, ok := l.ids[slug]
	if !ok {
		return 0, fmt.Errorf("unknown institution slug: %s", slug)
	}
	return id, nil
}

type fullRouterUserRepository struct {
	getProfileFunc    func(int64, string) (*models.User, error)
	updateProfileFunc func(*models.User) error
}

func (r *fullRouterUserRepository) Create(*models.User) error { return nil }
func (r *fullRouterUserRepository) FindByID(int64, string) (*models.User, error) {
	return nil, nil
}
func (r *fullRouterUserRepository) FindByEmail(int64, string) (*models.User, error) {
	return nil, nil
}
func (r *fullRouterUserRepository) GetProfile(institutionID int64, id string) (*models.User, error) {
	if r.getProfileFunc != nil {
		return r.getProfileFunc(institutionID, id)
	}
	return &models.User{ID: id, InstitutionID: institutionID}, nil
}
func (r *fullRouterUserRepository) UpdateProfile(user *models.User) error {
	if r.updateProfileFunc != nil {
		return r.updateProfileFunc(user)
	}
	return nil
}
func (r *fullRouterUserRepository) UpdateLastLogin(int64, string) error { return nil }

type fullRouterPaymentGateway struct {
	initialize func(context.Context, int64, string, string, string, string, string, string, string, string, int64) (*services.PaymentInitialization, error)
}

func (g *fullRouterPaymentGateway) Providers() []payments.ProviderInfo { return nil }
func (g *fullRouterPaymentGateway) GetStatus(int64) (*services.PaymentConfigStatus, error) {
	return &services.PaymentConfigStatus{}, nil
}
func (g *fullRouterPaymentGateway) SaveConfig(int64, string, services.PaymentConfigRequest) (*services.PaymentConfigStatus, error) {
	return &services.PaymentConfigStatus{}, nil
}
func (g *fullRouterPaymentGateway) TestConnection(int64) error { return nil }
func (g *fullRouterPaymentGateway) Initialize(ctx context.Context, institutionID int64, studentID, invoiceNumber, feeType, session, currency, idempotencyKey, email, callbackURL string, amountMinor int64) (*services.PaymentInitialization, error) {
	if g.initialize != nil {
		return g.initialize(ctx, institutionID, studentID, invoiceNumber, feeType, session, currency, idempotencyKey, email, callbackURL, amountMinor)
	}
	return &services.PaymentInitialization{Reference: "PAY-TEST", Status: "initializing"}, nil
}
func (g *fullRouterPaymentGateway) ProcessWebhook(context.Context, int64, payments.WebhookRequest) error {
	return nil
}
func (g *fullRouterPaymentGateway) Refund(context.Context, int64, string, int64, string) error {
	return nil
}

type fullRouterPaymentService struct{}

func (s *fullRouterPaymentService) ProcessPayment(context.Context, string) error { return nil }

func composedSecurityServer(t *testing.T, institutionLookup *fullRouterInstitutionLookup, userRepo *fullRouterUserRepository, gateway *fullRouterPaymentGateway) (http.Handler, *auth.SessionManager) {
	t.Helper()
	sessionManager := auth.NewSessionManager()
	revocations := auth.NewMemorySessionRevocationStore()
	authGatekeeper := middleware.NewAuthGatekeeper(sessionManager, revocations)
	userService := services.NewUserService(userRepo)
	userHandler := api.NewUserHandler(userService)
	paymentHandler := api.NewPaymentHandler(&fullRouterPaymentService{}, gateway)

	router := registerRoutes(
		authGatekeeper,
		nil,
		nil,
		nil,
		nil,
		nil,
		paymentHandler,
		nil,
		nil,
		nil,
		api.NewRegistrationHandler(nil),
		nil,
		nil,
		nil,
		nil,
		nil,
		userHandler,
		nil,
	)

	tenantMiddleware := middleware.NewTenantMiddleware(
		institutionLookup,
		"campuscore.test",
		"campuscore-demo-university",
		"development",
	)
	return tenantMiddleware.Resolve(router), sessionManager
}

func TestFullRouterPaymentInitializationSecurity(t *testing.T) {
	lookup := &fullRouterInstitutionLookup{ids: map[string]int64{"north-campus": 1, "south-campus": 2}}
	var initializedInstitution int64
	var initializedStudent string
	gateway := &fullRouterPaymentGateway{
		initialize: func(_ context.Context, institutionID int64, studentID, invoiceNumber, feeType, session, currency, idempotencyKey, email, callbackURL string, amountMinor int64) (*services.PaymentInitialization, error) {
			initializedInstitution = institutionID
			initializedStudent = studentID
			return &services.PaymentInitialization{Reference: "PAY-TEST", Status: "initializing"}, nil
		},
	}
	server, sessions := composedSecurityServer(t, lookup, &fullRouterUserRepository{}, gateway)

	t.Run("requires authentication", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/payments/initialize", strings.NewReader(`{"student_id":"STU-OTHER","amount_minor":100}`))
		req.Host = "north-campus.campuscore.test"
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
		}
	})

	t.Run("rejects session from another institution", func(t *testing.T) {
		token, err := sessions.CreateSession("STU001", "student", 1)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, "/api/v1/payments/initialize", strings.NewReader(`{"student_id":"STU001","amount_minor":100}`))
		req.Host = "south-campus.campuscore.test"
		req.AddCookie(&http.Cookie{Name: "session_token", Value: token})
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("expected status %d, got %d", http.StatusForbidden, rec.Code)
		}
	})

	t.Run("restricts payment student identity to authenticated student", func(t *testing.T) {
		token, err := sessions.CreateSession("STU001", "student", 1)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, "/api/v1/payments/initialize", strings.NewReader(`{"student_id":"STU-OTHER","amount_minor":100,"idempotency_key":"idem-1"}`))
		req.Host = "north-campus.campuscore.test"
		req.AddCookie(&http.Cookie{Name: "session_token", Value: token})
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("expected status %d, got %d: %s", http.StatusCreated, rec.Code, rec.Body.String())
		}
		if initializedInstitution != 1 {
			t.Fatalf("expected institution ID 1, got %d", initializedInstitution)
		}
		if initializedStudent != "STU001" {
			t.Fatalf("expected authenticated student ID STU001, got %q", initializedStudent)
		}
	})

	t.Run("allows staff to initialize payment for a supplied student", func(t *testing.T) {
		token, err := sessions.CreateSession("BURSAR001", "bursar", 1)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, "/api/v1/payments/initialize", strings.NewReader(`{"student_id":"STU-OTHER","amount_minor":100,"idempotency_key":"idem-bursar"}`))
		req.Host = "north-campus.campuscore.test"
		req.AddCookie(&http.Cookie{Name: "session_token", Value: token})
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("expected status %d, got %d: %s", http.StatusCreated, rec.Code, rec.Body.String())
		}
		if initializedStudent != "STU-OTHER" {
			t.Fatalf("expected supplied student ID STU-OTHER, got %q", initializedStudent)
		}
	})

	t.Run("rejects unsupported method", func(t *testing.T) {
		token, err := sessions.CreateSession("STU001", "student", 1)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodGet, "/api/v1/payments/initialize", nil)
		req.Host = "north-campus.campuscore.test"
		req.AddCookie(&http.Cookie{Name: "session_token", Value: token})
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("expected status %d, got %d", http.StatusMethodNotAllowed, rec.Code)
		}
	})
}

func TestFullRouterProfileAccessSecurity(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-for-full-router-profile")
	lookup := &fullRouterInstitutionLookup{ids: map[string]int64{"north-campus": 1, "south-campus": 2}}
	var requestedInstitution int64
	var requestedID string
	var updated *models.User
	userRepo := &fullRouterUserRepository{
		getProfileFunc: func(institutionID int64, id string) (*models.User, error) {
			requestedInstitution = institutionID
			requestedID = id
			return &models.User{ID: id, InstitutionID: institutionID}, nil
		},
		updateProfileFunc: func(user *models.User) error {
			updated = user
			return nil
		},
	}
	server, sessions := composedSecurityServer(t, lookup, userRepo, &fullRouterPaymentGateway{})

	t.Run("requires authentication", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/students/profile?id=OTHER", nil)
		req.Host = "north-campus.campuscore.test"
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
		}
	})

	t.Run("rejects cross institution cookie", func(t *testing.T) {
		token, err := sessions.CreateSession("STU001", "student", 1)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodGet, "/students/profile?id=OTHER", nil)
		req.Host = "south-campus.campuscore.test"
		req.AddCookie(&http.Cookie{Name: "session_token", Value: token})
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("expected status %d, got %d", http.StatusForbidden, rec.Code)
		}
	})

	t.Run("uses authenticated identity and institution", func(t *testing.T) {
		token, err := sessions.CreateSession("STU001", "student", 1)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodGet, "/students/profile?id=OTHER", nil)
		req.Host = "north-campus.campuscore.test"
		req.AddCookie(&http.Cookie{Name: "session_token", Value: token})
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
		}
		if requestedInstitution != 1 || requestedID != "STU001" {
			t.Fatalf("profile lookup used institution=%d id=%q", requestedInstitution, requestedID)
		}
	})

	t.Run("update ignores caller supplied identity and role", func(t *testing.T) {
		token, err := sessions.CreateSession("STU001", "student", 1)
		if err != nil {
			t.Fatal(err)
		}
		body := `{"id":"OTHER","surname":"Student","first_name":"Sam","email":"sam@example.test","role":"admin","department_id":99,"level":500}`
		req := httptest.NewRequest(http.MethodPut, "/students/profile?id=OTHER", strings.NewReader(body))
		req.Host = "north-campus.campuscore.test"
		req.AddCookie(&http.Cookie{Name: "session_token", Value: token})
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
		}
		if updated == nil {
			t.Fatal("expected profile update")
		}
		if updated.ID != "STU001" || updated.InstitutionID != 1 {
			t.Fatalf("profile update used id=%q institution=%d", updated.ID, updated.InstitutionID)
		}
		if updated.Role != "" || updated.DepartmentID != 0 || updated.Level != 0 {
			t.Fatalf("caller supplied protected profile fields: %+v", updated)
		}
	})

	t.Run("rejects cross institution JWT", func(t *testing.T) {
		token, err := auth.GenerateAccessTokenForSession("STU001", "student", 1, "jwt-session-1")
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodGet, "/students/profile", nil)
		req.Host = "south-campus.campuscore.test"
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("expected status %d, got %d", http.StatusForbidden, rec.Code)
		}
	})
}
