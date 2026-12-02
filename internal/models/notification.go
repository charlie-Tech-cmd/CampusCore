package models

import "time"

// NotificationType represents the category of notification.
type NotificationType string

const (
	NotificationPayment      NotificationType = "payment"
	NotificationClearance    NotificationType = "clearance"
	NotificationTranscript   NotificationType = "transcript"
	NotificationResult       NotificationType = "result"
	NotificationAnnouncement NotificationType = "announcement"
	NotificationAdmission    NotificationType = "admission"
)

// Notification represents a user notification stored in the system.
type Notification struct {
	ID        int              `json:"id" db:"id"`
	InstitutionID int64        `json:"-" db:"institution_id"`
	UserID    string           `json:"user_id" db:"user_id"`
	Title     string           `json:"title" db:"title"`
	Message   string           `json:"message" db:"message"`
	Type      NotificationType `json:"type" db:"type"`
	IsRead    bool             `json:"is_read" db:"is_read"`
	CreatedAt time.Time        `json:"created_at" db:"created_at"`
}

// NotificationRepository defines notification persistence.
type NotificationRepository interface {
	Create(notification *Notification) error
	FindByUser(institutionID int64, userID string) ([]Notification, error)
	MarkAsRead(institutionID int64, id int) error
	MarkAllAsRead(institutionID int64, userID string) error
	Delete(institutionID int64, id int) error
}
