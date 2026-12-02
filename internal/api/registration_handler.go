package api

import (
	"encoding/json"
	"net/http"

	"campuscore/internal/middleware"
	"campuscore/internal/models"
)

type RegistrationService interface {
	RegisterCourse(
		institutionID int64,
		studentID string,
		courseCode string,
		session string,
		semester string,
	) error

	GetStudentCourses(
		institutionID int64,
		studentID string,
	) ([]models.Enrollment, error)

	DropCourse(
		institutionID int64,
		studentID string,
		courseCode string,
		session string,
		semester string,
	) error
}

type RegistrationHandler struct {
	service RegistrationService
}

func (h *RegistrationHandler) authenticatedStudentID(
	w http.ResponseWriter,
	r *http.Request,
) (string, bool) {
	studentID := middleware.CurrentUserID(r)
	if studentID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return "", false
	}
	if middleware.CurrentUserRole(r) != "student" {
		http.Error(w, "student role required", http.StatusForbidden)
		return "", false
	}
	return studentID, true
}

func NewRegistrationHandler(service RegistrationService) *RegistrationHandler {
	return &RegistrationHandler{
		service: service,
	}
}

func (h *RegistrationHandler) DropCourse(
	w http.ResponseWriter,
	r *http.Request,
) {

	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	studentID, ok := h.authenticatedStudentID(w, r)
	if !ok {
		return
	}

	courseCode := r.URL.Query().Get("course")

	session := r.URL.Query().Get("session")
	semester := r.URL.Query().Get("semester")

	if courseCode == "" {
		http.Error(w, "missing course code", http.StatusBadRequest)
		return
	}

	if session == "" || semester == "" {
		http.Error(w, "missing session or semester", http.StatusBadRequest)
		return
	}

	err := h.service.DropCourse(
		middleware.CurrentInstitutionID(r),
		studentID,
		courseCode,
		session,
		semester,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]string{
		"message": "course dropped successfully",
	})
}

type RegisterCourseRequest struct {
	CourseCode string `json:"course_code"`
	Session    string `json:"session"`
	Semester   string `json:"semester"`
}

type RegisterCourseResponse struct {
	Message string `json:"message"`
}

func (h *RegistrationHandler) RegisterCourse(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	studentID, ok := h.authenticatedStudentID(w, r)
	if !ok {
		return
	}

	var req RegisterCourseRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	err := h.service.RegisterCourse(
		middleware.CurrentInstitutionID(r),
		studentID,
		req.CourseCode,
		req.Session,
		req.Semester,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(RegisterCourseResponse{
		Message: "course registered successfully",
	})
}

func (h *RegistrationHandler) GetStudentCourses(
	w http.ResponseWriter,
	r *http.Request,
) {

	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	studentID, ok := h.authenticatedStudentID(w, r)
	if !ok {
		return
	}

	courses, err := h.service.GetStudentCourses(middleware.CurrentInstitutionID(r), studentID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(courses)
}
