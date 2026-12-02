package payments

import (
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"net/http"
	"testing"
)

func TestRegistryRejectsDuplicateProviders(t *testing.T) {
	paystack := NewPaystackProvider(nil)
	_, err := NewRegistry(paystack, paystack)
	if err == nil {
		t.Fatal("expected duplicate provider error")
	}
}

func TestAESGCMCipherRoundTrip(t *testing.T) {
	cipher, err := NewAESGCMCipher([]byte("12345678901234567890123456789012"))
	if err != nil {
		t.Fatal(err)
	}
	encrypted, err := cipher.Encrypt([]byte(`{"secret_key":"sk_test_example"}`))
	if err != nil {
		t.Fatal(err)
	}
	plaintext, err := cipher.Decrypt(encrypted)
	if err != nil {
		t.Fatal(err)
	}
	if string(plaintext) != `{"secret_key":"sk_test_example"}` {
		t.Fatalf("unexpected plaintext: %s", plaintext)
	}
}

func TestPaystackWebhookSignature(t *testing.T) {
	provider := NewPaystackProvider(nil)
	body := []byte(`{"event":"charge.success","data":{"id":123,"reference":"CC-1-TEST","amount":500000,"currency":"NGN","status":"success","channel":"card"}}`)
	mac := hmac.New(sha512.New, []byte("sk_test_secret"))
	_, _ = mac.Write(body)
	headers := http.Header{}
	headers.Set("x-paystack-signature", hex.EncodeToString(mac.Sum(nil)))
	event, err := provider.ProcessWebhook(context.Background(), Credentials{"secret_key": "sk_test_secret"}, WebhookRequest{
		Headers: headers,
		Body:    body,
	})
	if err != nil {
		t.Fatal(err)
	}
	if event.Reference != "CC-1-TEST" || event.Status != StatusSuccessful {
		t.Fatalf("unexpected event: %+v", event)
	}
}

func TestPaystackWebhookRejectsForgedSignature(t *testing.T) {
	provider := NewPaystackProvider(nil)
	body := []byte(`{"event":"charge.success","data":{"reference":"CC-1-TEST","status":"success"}}`)
	headers := http.Header{}
	headers.Set("x-paystack-signature", "deadbeef")
	_, err := provider.ProcessWebhook(context.Background(), Credentials{"secret_key": "sk_test_secret"}, WebhookRequest{
		Headers: headers,
		Body:    body,
	})
	if err == nil {
		t.Fatal("expected forged webhook to be rejected")
	}
}
