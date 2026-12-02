package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"campuscore/internal/auth"
)

func TestRegister_DisablesPublicStudentCreation(t *testing.T) {
	handler := NewAuthHandler(nil, auth.NewSessionManager(), auth.NewMemorySessionRevocationStore())
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(`{"role":"student"}`))
	response := httptest.NewRecorder()

	handler.Register(response, request)

	if response.Code != http.StatusGone {
		t.Fatalf("Register() status = %d, want %d", response.Code, http.StatusGone)
	}
	if !strings.Contains(response.Body.String(), "admission application") {
		t.Fatalf("expected admissions guidance, got %s", response.Body.String())
	}
}
