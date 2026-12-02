package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"campuscore/internal/middleware"
	"campuscore/internal/models"
	"campuscore/internal/services"
)

const (
	attendanceRoleAdmin    = "admin"
	attendanceRoleStudent  = "student"
	attendanceRoleLecturer = "lecturer"
)

type AttendanceHandler struct {
	service *services.AttendanceService
}

func NewAttendanceHandler(
	service *services.AttendanceService,
) *AttendanceHandler {
	return &AttendanceHandler{
		service: service,
	}
}

// MarkAttendance handles attendance creation.
func (h *AttendanceHandler) MarkAttendance(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if middleware.CurrentUserRole(r) != attendanceRoleAdmin {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	var record models.Attendance
	record.InstitutionID = middleware.CurrentInstitutionID(r)

	if err := json.NewDecoder(r.Body).Decode(&record); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.service.MarkAttendance(&record); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(record); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// GetAttendance returns a single attendance record.
func (h *AttendanceHandler) GetAttendance(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid attendance id", http.StatusBadRequest)
		return
	}

	institutionID := middleware.CurrentInstitutionID(r)
	record, err := h.service.GetAttendance(institutionID, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	if record == nil {
		http.Error(w, "Attendance record not found", http.StatusNotFound)
		return
	}

	userID := middleware.CurrentUserID(r)
	switch middleware.CurrentUserRole(r) {
	case attendanceRoleStudent:
		if userID == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		if record.StudentID != userID {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
	case attendanceRoleLecturer:
		if userID == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		if record.LecturerID != userID {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
	case attendanceRoleAdmin:
	default:
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(record); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// ListAttendance returns all attendance records.
func (h *AttendanceHandler) ListAttendance(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if middleware.CurrentUserRole(r) != attendanceRoleAdmin {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	page, err := parsePageRequest(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	records, err := h.service.ListAttendancePage(r.Context(), middleware.CurrentInstitutionID(r), page)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := writePage(w, r, records); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// ListStudentAttendance returns attendance for a student.
func (h *AttendanceHandler) ListStudentAttendance(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	studentID := r.URL.Query().Get("student_id")
	switch middleware.CurrentUserRole(r) {
	case attendanceRoleStudent:
		authenticatedStudentID := middleware.CurrentUserID(r)

		if authenticatedStudentID == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		if studentID == "" {
			studentID = authenticatedStudentID
		} else if studentID != authenticatedStudentID {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
	case attendanceRoleAdmin:
		if studentID == "" {
			http.Error(w, "student_id is required", http.StatusBadRequest)
			return
		}
	default:
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	page, err := parsePageRequest(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	records, err := h.service.ListStudentAttendancePage(
		r.Context(),
		middleware.CurrentInstitutionID(r),
		studentID,
		page,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := writePage(w, r, records); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// ListCourseAttendance returns attendance for a course.
func (h *AttendanceHandler) ListCourseAttendance(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if middleware.CurrentUserRole(r) != attendanceRoleAdmin {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	courseCode := r.URL.Query().Get("course_code")

	page, err := parsePageRequest(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	records, err := h.service.ListCourseAttendancePage(
		r.Context(),
		middleware.CurrentInstitutionID(r),
		courseCode,
		page,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := writePage(w, r, records); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// ListLecturerAttendance returns attendance recorded by a lecturer.
func (h *AttendanceHandler) ListLecturerAttendance(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	lecturerID := r.URL.Query().Get("lecturer_id")
	switch middleware.CurrentUserRole(r) {
	case attendanceRoleLecturer:
		authenticatedLecturerID := middleware.CurrentUserID(r)
		if authenticatedLecturerID == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if lecturerID == "" {
			lecturerID = authenticatedLecturerID
		} else if lecturerID != authenticatedLecturerID {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
	case attendanceRoleAdmin:
		if lecturerID == "" {
			http.Error(w, "lecturer_id is required", http.StatusBadRequest)
			return
		}
	default:
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	page, err := parsePageRequest(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	records, err := h.service.ListLecturerAttendancePage(
		r.Context(),
		middleware.CurrentInstitutionID(r),
		lecturerID,
		page,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := writePage(w, r, records); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// UpdateAttendance updates an attendance record.
func (h *AttendanceHandler) UpdateAttendance(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodPut {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if middleware.CurrentUserRole(r) != attendanceRoleAdmin {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	var record models.Attendance
	record.InstitutionID = middleware.CurrentInstitutionID(r)

	if err := json.NewDecoder(r.Body).Decode(&record); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.service.UpdateAttendance(&record); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(record); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// DeleteAttendance removes an attendance record.
func (h *AttendanceHandler) DeleteAttendance(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid attendance id", http.StatusBadRequest)
		return
	}

	if err := h.service.DeleteAttendance(middleware.CurrentInstitutionID(r), id); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
