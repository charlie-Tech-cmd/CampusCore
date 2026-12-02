package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"campuscore/internal/auth"
	"campuscore/internal/tenant"
)

func TestRefreshTokenRejectsRevokedSession(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-for-refresh")
	sessionID := "refresh-session-1"
	revocationStore := auth.NewMemorySessionRevocationStore()
	refreshToken, err := auth.GenerateRefreshTokenForSession("STU001", "student", 1, sessionID)
	if err != nil {
		t.Fatal(err)
	}
	if err := revocationStore.RevokeSession(
		context.Background(),
		sessionID,
		time.Now().Add(auth.RefreshTokenDuration),
	); err != nil {
		t.Fatal(err)
	}

	handler := NewRefreshHandler(revocationStore)
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/auth/refresh",
		strings.NewReader(`{"refresh_token":"`+refreshToken+`"}`),
	)
	req = req.WithContext(tenant.WithInstitutionID(req.Context(), 1))
	rec := httptest.NewRecorder()

	handler.RefreshToken(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d: %s", http.StatusUnauthorized, rec.Code, rec.Body.String())
	}
}

func TestRefreshTokenIssuesAccessTokenForSameSession(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-for-refresh")
	sessionID := "refresh-session-2"
	revocationStore := auth.NewMemorySessionRevocationStore()
	refreshToken, err := auth.GenerateRefreshTokenForSession("STU001", "student", 1, sessionID)
	if err != nil {
		t.Fatal(err)
	}

	handler := NewRefreshHandler(revocationStore)
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/auth/refresh",
		strings.NewReader(`{"refresh_token":"`+refreshToken+`"}`),
	)
	req = req.WithContext(tenant.WithInstitutionID(req.Context(), 1))
	rec := httptest.NewRecorder()

	handler.RefreshToken(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rec.Code, rec.Body.String())
	}
	var response RefreshResponse
	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}
	claims, err := auth.ValidateAccessToken(response.AccessToken)
	if err != nil {
		t.Fatal(err)
	}
	if claims.ID != sessionID {
		t.Fatalf("expected access token session ID %q, got %q", sessionID, claims.ID)
	}
}
