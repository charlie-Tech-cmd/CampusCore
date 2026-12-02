package config

import "time"

// NotificationConfig contains settings for the background
// notification processing engine.
type NotificationConfig struct {
	// WorkerPoolSize specifies the number of worker goroutines
	// that process notification jobs concurrently.
	WorkerPoolSize int

	// QueueSize specifies the maximum number of notification
	// jobs that can be queued before producers block or reject
	// new jobs.
	QueueSize int

	// MaxRetries defines how many times a failed notification
	// should be retried before being marked as failed.
	MaxRetries int

	// RetryDelay specifies the delay between retry attempts.
	RetryDelay time.Duration

	// ShutdownTimeout specifies how long the notification
	// engine is allowed to complete pending jobs during
	// graceful shutdown.
	ShutdownTimeout time.Duration

	SMTPHost             string
	SMTPPort             int
	SMTPUsername         string
	SMTPPassword         string
	SMTPFrom             string
	PublicBaseURL        string
	SMSAPIURL            string
	SMSAPIToken          string
	SMSSenderID          string
	PayloadEncryptionKey string
}

// loadNotificationConfig loads notification worker configuration from the environment.
func loadNotificationConfig() NotificationConfig {
	return NotificationConfig{
		WorkerPoolSize: getEnvAsInt("WORKER_POOL_SIZE", 5),
		QueueSize:      getEnvAsInt("NOTIFICATION_QUEUE_SIZE", 100),
		MaxRetries:     getEnvAsInt("NOTIFICATION_MAX_RETRIES", 3),
		RetryDelay:     getEnvAsDuration("NOTIFICATION_RETRY_DELAY", "5s"),
		ShutdownTimeout: getEnvAsDuration(
			"NOTIFICATION_SHUTDOWN_TIMEOUT",
			"30s",
		),
		SMTPHost:             getEnv("SMTP_HOST", ""),
		SMTPPort:             getEnvAsInt("SMTP_PORT", 587),
		SMTPUsername:         getEnv("SMTP_USERNAME", ""),
		SMTPPassword:         getEnv("SMTP_PASSWORD", ""),
		SMTPFrom:             getEnv("SMTP_FROM", ""),
		PublicBaseURL:        getEnv("PUBLIC_BASE_URL", ""),
		SMSAPIURL:            getEnv("SMS_API_URL", ""),
		SMSAPIToken:          getEnv("SMS_API_TOKEN", ""),
		SMSSenderID:          getEnv("SMS_SENDER_ID", ""),
		PayloadEncryptionKey: getEnv("NOTIFICATION_PAYLOAD_ENCRYPTION_KEY", ""),
	}
}
