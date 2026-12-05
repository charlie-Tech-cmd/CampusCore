package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"

	"campuscore/internal/middleware"
	"campuscore/internal/models"
	"campuscore/internal/payments"
	"campuscore/internal/services"
)

// PaymentHandler handles payment requests.
type PaymentHandler struct {
	paymentService PaymentService
	gatewayService PaymentGatewayService
	students       paymentStudentLookup
	invoices       paymentInvoiceLookup
}

type paymentStudentLookup interface {
	GetProfile(institutionID int64, id string) (*models.User, error)
}

type paymentInvoiceLookup interface {
	FindInvoiceByNumber(institutionID int64, invoiceNumber string) (*models.Invoice, error)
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

// NewPaymentHandlerWithOwnership creates a payment handler with tenant-scoped ownership lookups.
func NewPaymentHandlerWithOwnership(
	paymentService PaymentService,
	gatewayService PaymentGatewayService,
	students paymentStudentLookup,
	invoices paymentInvoiceLookup,
) *PaymentHandler {
	return &PaymentHandler{
		paymentService: paymentService,
		gatewayService: gatewayService,
		students:       students,
		invoices:       invoices,
	}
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
	if h.students == nil {
		http.Error(w, `{"error":"payment ownership validation is unavailable"}`, http.StatusServiceUnavailable)
		return
	}
	student, err := h.students.GetProfile(institutionID, req.StudentID)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			log.Printf("payment student ownership lookup failed: %v", err)
			http.Error(w, `{"error":"payment ownership validation is unavailable"}`, http.StatusServiceUnavailable)
			return
		}
		http.Error(w, `{"error":"student is not available in this institution"}`, http.StatusBadRequest)
		return
	}
	if student == nil || student.ID != req.StudentID ||
		student.InstitutionID != institutionID || student.Role != models.RoleStudent {
		http.Error(w, `{"error":"student is not available in this institution"}`, http.StatusBadRequest)
		return
	}
	if invoiceNumber := strings.TrimSpace(req.InvoiceNumber); invoiceNumber != "" {
		if h.invoices == nil {
			http.Error(w, `{"error":"invoice ownership validation is unavailable"}`, http.StatusServiceUnavailable)
			return
		}
		invoice, err := h.invoices.FindInvoiceByNumber(institutionID, invoiceNumber)
		if err != nil {
			if !errors.Is(err, sql.ErrNoRows) {
				log.Printf("payment invoice ownership lookup failed: %v", err)
				http.Error(w, `{"error":"invoice ownership validation is unavailable"}`, http.StatusServiceUnavailable)
				return
			}
			http.Error(w, `{"error":"invoice is not available for this student and institution"}`, http.StatusBadRequest)
			return
		}
		if invoice == nil || invoice.InstitutionID != institutionID ||
			!strings.EqualFold(invoice.OwnerType, "student") ||
			strings.TrimSpace(invoice.OwnerID) != strings.TrimSpace(req.StudentID) {
			http.Error(w, `{"error":"invoice is not available for this student and institution"}`, http.StatusBadRequest)
			return
		}
	}
	if strings.TrimSpace(req.IdempotencyKey) == "" {
		http.Error(w, `{"error":"idempotency_key is required"}`, http.StatusBadRequest)
		return
	}
	if req.AmountMinor <= 0 {
		http.Error(w, `{"error":"payment amount must be greater than zero"}`, http.StatusBadRequest)
		return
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
