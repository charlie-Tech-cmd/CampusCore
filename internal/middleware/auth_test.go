package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"campuscore/internal/auth"
	"campuscore/internal/models"
	"campuscore/internal/tenant"
)

func testAuthGatekeeper(sm *auth.SessionManager) *AuthGatekeeper {
	return NewAuthGatekeeper(sm, auth.NewMemorySessionRevocationStore())
}

func TestAuthenticate_MissingCookie(t *testing.T) {
	sm := auth.NewSessionManager()
	gatekeeper := testAuthGatekeeper(sm)

	handler := gatekeeper.Authenticate(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("handler should not be called")
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected %d, got %d", http.StatusUnauthorized, rr.Code)
	}
}

func TestAuthenticate_InvalidSession(t *testing.T) {
	sm := auth.NewSessionManager()
	gatekeeper := testAuthGatekeeper(sm)

	handler := gatekeeper.Authenticate(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("handler should not be called")
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{
		Name:  "session_token",
		Value: "invalid-token",
	})

	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected %d, got %d", http.StatusUnauthorized, rr.Code)
	}
}

func TestAuthenticate_ValidSession(t *testing.T) {
	sm := auth.NewSessionManager()
	gatekeeper := testAuthGatekeeper(sm)

	token, err := sm.CreateSession("STU001", "student", 1)
	if err != nil {
		t.Fatal(err)
	}

	called := false

	handler := gatekeeper.Authenticate(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true

		session := r.Context().Value(UserContextKey)
		if session == nil {
			t.Fatal("expected session in context")
		}

		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(tenant.WithInstitutionID(req.Context(), 1))
	req.AddCookie(&http.Cookie{
		Name:  "session_token",
		Value: token,
	})

	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if !called {
		t.Fatal("expected handler to be called")
	}

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 got %d", rr.Code)
	}
}

func TestAuthenticate_RejectsSessionFromDifferentInstitution(t *testing.T) {
	sm := auth.NewSessionManager()
	gatekeeper := testAuthGatekeeper(sm)
	token, err := sm.CreateSession("STU001", "student", 1)
	if err != nil {
		t.Fatal(err)
	}

	handler := gatekeeper.Authenticate(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("handler should not be called for a different institution")
	}))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/profile", nil)
	req = req.WithContext(tenant.WithInstitutionID(req.Context(), 2))
	req.AddCookie(&http.Cookie{Name: "session_token", Value: token})
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected %d, got %d", http.StatusForbidden, rr.Code)
	}
}

func TestRequireRole_NoContext(t *testing.T) {
	sm := auth.NewSessionManager()
	gatekeeper := testAuthGatekeeper(sm)

	handler := gatekeeper.RequireRole(models.RoleStudent)(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.Fatal("handler should not execute")
		}),
	)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected %d got %d", http.StatusUnauthorized, rr.Code)
	}
}

func TestRequireRole_Authorized(t *testing.T) {
	sm := auth.NewSessionManager()
	gatekeeper := testAuthGatekeeper(sm)

	session := &auth.Session{
		UserID: "STU001",
		Role:   string(models.RoleStudent),
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(withSession(req, session))

	rr := httptest.NewRecorder()

	called := false

	handler := gatekeeper.RequireRole(models.RoleStudent)(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			called = true
			w.WriteHeader(http.StatusOK)
		}),
	)

	handler.ServeHTTP(rr, req)

	if !called {
		t.Fatal("handler should execute")
	}

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 got %d", rr.Code)
	}
}

func TestRequireRole_Forbidden(t *testing.T) {
	sm := auth.NewSessionManager()
	gatekeeper := testAuthGatekeeper(sm)

	session := &auth.Session{
		UserID: "STU001",
		Role:   string(models.RoleStudent),
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(withSession(req, session))

	rr := httptest.NewRecorder()

	handler := gatekeeper.RequireRole(models.RoleAdmin)(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.Fatal("handler should not execute")
		}),
	)

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected %d got %d", http.StatusForbidden, rr.Code)
	}
}

