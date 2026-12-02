package payments

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	PaystackProviderID = "paystack"
	paystackBaseURL    = "https://api.paystack.co"
	maxPaystackBody    = 1 << 20
)

type PaystackProvider struct {
	client  *http.Client
	baseURL string
}

func NewPaystackProvider(client *http.Client) *PaystackProvider {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return &PaystackProvider{client: client, baseURL: paystackBaseURL}
}

func (p *PaystackProvider) ID() string { return PaystackProviderID }

func (p *PaystackProvider) Name() string { return "Paystack" }

func (p *PaystackProvider) Capabilities() Capabilities {
	return Capabilities{
		Currencies:       []string{"NGN"},
		PaymentMethods:   []string{"card", "bank", "bank_transfer", "ussd"},
		SupportsRefunds:  true,
		SupportsWebhooks: true,
	}
}

func (p *PaystackProvider) ValidateConfiguration(
	_ context.Context,
	environment string,
	credentials Credentials,
) error {
	secret := strings.TrimSpace(credentials["secret_key"])
	if secret == "" {
		return errors.New("Paystack secret key is required")
	}
	switch strings.ToLower(strings.TrimSpace(environment)) {
	case "test":
		if !strings.HasPrefix(secret, "sk_test_") {
			return errors.New("test environment requires a Paystack test secret key")
		}
	case "live":
		if !strings.HasPrefix(secret, "sk_live_") {
			return errors.New("live environment requires a Paystack live secret key")
		}
	default:
		return errors.New("payment environment must be test or live")
	}
	return nil
}

func (p *PaystackProvider) CheckAvailability(
	ctx context.Context,
	credentials Credentials,
) error {
	var response struct {
		Data json.RawMessage `json:"data"`
	}
	return p.request(ctx, credentials, http.MethodGet, "/balance?currency=NGN", nil, &response)
}

func (p *PaystackProvider) InitializePayment(
	ctx context.Context,
	credentials Credentials,
	request InitializeRequest,
) (*Checkout, error) {
	if request.AmountMinor <= 0 || request.Reference == "" || request.Email == "" {
		return nil, errors.New("payment amount, reference, and email are required")
	}
	if !strings.EqualFold(request.Currency, "NGN") {
		return nil, errors.New("Paystack adapter currently supports NGN only")
	}

	body := map[string]any{
		"email":     request.Email,
		"amount":    request.AmountMinor,
		"currency":  "NGN",
		"reference": request.Reference,
	}
	if request.CallbackURL != "" {
		body["callback_url"] = request.CallbackURL
	}
	if len(request.PaymentMethods) > 0 {
		body["channels"] = request.PaymentMethods
	}
	if len(request.Metadata) > 0 {
		body["metadata"] = request.Metadata
	}

	var response struct {
		Data struct {
			AuthorizationURL string `json:"authorization_url"`
			AccessCode       string `json:"access_code"`
			Reference        string `json:"reference"`
		} `json:"data"`
	}
	if err := p.request(ctx, credentials, http.MethodPost, "/transaction/initialize", body, &response); err != nil {
		return nil, err
	}
	if response.Data.AuthorizationURL == "" || response.Data.Reference != request.Reference {
		return nil, errors.New("Paystack returned an invalid checkout response")
	}
	return &Checkout{
		Reference:   response.Data.Reference,
		CheckoutURL: response.Data.AuthorizationURL,
		AccessCode:  response.Data.AccessCode,
	}, nil
}

func (p *PaystackProvider) VerifyPayment(
	ctx context.Context,
	credentials Credentials,
	reference string,
) (*Transaction, error) {
	if strings.TrimSpace(reference) == "" {
		return nil, errors.New("payment reference is required")
	}
	var response struct {
		Data paystackTransaction `json:"data"`
	}
	path := "/transaction/verify/" + url.PathEscape(reference)
	if err := p.request(ctx, credentials, http.MethodGet, path, nil, &response); err != nil {
		return nil, err
	}
	transaction, err := response.Data.normalized()
	if err != nil {
		return nil, err
	}
	if transaction.Reference != reference {
		return nil, errors.New("Paystack returned a different payment reference")
	}
	return transaction, nil
}

func (p *PaystackProvider) RetrieveTransaction(
	ctx context.Context,
	credentials Credentials,
	transactionID string,
) (*Transaction, error) {
	if strings.TrimSpace(transactionID) == "" {
		return nil, errors.New("provider transaction ID is required")
	}
	if _, err := strconv.ParseInt(transactionID, 10, 64); err != nil {
		return nil, errors.New("provider transaction ID is invalid")
	}
	var response struct {
		Data paystackTransaction `json:"data"`
	}
	path := "/transaction/" + url.PathEscape(transactionID)
	if err := p.request(ctx, credentials, http.MethodGet, path, nil, &response); err != nil {
		return nil, err
	}
	return response.Data.normalized()
}

