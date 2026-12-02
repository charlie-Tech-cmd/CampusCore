package api

import (
	"context"
	"encoding/json"
	"errors"
	"html/template"
	"io"
	"log"
	"mime"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"campuscore/internal/middleware"
	"campuscore/internal/models"
	"campuscore/internal/services"
)

const admissionRequestMaxBytes = 1 << 20
const admissionMultipartOverhead = 1 << 20

var admissionOfferForm = template.Must(template.New("admission-offer").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><title>Accept admission offer</title>
<h1>Accept admission offer</h1>
<form method="post" action="/admission/offer/accept">
<input type="hidden" name="token" value="{{.}}">
<button type="submit">Accept offer</button>
</form></html>`))

var admissionActivationForm = template.Must(template.New("admission-activation").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><title>Activate student account</title>
<h1>Activate student account</h1>
<form method="post" action="/admission/account/activate">
<input type="hidden" name="token" value="{{.}}">
<label>New password <input type="password" name="password" minlength="12" required></label>
<label>Confirm password <input type="password" name="confirm_password" minlength="12" required></label>
<button type="submit">Activate account</button>
</form></html>`))

type AdmissionHandler struct {
	service *services.AdmissionService
}

func NewAdmissionHandler(service *services.AdmissionService) *AdmissionHandler {
	return &AdmissionHandler{service: service}
}

func (h *AdmissionHandler) SubmitApplication(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	var application models.AdmissionApplication
	r.Body = http.MaxBytesReader(w, r.Body, admissionRequestMaxBytes)
	if err := json.NewDecoder(r.Body).Decode(&application); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	application.InstitutionID = middleware.CurrentInstitutionID(r)

	if err := h.service.SubmitApplication(&application); err != nil {
		writeAdmissionError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{
		"application_no":         application.ApplicationNo,
		"applicant_access_token": application.PortalAccessToken,
		"status":                 string(application.Status),
	})
}

func (h *AdmissionHandler) UploadDocument(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, services.MaxAdmissionDocumentSize+admissionMultipartOverhead)
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid or oversized document upload"})
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "document file is required"})
		return
	}
	defer file.Close()

	contents, err := io.ReadAll(io.LimitReader(file, services.MaxAdmissionDocumentSize+1))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "could not read document"})
		return
	}
	if len(contents) == 0 || int64(len(contents)) > services.MaxAdmissionDocumentSize {
		writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "document must be between 1 byte and 5 MB"})
		return
	}
	mediaType := http.DetectContentType(contents)
	if !supportedAdmissionDocumentMediaType(mediaType) {
		writeJSON(w, http.StatusUnsupportedMediaType, map[string]string{"error": "only PDF, JPEG, and PNG documents are accepted"})
		return
	}
	name := filepath.Base(strings.TrimSpace(header.Filename))
	if name == "." || name == "" || strings.ContainsAny(name, "\r\n") {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid document filename"})
		return
	}
	document := &models.AdmissionDocument{
		ApplicationNo: r.FormValue("application_no"),
		DocumentType:  strings.TrimSpace(r.FormValue("document_type")),
		FileName:      name,
		MediaType:     mediaType,
		FileSize:      int64(len(contents)),
		Contents:      contents,
	}
	token := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
	if token == "" || token == strings.TrimSpace(r.Header.Get("Authorization")) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "applicant bearer token is required"})
		return
	}
	if err := h.service.UploadDocument(middleware.CurrentInstitutionID(r), token, document); err != nil {
		writeAdmissionError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"id": document.ID, "sha256": document.SHA256, "verification_status": "pending",
	})
}

func (h *AdmissionHandler) ListDocuments(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	documents, err := h.service.ListDocuments(
		middleware.CurrentInstitutionID(r),
		r.URL.Query().Get("application_no"),
	)
	if err != nil {
		writeAdmissionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, documents)
}

func (h *AdmissionHandler) DownloadDocument(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	documentID, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if err != nil || documentID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "valid document ID is required"})
		return
	}
	document, err := h.service.GetDocument(middleware.CurrentInstitutionID(r), documentID)
	if err != nil {
		writeAdmissionError(w, err)
		return
	}
	disposition := mime.FormatMediaType("attachment", map[string]string{"filename": document.FileName})
	w.Header().Set("Content-Type", document.MediaType)
	w.Header().Set("Content-Disposition", disposition)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Length", strconv.Itoa(len(document.Contents)))
	_, _ = w.Write(document.Contents)
}

