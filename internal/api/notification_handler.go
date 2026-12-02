package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"campuscore/internal/middleware"
	"campuscore/internal/models"
	"campuscore/internal/services"
)

type notificationService interface {
	ListForUser(int64, string) ([]models.Notification, error)
	ListForUserPage(context.Context, int64, string, models.PageRequest) (models.PageResult[models.Notification], error)
	MarkAsRead(int64, string, int) error
	MarkAllAsRead(int64, string) error
	ListChannelConfigs(int64) ([]models.NotificationChannelConfig, error)
	SaveChannelConfig(int64, string, services.NotificationChannelRequest) error
	ListTemplates(int64) ([]models.NotificationTemplate, error)
	SaveTemplate(int64, string, services.NotificationTemplateRequest) error
	ListDeadLetters(int64) ([]models.NotificationDeliveryStatus, error)
	RetryDeadLetter(int64, int64) error
}

type NotificationHandler struct {
	service notificationService
}

func NewNotificationHandler(service notificationService) *NotificationHandler {
	return &NotificationHandler{service: service}
}

func (h *NotificationHandler) List(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	page, err := parsePageRequest(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	notifications, err := h.service.ListForUserPage(
		r.Context(),
		middleware.CurrentInstitutionID(r),
		middleware.CurrentUserID(r),
		page,
	)
	if err != nil {
		http.Error(w, "notifications unavailable", http.StatusInternalServerError)
		return
	}
	if err := writePage(w, r, notifications); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *NotificationHandler) MarkAsRead(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil || id <= 0 {
		http.Error(w, "valid notification ID is required", http.StatusBadRequest)
		return
	}
	if err := h.service.MarkAsRead(
		middleware.CurrentInstitutionID(r),
		middleware.CurrentUserID(r),
		id,
	); err != nil {
		http.Error(w, "notification could not be updated", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *NotificationHandler) MarkAllAsRead(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := h.service.MarkAllAsRead(
		middleware.CurrentInstitutionID(r),
		middleware.CurrentUserID(r),
	); err != nil {
		http.Error(w, "notifications could not be updated", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *NotificationHandler) Channels(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		configs, err := h.service.ListChannelConfigs(middleware.CurrentInstitutionID(r))
		if err != nil {
			http.Error(w, "notification settings unavailable", http.StatusInternalServerError)
			return
		}
		writeNotificationJSON(w, http.StatusOK, configs)
	case http.MethodPut:
		var request services.NotificationChannelRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&request); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}
		if err := h.service.SaveChannelConfig(
			middleware.CurrentInstitutionID(r),
			middleware.CurrentUserID(r),
			request,
		); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *NotificationHandler) Templates(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		templates, err := h.service.ListTemplates(middleware.CurrentInstitutionID(r))
		if err != nil {
			http.Error(w, "notification templates unavailable", http.StatusInternalServerError)
			return
		}
		writeNotificationJSON(w, http.StatusOK, templates)
	case http.MethodPut:
		var request services.NotificationTemplateRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&request); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}
		if err := h.service.SaveTemplate(
			middleware.CurrentInstitutionID(r),
			middleware.CurrentUserID(r),
			request,
		); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *NotificationHandler) DeadLetters(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		deliveries, err := h.service.ListDeadLetters(middleware.CurrentInstitutionID(r))
		if err != nil {
			http.Error(w, "notification failures unavailable", http.StatusInternalServerError)
			return
		}
		writeNotificationJSON(w, http.StatusOK, deliveries)
	case http.MethodPost:
		id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
		if err != nil || id <= 0 {
			http.Error(w, "valid delivery ID is required", http.StatusBadRequest)
			return
		}
		if err := h.service.RetryDeadLetter(middleware.CurrentInstitutionID(r), id); err != nil {
			http.Error(w, "notification retry could not be queued", http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusAccepted)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func writeNotificationJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