func (p *PaystackProvider) ProcessWebhook(
	_ context.Context,
	credentials Credentials,
	request WebhookRequest,
) (*WebhookEvent, error) {
	signature := request.Headers.Get("x-paystack-signature")
	if signature == "" || len(request.Body) == 0 || len(request.Body) > maxPaystackBody {
		return nil, errors.New("Paystack webhook signature or body is invalid")
	}
	provided, err := hex.DecodeString(signature)
	if err != nil {
		return nil, errors.New("Paystack webhook signature is invalid")
	}
	mac := hmac.New(sha512.New, []byte(credentials["secret_key"]))
	_, _ = mac.Write(request.Body)
	expected := mac.Sum(nil)
	if len(provided) != len(expected) ||
		subtle.ConstantTimeCompare(provided, expected) != 1 {
		return nil, errors.New("Paystack webhook signature verification failed")
	}

	var payload struct {
		Event string              `json:"event"`
		Data  paystackTransaction `json:"data"`
	}
	if err := json.Unmarshal(request.Body, &payload); err != nil {
		return nil, errors.New("Paystack webhook payload is invalid")
	}
	status, err := normalizePaystackStatus(payload.Event, payload.Data.Status)
	if err != nil {
		return nil, err
	}
	if payload.Data.Reference == "" {
		return nil, errors.New("Paystack webhook reference is missing")
	}
	digest := sha256.Sum256(request.Body)
	return &WebhookEvent{
		ID:        hex.EncodeToString(digest[:]),
		Reference: payload.Data.Reference,
		Status:    status,
	}, nil
}

func (p *PaystackProvider) RefundPayment(
	ctx context.Context,
	credentials Credentials,
	request RefundRequest,
) (*Refund, error) {
	transactionID := strings.TrimSpace(request.ProviderTransactionID)
	if _, err := strconv.ParseInt(transactionID, 10, 64); err != nil {
		return nil, errors.New("provider transaction ID is required for a Paystack refund")
	}
	body := map[string]any{"transaction": transactionID}
	if request.AmountMinor > 0 {
		body["amount"] = request.AmountMinor
	}
	var response struct {
		Data struct {
			Status string `json:"status"`
		} `json:"data"`
	}
	if err := p.request(ctx, credentials, http.MethodPost, "/refund", body, &response); err != nil {
		return nil, err
	}
	status := StatusRefunding
	if response.Data.Status == "processed" || response.Data.Status == "success" {
		status = StatusRefunded
	}
	return &Refund{Reference: request.Reference, Status: status}, nil
}

type paystackTransaction struct {
	ID        int64     `json:"id"`
	Reference string    `json:"reference"`
	Amount    int64     `json:"amount"`
	Currency  string    `json:"currency"`
	Status    string    `json:"status"`
	Channel   string    `json:"channel"`
	PaidAt    time.Time `json:"paid_at"`
}

func (t paystackTransaction) normalized() (*Transaction, error) {
	status, err := normalizePaystackStatus("charge."+t.Status, t.Status)
	if err != nil {
		return nil, err
	}
	if t.ID <= 0 || t.Reference == "" || t.Amount <= 0 ||
		!strings.EqualFold(t.Currency, "NGN") {
		return nil, errors.New("Paystack returned incomplete transaction details")
	}
	return &Transaction{
		Reference:             t.Reference,
		ProviderTransactionID: strconv.FormatInt(t.ID, 10),
		AmountMinor:           t.Amount,
		Currency:              strings.ToUpper(t.Currency),
		Status:                status,
		PaymentMethod:         t.Channel,
		PaidAt:                t.PaidAt,
	}, nil
}

func normalizePaystackStatus(eventName, transactionStatus string) (Status, error) {
	switch {
	case eventName == "charge.success" || transactionStatus == "success":
		return StatusSuccessful, nil
	case eventName == "charge.failed" || transactionStatus == "failed":
		return StatusFailed, nil
	case transactionStatus == "abandoned":
		return StatusCancelled, nil
	case transactionStatus == "pending":
		return StatusPending, nil
	default:
		return "", ErrUnsupportedEvent
	}
}

func (p *PaystackProvider) request(
	ctx context.Context,
	credentials Credentials,
	method, path string,
	requestBody any,
	responseBody any,
) error {
	var body io.Reader
	if requestBody != nil {
		encoded, err := json.Marshal(requestBody)
		if err != nil {
			return fmt.Errorf("encode Paystack request: %w", err)
		}
		body = bytes.NewReader(encoded)
	}
	request, err := http.NewRequestWithContext(
		ctx,
		method,
		p.baseURL+path,
		body,
	)
	if err != nil {
		return errors.New("create Paystack request")
	}
	request.Header.Set("Authorization", "Bearer "+credentials["secret_key"])
	request.Header.Set("Accept", "application/json")
	if requestBody != nil {
		request.Header.Set("Content-Type", "application/json")
	}

	response, err := p.client.Do(request)
	if err != nil {
		return errors.New("Paystack request failed")
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("Paystack returned HTTP status %d", response.StatusCode)
	}
	payload, err := io.ReadAll(io.LimitReader(response.Body, maxPaystackBody+1))
	if err != nil || len(payload) > maxPaystackBody {
		return errors.New("Paystack response is invalid")
	}
	var envelope struct {
		Status bool `json:"status"`
	}
	if err := json.Unmarshal(payload, &envelope); err != nil || !envelope.Status {
		return errors.New("Paystack returned an invalid response")
	}
	if responseBody == nil {
		return nil
	}
	return json.Unmarshal(payload, responseBody)
}