func (h *AdmissionHandler) VerifyDocument(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	var request struct {
		DocumentID int64  `json:"document_id"`
		Status     string `json:"status"`
		Note       string `json:"note"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, admissionRequestMaxBytes)
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	if err := h.service.ReviewDocument(
		middleware.CurrentInstitutionID(r),
		request.DocumentID,
		middleware.CurrentUserID(r),
		request.Status,
		request.Note,
	); err != nil {
		writeAdmissionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": request.Status})
}

func (h *AdmissionHandler) IssueOffer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	var request admissionReviewRequest
	r.Body = http.MaxBytesReader(w, r.Body, admissionRequestMaxBytes)
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	if err := h.service.IssueOffer(
		ctx, middleware.CurrentInstitutionID(r), request.ApplicationNo,
		middleware.CurrentUserID(r), request.Note,
	); err != nil {
		writeAdmissionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": string(models.AdmissionOffered)})
}

func (h *AdmissionHandler) AcceptOffer(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		renderAdmissionForm(w, r, admissionOfferForm)
		return
	}
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	var request struct {
		Token string `json:"token"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, admissionRequestMaxBytes)
	formSubmission := isAdmissionFormRequest(r)
	if formSubmission {
		if err := r.ParseForm(); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
			return
		}
		request.Token = r.Form.Get("token")
	} else if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	status, err := h.service.AcceptOffer(ctx, middleware.CurrentInstitutionID(r), request.Token)
	if err != nil {
		writeAdmissionError(w, err)
		return
	}
	if formSubmission {
		message := "Your admission offer has been accepted."
		if status == models.AdmissionEnrolled {
			message = "Your offer was accepted and your existing student account is enrolled."
		}
		writeAdmissionPage(w, "Offer accepted", message)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": string(status)})
}

