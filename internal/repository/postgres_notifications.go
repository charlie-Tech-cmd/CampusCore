package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"campuscore/internal/models"
	"campuscore/internal/notification"
)

// PostgresNotificationRepository stores notifications in PostgreSQL.
type PostgresNotificationRepository struct {
	db     *sql.DB
	cipher notification.PayloadCipher
}

// NewPostgresNotificationRepository creates a notification repository.
func NewPostgresNotificationRepository(db *sql.DB, payloadCiphers ...notification.PayloadCipher) *PostgresNotificationRepository {
	repository := &PostgresNotificationRepository{db: db}
	if len(payloadCiphers) > 0 {
		repository.cipher = payloadCiphers[0]
	}
	return repository
}

// Create saves a notification.
func (r *PostgresNotificationRepository) Create(
	notification *models.Notification,
) error {

	query := `
		INSERT INTO notifications
			(institution_id,
			 user_id,
			 title,
			 message,
			 type,
			 is_read)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := r.db.Exec(
		query,
		notification.InstitutionID,
		notification.UserID,
		notification.Title,
		notification.Message,
		notification.Type,
		notification.IsRead,
	)

	return err
}

func (r *PostgresNotificationRepository) CreateAndQueue(
	notificationModel *models.Notification,
	maxAttempts int,
) error {
	if maxAttempts < 1 {
		return errors.New("notification max attempts must be positive")
	}
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin notification transaction: %w", err)
	}
	defer tx.Rollback()

	err = tx.QueryRow(`
		INSERT INTO notifications (
			institution_id, user_id, title, message, type, is_read
		) VALUES ($1,$2,$3,$4,$5,FALSE)
		RETURNING id, created_at`,
		notificationModel.InstitutionID,
		notificationModel.UserID,
		notificationModel.Title,
		notificationModel.Message,
		notificationModel.Type,
	).Scan(&notificationModel.ID, &notificationModel.CreatedAt)
	if err != nil {
		return fmt.Errorf("create in-app notification: %w", err)
	}

	rows, err := tx.Query(`
		SELECT c.channel,
		       CASE c.channel
		           WHEN 'email' THEN NULLIF(u.email, '')
		           WHEN 'sms' THEN NULLIF(u.phone, '')
		       END AS recipient,
		       REPLACE(
		           REPLACE(
		               REPLACE(COALESCE(NULLIF(t.subject, ''), n.title), '{{.Title}}', n.title),
		               '{{.Message}}', n.message
		           ),
		           '{{.UserID}}', n.user_id
		       ),
		       REPLACE(
		           REPLACE(
		               REPLACE(COALESCE(t.body, n.message), '{{.Title}}', n.title),
		               '{{.Message}}', n.message
		           ),
		           '{{.UserID}}', n.user_id
		       )
		FROM notifications n
		JOIN users u
		  ON u.institution_id = n.institution_id AND u.id = n.user_id
		JOIN notification_channel_configs c
		  ON c.institution_id = n.institution_id AND c.enabled = TRUE
		LEFT JOIN notification_templates t
		  ON t.institution_id = n.institution_id
		 AND t.template_key = n.type
		 AND t.channel = c.channel
		WHERE n.institution_id = $1 AND n.id = $2
		  AND CASE c.channel
		          WHEN 'email' THEN NULLIF(u.email, '') IS NOT NULL
		          WHEN 'sms' THEN NULLIF(u.phone, '') IS NOT NULL
		      END`,
		notificationModel.InstitutionID,
		notificationModel.ID,
	)
	if err != nil {
		return fmt.Errorf("queue notification deliveries: %w", err)
	}
	type pendingDelivery struct {
		channel   string
		recipient string
		subject   string
		body      string
	}
	pending := make([]pendingDelivery, 0)
	for rows.Next() {
		var delivery pendingDelivery
		if err := rows.Scan(&delivery.channel, &delivery.recipient, &delivery.subject, &delivery.body); err != nil {
			rows.Close()
			return fmt.Errorf("read notification delivery targets: %w", err)
		}
		pending = append(pending, delivery)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("read notification delivery targets: %w", err)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("close notification delivery targets: %w", err)
	}
	if len(pending) > 0 && r.cipher == nil {
		return errors.New("notification payload encryption is not configured")
	}
	for _, delivery := range pending {
		payload, err := json.Marshal(notification.Message{Subject: delivery.subject, Body: delivery.body})
		if err != nil {
			return fmt.Errorf("encode notification payload: %w", err)
		}
		encrypted, err := r.cipher.Encrypt(payload)
		if err != nil {
			return fmt.Errorf("encrypt notification payload: %w", err)
		}
		_, err = tx.Exec(`
			INSERT INTO notification_deliveries (
				institution_id, notification_id, user_id, channel, recipient,
				encrypted_payload, max_attempts
			) VALUES ($1,$2,$3,$4,$5,$6,$7)
			ON CONFLICT DO NOTHING`,
			notificationModel.InstitutionID,
			notificationModel.ID,
			notificationModel.UserID,
			delivery.channel,
			delivery.recipient,
			encrypted,
			maxAttempts,
		)
		if err != nil {
			return fmt.Errorf("queue notification delivery: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit notification transaction: %w", err)
	}
	return nil
}

func (r *PostgresNotificationRepository) EnqueueEmail(
	institutionID int64,
	recipient, subject, body string,
	maxAttempts int,
) error {
	if institutionID <= 0 || strings.TrimSpace(recipient) == "" ||
		strings.TrimSpace(subject) == "" || strings.TrimSpace(body) == "" ||
		maxAttempts < 1 || r.cipher == nil {
		return errors.New("email delivery details are invalid")
	}
	payload, err := json.Marshal(notification.Message{Subject: strings.TrimSpace(subject), Body: body})
	if err != nil {
		return fmt.Errorf("encode email payload: %w", err)
	}
	encrypted, err := r.cipher.Encrypt(payload)
	if err != nil {
		return fmt.Errorf("encrypt email payload: %w", err)
	}
	result, err := r.db.Exec(`
		INSERT INTO notification_deliveries (
			institution_id, channel, recipient, encrypted_payload, max_attempts
		)
		SELECT $1, 'email', $2, $3, $4
		WHERE EXISTS (
			SELECT 1 FROM notification_channel_configs
			WHERE institution_id = $1 AND channel = 'email' AND enabled = TRUE
		)`,
		institutionID,
		strings.TrimSpace(recipient),
		encrypted,
		maxAttempts,
	)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows != 1 {
		return errors.New("institution email notifications are disabled")
	}
	return nil
}

func (r *PostgresNotificationRepository) ClaimNext(ctx context.Context) (*notification.Delivery, error) {
	var delivery notification.Delivery
	err := r.db.QueryRowContext(ctx, `
		WITH candidate AS (
			SELECT id
			FROM notification_deliveries
			WHERE (status = 'pending' AND available_at <= NOW())
			   OR (status = 'processing' AND updated_at < NOW() - INTERVAL '5 minutes')
			ORDER BY available_at, id
			FOR UPDATE SKIP LOCKED
			LIMIT 1
		)
		UPDATE notification_deliveries d
		SET status = 'processing', updated_at = NOW()
		FROM candidate c
		WHERE d.id = c.id
		RETURNING d.id, d.institution_id, d.channel, d.recipient,
		          d.encrypted_payload, d.attempts, d.max_attempts`,
	).Scan(
		&delivery.ID,
		&delivery.InstitutionID,
		&delivery.Channel,
		&delivery.Recipient,
		&delivery.Payload,
		&delivery.Attempts,
		&delivery.MaxAttempts,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &delivery, nil
}

func (r *PostgresNotificationRepository) MarkSent(ctx context.Context, deliveryID int64) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE notification_deliveries
		SET status = 'sent', sent_at = NOW(), updated_at = NOW(), last_error = ''
		WHERE id = $1 AND status = 'processing'`,
		deliveryID,
	)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows != 1 {
		return errors.New("notification delivery is no longer processing")
	}
	return nil
}

