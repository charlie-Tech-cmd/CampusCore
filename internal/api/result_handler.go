package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"campuscore/internal/middleware"
	"campuscore/internal/models"
)

type ResultService interface {
	SubmitResult(*models.Result) error
	GetStudentResults(institutionID int64, studentID string) ([]models.Result, error)
	GetCourseResults(institutionID int64, courseCode string) ([]models.Result, error)
	GetStudentResultsPage(context.Context, int64, string, models.PageRequest) (models.PageResult[models.Result], error)
	GetCourseResultsPage(context.Context, int64, string, models.PageRequest) (models.PageResult[models.Result], error)
	UpdateResult(*models.Result) error
	DeleteResult(institutionID int64, id int) error
}

type ResultHandler struct {
	service ResultService
}

func NewResultHandler(service ResultService) *ResultHandler {
	return &ResultHandler{
		service: service,
	}
}

func (h *ResultHandler) Submit(w http.ResponseWriter, r *http.Request) {
	var result models.Result
	result.InstitutionID = middleware.CurrentInstitutionID(r)

	if err := json.NewDecoder(r.Body).Decode(&result); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.service.SubmitResult(&result); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *ResultHandler) StudentResults(w http.ResponseWriter, r *http.Request) {

	studentID := middleware.CurrentUserID(r)

	if studentID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	page, err := parsePageRequest(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	results, err := h.service.GetStudentResultsPage(
		r.Context(),
		middleware.CurrentInstitutionID(r),
		studentID,
		page,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := writePage(w, r, results); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *ResultHandler) CourseResults(w http.ResponseWriter, r *http.Request) {
	courseCode := r.URL.Query().Get("course_code")

	page, err := parsePageRequest(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	results, err := h.service.GetCourseResultsPage(
		r.Context(),
		middleware.CurrentInstitutionID(r),
		courseCode,
		page,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := writePage(w, r, results); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *ResultHandler) Update(w http.ResponseWriter, r *http.Request) {
	var result models.Result
	result.InstitutionID = middleware.CurrentInstitutionID(r)

	if err := json.NewDecoder(r.Body).Decode(&result); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.service.UpdateResult(&result); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *ResultHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	if err := h.service.DeleteResult(middleware.CurrentInstitutionID(r), id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