func withSession(r *http.Request, session *auth.Session) context.Context {
	return context.WithValue(r.Context(), UserContextKey, session)
}

func TestJWTAuth_PopulatesSessionContext(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-for-jwt-middleware")
	sessionManager := auth.NewSessionManager()
	sessionID, err := sessionManager.CreateSession("STU001", "student", 1)
	if err != nil {
		t.Fatal(err)
	}
	revocationStore := auth.NewMemorySessionRevocationStore()

	token, err := auth.GenerateAccessTokenForSession("STU001", "student", 1, sessionID)
	if err != nil {
		t.Fatal(err)
	}

	called := false

	handler := JWTAuth(revocationStore, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true

		session, ok := r.Context().Value(UserContextKey).(*auth.Session)
		if !ok || session == nil {
			t.Fatal("expected auth.Session in context")
		}

		if session.UserID != "STU001" {
			t.Fatalf("expected user ID STU001, got %q", session.UserID)
		}

		if session.Role != "student" {
			t.Fatalf("expected role student, got %q", session.Role)
		}

		if CurrentUserID(r) != "STU001" {
			t.Fatalf("expected CurrentUserID to return STU001, got %q", CurrentUserID(r))
		}

		if CurrentUserRole(r) != "student" {
			t.Fatalf("expected CurrentUserRole to return student, got %q", CurrentUserRole(r))
		}

		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(tenant.WithInstitutionID(req.Context(), 1))
	req.Header.Set("Authorization", "Bearer "+token)

	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if !called {
		t.Fatal("expected handler to be called")
	}

	if rr.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d", http.StatusOK, rr.Code)
	}
}

func TestJWTAuth_RejectsInvalidToken(t *testing.T) {
	handler := JWTAuth(auth.NewMemorySessionRevocationStore(), http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("handler should not be called")
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer invalid-token")

	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected %d, got %d", http.StatusUnauthorized, rr.Code)
	}

	if rr.Body.String() != "Unauthorized\n" {
		t.Fatalf("expected generic unauthorized response, got %q", rr.Body.String())
	}
}

func TestJWTAuth_RejectsTokenFromDifferentInstitution(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-for-jwt-middleware")
	sessionManager := auth.NewSessionManager()
	sessionID, err := sessionManager.CreateSession("STU001", "student", 1)
	if err != nil {
		t.Fatal(err)
	}
	revocationStore := auth.NewMemorySessionRevocationStore()
	token, err := auth.GenerateAccessTokenForSession("STU001", "student", 1, sessionID)
	if err != nil {
		t.Fatal(err)
	}

	handler := JWTAuth(revocationStore, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("handler should not be called for a different institution")
	}))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/profile", nil)
	req = req.WithContext(tenant.WithInstitutionID(req.Context(), 2))
	req.Header.Set("Authorization", "Bearer "+token)
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected %d, got %d", http.StatusForbidden, rr.Code)
	}
}

func TestJWTAuth_RejectsRevokedSession(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-for-jwt-middleware")
	sessionManager := auth.NewSessionManager()
	sessionID, err := sessionManager.CreateSession("STU001", "student", 1)
	if err != nil {
		t.Fatal(err)
	}
	revocationStore := auth.NewMemorySessionRevocationStore()
	token, err := auth.GenerateAccessTokenForSession("STU001", "student", 1, sessionID)
	if err != nil {
		t.Fatal(err)
	}
	if err := revocationStore.RevokeSession(context.Background(), sessionID, time.Now().Add(auth.RefreshTokenDuration)); err != nil {
		t.Fatal(err)
	}

	handler := JWTAuth(revocationStore, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("handler should not be called for a revoked session")
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(tenant.WithInstitutionID(req.Context(), 1))
	req.Header.Set("Authorization", "Bearer "+token)
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected %d, got %d", http.StatusUnauthorized, rr.Code)
	}
}