func (h *AdmissionHandler) ActivateAccount(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		renderAdmissionForm(w, r, admissionActivationForm)
		return
	}
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	var request struct {
		Token           string `json:"token"`
		Password        string `json:"password"`
		ConfirmPassword string `json:"confirm_password"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, admissionRequestMaxBytes)
	formSubmission := isAdmissionFormRequest(r)
	if formSubmission {
		if err := r.ParseForm(); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
			return
		}
		request.Token = r.Form.Get("token")
		request.Password = r.Form.Get("password")
		request.ConfirmPassword = r.Form.Get("confirm_password")
		if request.Password != request.ConfirmPassword {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "passwords do not match"})
			return
		}
	} else if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	if err := h.service.ActivateStudent(
		middleware.CurrentInstitutionID(r),
		request.Token,
		request.Password,
	); err != nil {
		writeAdmissionError(w, err)
		return
	}
	if formSubmission {
		writeAdmissionPage(w, "Account activated", "Your student account is active. You can now sign in.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": string(models.AdmissionEnrolled)})
}

func renderAdmissionForm(w http.ResponseWriter, r *http.Request, page *template.Template) {
	token := strings.TrimSpace(r.URL.Query().Get("token"))
	if token == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "token is required"})
		return
	}
	setAdmissionPageHeaders(w)
	if err := page.Execute(w, token); err != nil {
		log.Printf("ADMISSION: failed to render token form: %v", err)
	}
}

func writeAdmissionPage(w http.ResponseWriter, title, message string) {
	setAdmissionPageHeaders(w)
	if _, err := io.WriteString(w, "<!doctype html><html lang=\"en\"><meta charset=\"utf-8\"><title>"+
		template.HTMLEscapeString(title)+"</title><h1>"+template.HTMLEscapeString(title)+
		"</h1><p>"+template.HTMLEscapeString(message)+"</p></html>"); err != nil {
		log.Printf("ADMISSION: failed to write token form response: %v", err)
	}
}

func setAdmissionPageHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
}

func isAdmissionFormRequest(r *http.Request) bool {
	contentType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	return strings.EqualFold(contentType, "application/x-www-form-urlencoded")
}

func (h *AdmissionHandler) ResendActivation(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	var request admissionReviewRequest
	r.Body = http.MaxBytesReader(w, r.Body, admissionRequestMaxBytes)
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	if err := h.service.ResendActivation(
		ctx, middleware.CurrentInstitutionID(r), request.ApplicationNo,
		middleware.CurrentUserID(r), request.Note,
	); err != nil {
		writeAdmissionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "activation_sent"})
}

func (h *AdmissionHandler) ListApplications(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	limit, err := parseAdmissionQueryInt(r, "limit", 0)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "limit must be an integer"})
		return
	}
	offset, err := parseAdmissionQueryInt(r, "offset", 0)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "offset must be an integer"})
		return
	}
	applications, err := h.service.ListApplications(
		middleware.CurrentInstitutionID(r),
		limit,
		offset,
	)
	if err != nil {
		writeAdmissionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, applications)
}

func (h *AdmissionHandler) GetApplication(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	number := r.URL.Query().Get("application_no")
	application, err := h.service.GetApplication(middleware.CurrentInstitutionID(r), number)
	if err != nil {
		writeAdmissionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, application)
}

func (h *AdmissionHandler) ApproveApplication(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	var request admissionReviewRequest
	r.Body = http.MaxBytesReader(w, r.Body, admissionRequestMaxBytes)
	if err := decodeAdmissionReviewRequest(r, &request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	if err := h.service.ApproveApplication(
		middleware.CurrentInstitutionID(r),
		request.ApplicationNo,
		middleware.CurrentUserID(r),
		request.Note,
	); err != nil {
		writeAdmissionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": string(models.AdmissionApproved)})
}

func (h *AdmissionHandler) RejectApplication(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	var request admissionReviewRequest
	r.Body = http.MaxBytesReader(w, r.Body, admissionRequestMaxBytes)
	if err := decodeAdmissionReviewRequest(r, &request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	if err := h.service.RejectApplication(
		middleware.CurrentInstitutionID(r),
		request.ApplicationNo,
		middleware.CurrentUserID(r),
		request.Note,
	); err != nil {
		writeAdmissionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": string(models.AdmissionRejected)})
}

func (h *AdmissionHandler) EnrollApplication(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	var request admissionEnrollmentRequest
	r.Body = http.MaxBytesReader(w, r.Body, admissionRequestMaxBytes)
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	if err := h.service.EnrollApplication(
		middleware.CurrentInstitutionID(r),
		request.ApplicationNo,
		middleware.CurrentUserID(r),
		request.StudentID,
		request.Note,
	); err != nil {
		writeAdmissionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": string(models.AdmissionEnrolled)})
}

type admissionReviewRequest struct {
	ApplicationNo string `json:"application_no"`
	Note          string `json:"note"`
}

type admissionEnrollmentRequest struct {
	ApplicationNo string `json:"application_no"`
	StudentID     string `json:"student_id"`
	Note          string `json:"note"`
}

func decodeAdmissionReviewRequest(r *http.Request, request *admissionReviewRequest) error {
	contentType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if strings.EqualFold(contentType, "application/x-www-form-urlencoded") {
		if err := r.ParseForm(); err != nil {
			return err
		}
		request.ApplicationNo = r.Form.Get("application_no")
		request.Note = r.Form.Get("note")
		return nil
	}
	return json.NewDecoder(r.Body).Decode(request)
}

func parseAdmissionQueryInt(r *http.Request, key string, fallback int) (int, error) {
	value := r.URL.Query().Get(key)
	if value == "" {
		return fallback, nil
	}
	return strconv.Atoi(value)
}

func supportedAdmissionDocumentMediaType(mediaType string) bool {
	switch mediaType {
	case "application/pdf", "image/jpeg", "image/png":
		return true
	default:
		return false
	}
}

func writeAdmissionError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, models.ErrInvalidAdmission), errors.Is(err, models.ErrAdmissionReferencesInvalid):
		status = http.StatusBadRequest
	case errors.Is(err, models.ErrAdmissionAlreadyExists),
		errors.Is(err, models.ErrAdmissionAlreadyReviewed),
		errors.Is(err, models.ErrAdmissionNotApproved),
		errors.Is(err, models.ErrAdmissionStudentNotFound),
		errors.Is(err, models.ErrAdmissionActivationNotPending),
		errors.Is(err, models.ErrAdmissionAccountConflict),
		errors.Is(err, models.ErrAdmissionOfferNotReady):
		status = http.StatusConflict
	case errors.Is(err, models.ErrAdmissionNotFound), errors.Is(err, models.ErrAdmissionDocumentNotFound):
		status = http.StatusNotFound
	case errors.Is(err, models.ErrAdmissionOfferTokenInvalid),
		errors.Is(err, models.ErrAdmissionActivationTokenInvalid),
		errors.Is(err, models.ErrAdmissionPortalTokenInvalid):
		status = http.StatusUnauthorized
	}
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
