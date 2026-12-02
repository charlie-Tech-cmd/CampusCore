package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"campuscore/internal/models"
	"campuscore/internal/notification"
)

type NotificationService struct {
	repo              models.NotificationRepository
	maxAttempts       int
	availableChannels map[string]bool
}

type NotificationChannelRequest struct {
	Channel    string `json:"channel"`
	ProviderID string `json:"provider_id"`
	Enabled    bool   `json:"enabled"`
}

type NotificationTemplateRequest struct {
	TemplateKey string `json:"template_key"`
	Channel     string `json:"channel"`
	Subject     string `json:"subject"`
	Body        string `json:"body"`
}

type notificationSettingsRepository interface {
	ListChannelConfigs(int64) ([]models.NotificationChannelConfig, error)
	SaveChannelConfig(*models.NotificationChannelConfig, string) error
	ListTemplates(int64) ([]models.NotificationTemplate, error)
	SaveTemplate(*models.NotificationTemplate, string) error
	ListDeadLetters(int64, int) ([]models.NotificationDeliveryStatus, error)
	RetryDeadLetter(int64, int64) error
}

func NewNotificationService(
	repo models.NotificationRepository,
	_ *notification.Worker,
	maxRetries ...int,
) *NotificationService {
	maxAttempts := 4
	if len(maxRetries) > 0 && maxRetries[0] >= 0 {
		maxAttempts = maxRetries[0] + 1
	}
	return &NotificationService{
		repo:              repo,
		maxAttempts:       maxAttempts,
		availableChannels: map[string]bool{"email": true},
	}
}

