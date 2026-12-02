package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"campuscore/internal/services"
)

func TestAdmissionTokenLinksRenderSafeForms(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		formAction string
		wantField  string
	}{
		{
			name:       "offer acceptance",
			path:       "/admission/offer/accept",
			formAction: "/admission/offer/accept",
			wantField:  `name="token"`,
		},
		{
			name:       "account activation",
			path:       "/admission/account/activate",
			formAction: "/admission/account/activate",
			wantField:  `name="confirm_password"`,
		},
	}

	handler := NewAdmissionHandler(services.NewAdmissionService(nil))
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(
				http.MethodGet,
				tt.path+"?token=%22%3E%3Cscript%3E",
				nil,
			)
			response := httptest.NewRecorder()

			if tt.path == "/admission/offer/accept" {
				handler.AcceptOffer(response, request)
			} else {
				handler.ActivateAccount(response, request)
			}

			body := response.Body.String()
			if response.Code != http.StatusOK {
				t.Fatalf("GET status = %d, want %d", response.Code, http.StatusOK)
			}
			if !strings.Contains(body, tt.formAction) || !strings.Contains(body, tt.wantField) {
				t.Fatalf("rendered form is missing action or field: %s", body)
			}
			if strings.Contains(body, "<script>") || !strings.Contains(body, "&lt;script&gt;") {
				t.Fatalf("token was not safely escaped: %s", body)
			}
			if response.Header().Get("Cache-Control") != "no-store" ||
				response.Header().Get("Referrer-Policy") != "no-referrer" {
				t.Fatal("sensitive token form lacks no-store or no-referrer headers")
			}
		})
	}
}

func TestActivationFormRejectsMismatchedPasswords(t *testing.T) {
	handler := NewAdmissionHandler(services.NewAdmissionService(nil))
	request := httptest.NewRequest(
		http.MethodPost,
		"/admission/account/activate",
		strings.NewReader("token=activation-token&password=first-password-123&confirm_password=other-password-123"),
	)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response := httptest.NewRecorder()

	handler.ActivateAccount(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("POST status = %d, want %d", response.Code, http.StatusBadRequest)
	}
	if !strings.Contains(response.Body.String(), "passwords do not match") {
		t.Fatalf("expected mismatch error, got %s", response.Body.String())
	}
}