func (r *PostgresNotificationRepository) RecordFailure(
	ctx context.Context,
	deliveryID int64,
	cause error,
	retryAfter time.Duration,
) error {
	message := "notification delivery failed"
	if cause != nil {
		message = strings.TrimSpace(cause.Error())
	}
	if len(message) > 1000 {
		message = message[:1000]
	}
	result, err := r.db.ExecContext(ctx, `
		UPDATE notification_deliveries
		SET attempts = attempts + 1,
		    status = CASE WHEN attempts + 1 >= max_attempts THEN 'dead_letter' ELSE 'pending' END,
		    available_at = NOW() + ($2 * INTERVAL '1 microsecond'),
		    last_error = $3,
		    updated_at = NOW()
		WHERE id = $1 AND status = 'processing'`,
		deliveryID,
		retryAfter.Microseconds(),
		message,
	)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows != 1 {
		return errors.New("notification delivery is no longer processing")
	}
	return nil
}

func (r *PostgresNotificationRepository) ListChannelConfigs(
	institutionID int64,
) ([]models.NotificationChannelConfig, error) {
	rows, err := r.db.Query(`
		SELECT institution_id, channel, provider_id, enabled, updated_at
		FROM notification_channel_configs
		WHERE institution_id = $1
		ORDER BY channel`,
		institutionID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	configs := make([]models.NotificationChannelConfig, 0)
	for rows.Next() {
		var config models.NotificationChannelConfig
		if err := rows.Scan(
			&config.InstitutionID,
			&config.Channel,
			&config.ProviderID,
			&config.Enabled,
			&config.UpdatedAt,
		); err != nil {
			return nil, err
		}
		configs = append(configs, config)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return configs, nil
}

func (r *PostgresNotificationRepository) SaveChannelConfig(
	config *models.NotificationChannelConfig,
	updatedBy string,
) error {
	_, err := r.db.Exec(`
		INSERT INTO notification_channel_configs (
			institution_id, channel, provider_id, enabled, updated_by, updated_at
		) VALUES ($1,$2,$3,$4,$5,NOW())
		ON CONFLICT (institution_id, channel) DO UPDATE SET
			provider_id = EXCLUDED.provider_id,
			enabled = EXCLUDED.enabled,
			updated_by = EXCLUDED.updated_by,
			updated_at = NOW()`,
		config.InstitutionID,
		config.Channel,
		config.ProviderID,
		config.Enabled,
		updatedBy,
	)
	return err
}

func (r *PostgresNotificationRepository) ListTemplates(
	institutionID int64,
) ([]models.NotificationTemplate, error) {
	rows, err := r.db.Query(`
		SELECT institution_id, template_key, channel, subject, body, updated_at
		FROM notification_templates
		WHERE institution_id = $1
		ORDER BY template_key, channel`,
		institutionID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	templates := make([]models.NotificationTemplate, 0)
	for rows.Next() {
		var template models.NotificationTemplate
		if err := rows.Scan(
			&template.InstitutionID,
			&template.TemplateKey,
			&template.Channel,
			&template.Subject,
			&template.Body,
			&template.UpdatedAt,
		); err != nil {
			return nil, err
		}
		templates = append(templates, template)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return templates, nil
}

func (r *PostgresNotificationRepository) SaveTemplate(
	template *models.NotificationTemplate,
	updatedBy string,
) error {
	_, err := r.db.Exec(`
		INSERT INTO notification_templates (
			institution_id, template_key, channel, subject, body, updated_by, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,NOW())
		ON CONFLICT (institution_id, template_key, channel) DO UPDATE SET
			subject = EXCLUDED.subject,
			body = EXCLUDED.body,
			updated_by = EXCLUDED.updated_by,
			updated_at = NOW()`,
		template.InstitutionID,
		template.TemplateKey,
		template.Channel,
		template.Subject,
		template.Body,
		updatedBy,
	)
	return err
}

func (r *PostgresNotificationRepository) ListDeadLetters(
	institutionID int64,
	limit int,
) ([]models.NotificationDeliveryStatus, error) {
	rows, err := r.db.Query(`
		SELECT id, COALESCE(notification_id, 0), channel, status,
		       attempts, max_attempts, last_error, created_at, updated_at
		FROM notification_deliveries
		WHERE institution_id = $1 AND status = 'dead_letter'
		ORDER BY updated_at DESC
		LIMIT $2`,
		institutionID,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	deliveries := make([]models.NotificationDeliveryStatus, 0)
	for rows.Next() {
		var delivery models.NotificationDeliveryStatus
		if err := rows.Scan(
			&delivery.ID,
			&delivery.NotificationID,
			&delivery.Channel,
			&delivery.Status,
			&delivery.Attempts,
			&delivery.MaxAttempts,
			&delivery.LastError,
			&delivery.CreatedAt,
			&delivery.UpdatedAt,
		); err != nil {
			return nil, err
		}
		deliveries = append(deliveries, delivery)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return deliveries, nil
}

func (r *PostgresNotificationRepository) RetryDeadLetter(institutionID, deliveryID int64) error {
	result, err := r.db.Exec(`
		UPDATE notification_deliveries
		SET status = 'pending', attempts = 0, available_at = NOW(),
		    last_error = '', updated_at = NOW()
		WHERE institution_id = $1 AND id = $2 AND status = 'dead_letter'`,
		institutionID,
		deliveryID,
	)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows != 1 {
		return errors.New("dead-letter notification was not found")
	}
	return nil
}

// FindByUser returns all notifications belonging to a user.
func (r *PostgresNotificationRepository) FindByUser(
	institutionID int64,
	userID string,
) ([]models.Notification, error) {

	query := `
		SELECT
			id,
			institution_id,
			user_id,
			title,
			message,
			type,
			is_read,
			created_at
		FROM notifications
		WHERE institution_id = $1 AND user_id = $2
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(query, institutionID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notifications []models.Notification

	for rows.Next() {
		var notification models.Notification

		err := rows.Scan(
			&notification.ID,
			&notification.InstitutionID,
			&notification.UserID,
			&notification.Title,
			&notification.Message,
			&notification.Type,
			&notification.IsRead,
			&notification.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		notifications = append(notifications, notification)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return notifications, nil
}

func (r *PostgresNotificationRepository) FindByUserPage(
	ctx context.Context,
	institutionID int64,
	userID string,
	page models.PageRequest,
) (models.PageResult[models.Notification], error) {
	if err := page.Validate(); err != nil {
		return models.PageResult[models.Notification]{}, err
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT
			id,
			institution_id,
			user_id,
			title,
			message,
			type,
			is_read,
			created_at
		FROM notifications
		WHERE institution_id = $1 AND user_id = $2
		ORDER BY created_at DESC, id DESC
		LIMIT $3 OFFSET $4`,
		institutionID,
		userID,
		page.Limit+1,
		page.Offset,
	)
	if err != nil {
		return models.PageResult[models.Notification]{}, fmt.Errorf("list notification page: %w", err)
	}
	defer rows.Close()

	notifications := make([]models.Notification, 0, page.Limit+1)
	for rows.Next() {
		var notification models.Notification
		if err := rows.Scan(
			&notification.ID,
			&notification.InstitutionID,
			&notification.UserID,
			&notification.Title,
			&notification.Message,
			&notification.Type,
			&notification.IsRead,
			&notification.CreatedAt,
		); err != nil {
			return models.PageResult[models.Notification]{}, fmt.Errorf("scan notification page: %w", err)
		}
		notifications = append(notifications, notification)
	}
	if err := rows.Err(); err != nil {
		return models.PageResult[models.Notification]{}, fmt.Errorf("iterate notification page: %w", err)
	}

	hasMore := len(notifications) > page.Limit
	if hasMore {
		notifications = notifications[:page.Limit]
	}
	return models.PageResult[models.Notification]{
		Items: notifications, Limit: page.Limit, Offset: page.Offset, HasMore: hasMore,
	}, nil
}

func (r *PostgresNotificationRepository) GetStudentDashboardNotifications(
	ctx context.Context,
	institutionID int64,
	userID string,
	limit int,
) (models.StudentDashboardNotifications, error) {
	if err := (models.PageRequest{Limit: limit}).Validate(); err != nil {
		return models.StudentDashboardNotifications{}, err
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT
			id,
			institution_id,
			user_id,
			title,
			message,
			type,
			is_read,
			created_at,
			COUNT(*) FILTER (WHERE NOT is_read) OVER () AS unread_count
		FROM notifications
		WHERE institution_id = $1 AND user_id = $2
		ORDER BY created_at DESC, id DESC
		LIMIT $3`,
		institutionID,
		userID,
		limit,
	)
	if err != nil {
		return models.StudentDashboardNotifications{}, fmt.Errorf("get student dashboard notifications: %w", err)
	}
	defer rows.Close()

	summary := models.StudentDashboardNotifications{Recent: make([]models.Notification, 0, limit)}
	for rows.Next() {
		var item models.Notification
		if err := rows.Scan(
			&item.ID,
			&item.InstitutionID,
			&item.UserID,
			&item.Title,
			&item.Message,
			&item.Type,
			&item.IsRead,
			&item.CreatedAt,
			&summary.UnreadCount,
		); err != nil {
			return models.StudentDashboardNotifications{}, fmt.Errorf("scan student dashboard notifications: %w", err)
		}
		summary.Recent = append(summary.Recent, item)
	}
	if err := rows.Err(); err != nil {
		return models.StudentDashboardNotifications{}, fmt.Errorf("iterate student dashboard notifications: %w", err)
	}
	return summary, nil
}

// MarkAsRead marks a notification as read.
func (r *PostgresNotificationRepository) MarkAsRead(institutionID int64, userID string, id int) error {

	query := `
		UPDATE notifications
		SET is_read = TRUE
		WHERE institution_id = $1 AND user_id = $2 AND id = $3
	`

	_, err := r.db.Exec(query, institutionID, userID, id)
	return err
}

// MarkAllAsRead marks every notification belonging to a user as read.
func (r *PostgresNotificationRepository) MarkAllAsRead(
	institutionID int64,
	userID string,
) error {

	query := `
		UPDATE notifications
		SET is_read = TRUE
		WHERE institution_id = $1 AND user_id = $2
	`

	_, err := r.db.Exec(query, institutionID, userID)
	return err
}

// Delete removes a notification.
func (r *PostgresNotificationRepository) Delete(institutionID int64, id int) error {

	query := `
		DELETE FROM notifications
		WHERE institution_id = $1 AND id = $2
	`

	_, err := r.db.Exec(query, institutionID, id)
	return err
}
