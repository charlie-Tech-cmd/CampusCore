package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"campuscore/internal/middleware"
	"campuscore/internal/payments"
	"campuscore/internal/services"
)

// PaymentHandler handles payment requests.
type PaymentHandler struct {
	paymentService PaymentService
	gatewayService PaymentGatewayService
}

// NewPaymentHandler creates a PaymentHandler.
func NewPaymentHandler(paymentService PaymentService, gatewayServices ...PaymentGatewayService) *PaymentHandler {
	handler := &PaymentHandler{
		paymentService: paymentService,
	}
	if len(gatewayServices) > 0 {
		handler.gatewayService = gatewayServices[0]
	}
	return handler
}

// PaymentRequest represents a payment request.
type PaymentRequest struct {
	Reference string `json:"reference"`
}

// VerifyPayment validates and records a payment.
func (h *PaymentHandler) VerifyPayment(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	var req PaymentRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	err := h.paymentService.ProcessPayment(
		r.Context(),
		req.Reference,
	)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, services.ErrPaymentVerifierUnavailable) {
			status = http.StatusServiceUnavailable
		}
		w.WriteHeader(status)

		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
		})
		return
	}

	w.WriteHeader(http.StatusCreated)

	_ = json.NewEncoder(w).Encode(map[string]string{
		"message": "payment recorded successfully",
	})
}

type InitializePaymentRequest struct {
	InvoiceNumber  string `json:"invoice_number"`
	StudentID      string `json:"student_id"`
	FeeType        string `json:"fee_type"`
	Session        string `json:"session"`
	Currency       string `json:"currency"`
	IdempotencyKey string `json:"idempotency_key"`
	Email          string `json:"email"`
	CallbackURL    string `json:"callback_url"`
	AmountMinor    int64  `json:"amount_minor"`
}

func (h *PaymentHandler) Initialize(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}
	if h.gatewayService == nil {
		http.Error(w, `{"error":"payment gateway is not configured"}`, http.StatusServiceUnavailable)
		return
	}
	var req InitializePaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}
	institutionID := middleware.CurrentInstitutionID(r)
	if institutionID == 0 {
		http.Error(w, `{"error":"institution context is required"}`, http.StatusForbidden)
		return
	}
	if middleware.CurrentUserRole(r) == "student" {
		req.StudentID = middleware.CurrentUserID(r)
	}
	result, err := h.gatewayService.Initialize(
		r.Context(),
		institutionID,
		req.StudentID,
		req.InvoiceNumber,
		req.FeeType,
		req.Session,
		req.Currency,
		req.IdempotencyKey,
		req.Email,
		req.CallbackURL,
		req.AmountMinor,
	)
	if err != nil {
		http.Error(w, `{"error":"`+strings.ReplaceAll(err.Error(), `"`, `'`)+`"}`, http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(result)
}

func (h *PaymentHandler) Webhook(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}
	if h.gatewayService == nil {
		http.Error(w, `{"error":"payment gateway is not configured"}`, http.StatusServiceUnavailable)
		return
	}
	r.Body = io.NopCloser(io.LimitReader(r.Body, 1<<20))
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, `{"error":"invalid webhook body"}`, http.StatusBadRequest)
		return
	}
	institutionID := middleware.CurrentInstitutionID(r)
	if institutionID == 0 {
		http.Error(w, `{"error":"institution context is required"}`, http.StatusForbidden)
		return
	}
	err = h.gatewayService.ProcessWebhook(
		r.Context(),
		institutionID,
		payments.WebhookRequest{Headers: r.Header, Body: body},
	)
	if err != nil {
		http.Error(w, `{"error":"webhook rejected"}`, http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{"message": "webhook processed"})
}

func (h *PaymentHandler) ConfigStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodGet {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}
	if h.gatewayService == nil {
		http.Error(w, `{"error":"payment gateway is not configured"}`, http.StatusServiceUnavailable)
		return
	}
	institutionID := middleware.CurrentInstitutionID(r)
	status, err := h.gatewayService.GetStatus(institutionID)
	if err != nil {
		http.Error(w, `{"error":"payment configuration unavailable"}`, http.StatusInternalServerError)
		return
	}
	_ = json.NewEncoder(w).Encode(status)
}

func (h *PaymentHandler) SaveConfig(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPut {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}
	if h.gatewayService == nil {
		http.Error(w, `{"error":"payment gateway is not configured"}`, http.StatusServiceUnavailable)
		return
	}
	var req services.PaymentConfigRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}
	institutionID := middleware.CurrentInstitutionID(r)
	actorID, _ := r.Context().Value(middleware.UserIDContextKey).(string)
	status, err := h.gatewayService.SaveConfig(institutionID, actorID, req)
	if err != nil {
		http.Error(w, `{"error":"`+strings.ReplaceAll(err.Error(), `"`, `'`)+`"}`, http.StatusBadRequest)
		return
	}
	_ = json.NewEncoder(w).Encode(status)
}

func (h *PaymentHandler) TestConnection(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}
	if h.gatewayService == nil {
		http.Error(w, `{"error":"payment gateway is not configured"}`, http.StatusServiceUnavailable)
		return
	}
	institutionID := middleware.CurrentInstitutionID(r)
	if err := h.gatewayService.TestConnection(institutionID); err != nil {
		http.Error(w, `{"error":"connection test failed"}`, http.StatusBadGateway)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "available"})
}

type RefundPaymentRequest struct {
	Reference      string `json:"reference"`
	AmountMinor    int64  `json:"amount_minor"`
	IdempotencyKey string `json:"idempotency_key"`
}

func (h *PaymentHandler) Refund(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}
	if h.gatewayService == nil {
		http.Error(w, `{"error":"payment gateway is not configured"}`, http.StatusServiceUnavailable)
		return
	}
	var req RefundPaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}
	institutionID := middleware.CurrentInstitutionID(r)
	err := h.gatewayService.Refund(
		r.Context(),
		institutionID,
		req.Reference,
		req.AmountMinor,
		req.IdempotencyKey,
	)
	if err != nil {
		http.Error(w, `{"error":"refund rejected"}`, http.StatusBadRequest)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "refund submitted"})
}