func (s *NotificationService) SetAvailableChannels(channels ...string) {
	s.availableChannels = make(map[string]bool, len(channels))
	for _, channel := range channels {
		s.availableChannels[channel] = true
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

	if strings.TrimSpace(userID) == "" || strings.TrimSpace(title) == "" || strings.TrimSpace(message) == "" {
		return errors.New("notification recipient, title, and message are required")
	}
	if repo, ok := s.repo.(interface {
		CreateAndQueue(*models.Notification, int) error
	}); ok {
		if err := repo.CreateAndQueue(n, s.maxAttempts); err != nil {
			return err
		}
		return nil
	}
	if err := s.repo.Create(n); err != nil {
		return err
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

func (s *NotificationService) NotifyAdmissionUpdate(institutionID int64, userID, message string) error {
	return s.CreateNotification(institutionID, userID, "Admission update", message, models.NotificationAdmission)
}

func (s *NotificationService) NotifyRegistrationReminder(institutionID int64, userID, message string) error {
	return s.CreateNotification(institutionID, userID, "Course registration reminder", message, models.NotificationRegistration)
}

func (s *NotificationService) NotifyResultsPublished(institutionID int64, userID, session string) error {
	return s.CreateNotification(
		institutionID,
		userID,
		"Results published",
		fmt.Sprintf("Your results for %s are now available.", strings.TrimSpace(session)),
		models.NotificationResult,
	)
}

func (s *NotificationService) NotifyFeeReminder(institutionID int64, userID, invoiceNumber string, amount float64) error {
	return s.CreateNotification(
		institutionID,
		userID,
		"Outstanding fee reminder",
		fmt.Sprintf("Invoice %s has an outstanding balance of ₦%.2f.", strings.TrimSpace(invoiceNumber), amount),
		models.NotificationFeeReminder,
	)
}

func (s *NotificationService) NotifyTimetableChange(institutionID int64, userID, details string) error {
	return s.CreateNotification(institutionID, userID, "Timetable updated", details, models.NotificationTimetable)
}

func (s *NotificationService) NotifyAccountSecurity(institutionID int64, userID, details string) error {
	return s.CreateNotification(institutionID, userID, "Account security notification", details, models.NotificationAccount)
}

func (s *NotificationService) NotifyAnnouncement(institutionID int64, userID, title, message string) error {
	return s.CreateNotification(institutionID, userID, title, message, models.NotificationAnnouncement)
}

func (s *NotificationService) ListForUser(institutionID int64, userID string) ([]models.Notification, error) {
	if institutionID <= 0 || strings.TrimSpace(userID) == "" {
		return nil, errors.New("institution and user are required")
	}
	return s.repo.FindByUser(institutionID, userID)
}

func (s *NotificationService) ListForUserPage(
	ctx context.Context,
	institutionID int64,
	userID string,
	page models.PageRequest,
) (models.PageResult[models.Notification], error) {
	if institutionID <= 0 || strings.TrimSpace(userID) == "" {
		return models.PageResult[models.Notification]{}, errors.New("institution and user are required")
	}
	return s.repo.FindByUserPage(ctx, institutionID, userID, page)
}

func (s *NotificationService) MarkAsRead(institutionID int64, userID string, id int) error {
	if institutionID <= 0 || strings.TrimSpace(userID) == "" || id <= 0 {
		return errors.New("institution, user, and notification ID are required")
	}
	return s.repo.MarkAsRead(institutionID, userID, id)
}

func (s *NotificationService) MarkAllAsRead(institutionID int64, userID string) error {
	if institutionID <= 0 || strings.TrimSpace(userID) == "" {
		return errors.New("institution and user are required")
	}
	return s.repo.MarkAllAsRead(institutionID, userID)
}

func (s *NotificationService) ListChannelConfigs(institutionID int64) ([]models.NotificationChannelConfig, error) {
	repo, ok := s.repo.(notificationSettingsRepository)
	if !ok {
		return nil, errors.New("notification settings are unavailable")
	}
	if institutionID <= 0 {
		return nil, errors.New("institution ID is required")
	}
	return repo.ListChannelConfigs(institutionID)
}

func (s *NotificationService) SaveChannelConfig(
	institutionID int64,
	actorID string,
	request NotificationChannelRequest,
) error {
	repo, ok := s.repo.(notificationSettingsRepository)
	if !ok {
		return errors.New("notification settings are unavailable")
	}
	channel := strings.ToLower(strings.TrimSpace(request.Channel))
	if institutionID <= 0 || (channel != "email" && channel != "sms") {
		return errors.New("valid institution and notification channel are required")
	}
	if request.Enabled && !s.availableChannels[channel] {
		return fmt.Errorf("%s delivery is not configured", channel)
	}
	return repo.SaveChannelConfig(&models.NotificationChannelConfig{
		InstitutionID: institutionID,
		Channel:       channel,
		ProviderID:    strings.TrimSpace(request.ProviderID),
		Enabled:       request.Enabled,
	}, actorID)
}

func (s *NotificationService) ListTemplates(institutionID int64) ([]models.NotificationTemplate, error) {
	repo, ok := s.repo.(notificationSettingsRepository)
	if !ok {
		return nil, errors.New("notification settings are unavailable")
	}
	if institutionID <= 0 {
		return nil, errors.New("institution ID is required")
	}
	return repo.ListTemplates(institutionID)
}

func (s *NotificationService) SaveTemplate(
	institutionID int64,
	actorID string,
	request NotificationTemplateRequest,
) error {
	repo, ok := s.repo.(notificationSettingsRepository)
	if !ok {
		return errors.New("notification settings are unavailable")
	}
	channel := strings.ToLower(strings.TrimSpace(request.Channel))
	templateKey := strings.ToLower(strings.TrimSpace(request.TemplateKey))
	request.Subject = strings.TrimSpace(request.Subject)
	request.Body = strings.TrimSpace(request.Body)
	if institutionID <= 0 || templateKey == "" ||
		(channel != "email" && channel != "sms") ||
		request.Body == "" || len(request.Body) > 10000 ||
		len(request.Subject) > 200 || strings.ContainsAny(request.Subject, "\r\n") {
		return errors.New("notification template is invalid")
	}
	return repo.SaveTemplate(&models.NotificationTemplate{
		InstitutionID: institutionID,
		TemplateKey:   templateKey,
		Channel:       channel,
		Subject:       request.Subject,
		Body:          request.Body,
	}, actorID)
}

func (s *NotificationService) ListDeadLetters(institutionID int64) ([]models.NotificationDeliveryStatus, error) {
	repo, ok := s.repo.(notificationSettingsRepository)
	if !ok {
		return nil, errors.New("notification settings are unavailable")
	}
	if institutionID <= 0 {
		return nil, errors.New("institution ID is required")
	}
	return repo.ListDeadLetters(institutionID, 100)
}

func (s *NotificationService) RetryDeadLetter(institutionID, deliveryID int64) error {
	repo, ok := s.repo.(notificationSettingsRepository)
	if !ok {
		return errors.New("notification settings are unavailable")
	}
	if institutionID <= 0 || deliveryID <= 0 {
		return errors.New("institution and delivery ID are required")
	}
	return repo.RetryDeadLetter(institutionID, deliveryID)
}
