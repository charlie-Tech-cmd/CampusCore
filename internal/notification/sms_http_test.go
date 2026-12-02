package notification

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHTTPSMSSenderSendsAuthenticatedMessage(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-secret" {
			t.Errorf("missing SMS authorization")
		}
		var payload struct {
			To       string `json:"to"`
			Message  string `json:"message"`
			SenderID string `json:"sender_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("decode SMS payload: %v", err)
		}
		if payload.To != "+2348000000000" || payload.Message != "Hello" || payload.SenderID != "Campus" {
			t.Errorf("unexpected SMS payload: %+v", payload)
		}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()

	sender, err := NewHTTPSMSSender(server.URL, "test-secret", "Campus", server.Client())
	if err != nil {
		t.Fatal(err)
	}
	if err := sender.Send(context.Background(), "+2348000000000", "", "Hello"); err != nil {
		t.Fatal(err)
	}
}

func TestHTTPSMSSenderRequiresHTTPS(t *testing.T) {
	if _, err := NewHTTPSMSSender("http://sms.example.test", "secret", "", nil); err == nil {
		t.Fatal("expected insecure SMS endpoint to be rejected")
	}
}
