package api

import (
	"encoding/json"
	"errors"
	"mime"
	"net/http"
	"strconv"
	"strings"

	"campuscore/internal/middleware"
	"campuscore/internal/models"
	"campuscore/internal/services"
)

const admissionRequestMaxBytes = 1 << 20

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
		"application_no": application.ApplicationNo,
		"status":         string(application.Status),
	})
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

func writeAdmissionError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, models.ErrInvalidAdmission), errors.Is(err, models.ErrAdmissionReferencesInvalid):
		status = http.StatusBadRequest
	case errors.Is(err, models.ErrAdmissionAlreadyExists),
		errors.Is(err, models.ErrAdmissionAlreadyReviewed),
		errors.Is(err, models.ErrAdmissionNotApproved),
		errors.Is(err, models.ErrAdmissionStudentNotFound):
		status = http.StatusConflict
	case errors.Is(err, models.ErrAdmissionNotFound):
		status = http.StatusNotFound
	}
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
