package api

import (
	"encoding/json"
	"net/http"

	"campuscore/internal/middleware"
	"campuscore/internal/models"
	"campuscore/internal/services"
)

// UserHandler handles user profile requests.
type UserHandler struct {
	service *services.UserService
}

// NewUserHandler creates a new UserHandler.
func NewUserHandler(
	service *services.UserService,
) *UserHandler {
	return &UserHandler{
		service: service,
	}
}

// GetProfile returns a user's profile.
func (h *UserHandler) GetProfile(
	w http.ResponseWriter,
	r *http.Request,
) {
	userID := middleware.CurrentUserID(r)
	if userID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	institutionID := middleware.CurrentInstitutionID(r)
	if institutionID <= 0 {
		http.Error(w, "institution context is required", http.StatusNotFound)
		return
	}

	profile, err := h.service.GetProfile(institutionID, userID)
	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)
		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(profile)
}

type profileUpdateRequest struct {
	Surname    string `json:"surname"`
	FirstName  string `json:"first_name"`
	MiddleName string `json:"middle_name"`
	Email      string `json:"email"`
	Phone      string `json:"phone"`
}

// UpdateProfile updates a user's profile.
func (h *UserHandler) UpdateProfile(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodPut {
		http.Error(
			w,
			"method not allowed",
			http.StatusMethodNotAllowed,
		)
		return
	}

	userID := middleware.CurrentUserID(r)
	if userID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var request profileUpdateRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(
			w,
			"invalid request body",
			http.StatusBadRequest,
		)
		return
	}

	user := models.User{
		ID:            userID,
		InstitutionID: middleware.CurrentInstitutionID(r),
		Surname:       request.Surname,
		FirstName:     request.FirstName,
		MiddleName:    request.MiddleName,
		Email:         request.Email,
		Phone:         request.Phone,
	}

	if err := h.service.UpdateProfile(&user); err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)
		return
	}

	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(map[string]string{
		"message": "profile updated successfully",
	})
}
