package services

import (
	"campuscore/internal/models"
	"campuscore/internal/notification"
	"errors"
	"fmt"
)

type NotificationService struct {
	repo   models.NotificationRepository
	worker *notification.Worker
}

func NewNotificationService(
	repo models.NotificationRepository,
	worker *notification.Worker,
) *NotificationService {

	return &NotificationService{
		repo:   repo,
		worker: worker,
	}
}

// CreateNotification creates and dispatches a notification.
func (s *NotificationService) CreateNotification(
	institutionID int64,
	userID string,
	title string,
	message string,
	notificationType models.NotificationType,
) error {
	if institutionID <= 0 {
		return errors.New("institution ID is required")
	}

	n := &models.Notification{
		InstitutionID: institutionID,
		UserID:        userID,
		Title:         title,
		Message:       message,
		Type:          notificationType,
		IsRead:        false,
	}

	if err := s.repo.Create(n); err != nil {
		return err
	}

	if s.worker != nil {
		s.worker.Enqueue(notification.Task{
			RecipientID: userID,
			Type:        string(notificationType),
			Payload:     message,
		})
	}

	return nil
}

// NotifyPayment sends a payment confirmation notification.
func (s *NotificationService) NotifyPayment(
	institutionID int64,
	userID string,
	amount float64,
) error {

	title := "Payment Successful"

	message := fmt.Sprintf(
		"Your payment of ₦%.2f has been received successfully.",
		amount,
	)

	return s.CreateNotification(
		institutionID,
		userID,
		title,
		message,
		models.NotificationPayment,
	)
}

// NotifyClearance sends a clearance update.
func (s *NotificationService) NotifyClearance(
	institutionID int64,
	userID string,
	office string,
) error {

	title := "Clearance Updated"

	message := fmt.Sprintf(
		"%s has approved your clearance.",
		office,
	)

	return s.CreateNotification(
		institutionID,
		userID,
		title,
		message,
		models.NotificationClearance,
	)
}

// NotifyTranscriptReady informs a student that a transcript is ready.
func (s *NotificationService) NotifyTranscriptReady(
	institutionID int64,
	userID string,
) error {

	return s.CreateNotification(
		institutionID,
		userID,
		"Transcript Ready",
		"Your transcript has been generated successfully.",
		models.NotificationTranscript,
	)
}

// NotifyAdmissionApproved informs an applicant that admission has been approved.
func (s *NotificationService) NotifyAdmissionApproved(
	institutionID int64,
	userID string,
) error {

	return s.CreateNotification(
		institutionID,
		userID,
		"Admission Approved",
		"Congratulations! Your admission has been approved. Please proceed to pay your acceptance fee to continue your onboarding process.",
		models.NotificationAdmission,
	)
}
