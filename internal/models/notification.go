package models

import (
	"context"
	"time"
)

// NotificationType represents the category of notification.
type NotificationType string

const (
	NotificationPayment      NotificationType = "payment"
	NotificationClearance    NotificationType = "clearance"
	NotificationTranscript   NotificationType = "transcript"
	NotificationResult       NotificationType = "result"
	NotificationAnnouncement NotificationType = "announcement"
	NotificationAdmission    NotificationType = "admission"
	NotificationRegistration NotificationType = "registration"
	NotificationFeeReminder  NotificationType = "fee_reminder"
	NotificationTimetable    NotificationType = "timetable"
	NotificationAccount      NotificationType = "account"
)

// Notification represents a user notification stored in the system.
type Notification struct {
	ID            int              `json:"id" db:"id"`
	InstitutionID int64            `json:"-" db:"institution_id"`
	UserID        string           `json:"user_id" db:"user_id"`
	Title         string           `json:"title" db:"title"`
	Message       string           `json:"message" db:"message"`
	Type          NotificationType `json:"type" db:"type"`
	IsRead        bool             `json:"is_read" db:"is_read"`
	CreatedAt     time.Time        `json:"created_at" db:"created_at"`
}

type NotificationChannelConfig struct {
	InstitutionID int64     `json:"-"`
	Channel       string    `json:"channel"`
	ProviderID    string    `json:"provider_id"`
	Enabled       bool      `json:"enabled"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type NotificationTemplate struct {
	InstitutionID int64     `json:"-"`
	TemplateKey   string    `json:"template_key"`
	Channel       string    `json:"channel"`
	Subject       string    `json:"subject"`
	Body          string    `json:"body"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type NotificationDeliveryStatus struct {
	ID             int64     `json:"id"`
	NotificationID int64     `json:"notification_id,omitempty"`
	Channel        string    `json:"channel"`
	Status         string    `json:"status"`
	Attempts       int       `json:"attempts"`
	MaxAttempts    int       `json:"max_attempts"`
	LastError      string    `json:"last_error"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// NotificationRepository defines notification persistence.
type NotificationRepository interface {
	Create(notification *Notification) error
	FindByUser(institutionID int64, userID string) ([]Notification, error)
	FindByUserPage(ctx context.Context, institutionID int64, userID string, page PageRequest) (PageResult[Notification], error)
	GetStudentDashboardNotifications(ctx context.Context, institutionID int64, userID string, limit int) (StudentDashboardNotifications, error)
	MarkAsRead(institutionID int64, userID string, id int) error
	MarkAllAsRead(institutionID int64, userID string) error
	Delete(institutionID int64, id int) error
}
