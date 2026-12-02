package config

import (
	"errors"
	"fmt"
	"net/mail"
	"net/url"
	"strconv"
	"strings"
)

// Validate ensures the application configuration is valid before startup.
func Validate(cfg *Config) error {
	if cfg == nil {
		return errors.New("configuration is nil")
	}

	// ------------------------------------------------------------------
	// Server
	// ------------------------------------------------------------------

	if cfg.Server.Host == "" {
		return errors.New("server host cannot be empty")
	}

	if cfg.Server.Port == "" {
		return errors.New("server port cannot be empty")
	}

	if (cfg.Server.TLSCertFile == "") != (cfg.Server.TLSKeyFile == "") {
		return errors.New("both TLS certificate and key files must be configured")
	}

	switch strings.ToLower(strings.TrimSpace(cfg.Environment)) {
	case "development", "test":
	case "production":
		if cfg.Server.TLSCertFile == "" {
			return errors.New("TLS certificate and key files are required in production")
		}
		if !cfg.Auth.CookieSecure {
			return errors.New("secure authentication cookies are required in production")
		}
		if strings.EqualFold(strings.TrimSpace(cfg.Tenant.BaseDomain), "localhost") {
			return errors.New("a production tenant base domain must be configured")
		}
	default:
		return errors.New("environment must be development, test, or production")
	}

	if cfg.Server.ReadTimeout <= 0 {
		return errors.New("server read timeout must be greater than zero")
	}

	if cfg.Server.WriteTimeout <= 0 {
		return errors.New("server write timeout must be greater than zero")
	}

	if cfg.Server.IdleTimeout <= 0 {
		return errors.New("server idle timeout must be greater than zero")
	}

	if cfg.Server.ShutdownTimeout <= 0 {
		return errors.New("server shutdown timeout must be greater than zero")
	}

	if strings.TrimSpace(cfg.Tenant.BaseDomain) == "" {
		return errors.New("tenant base domain cannot be empty")
	}
	if strings.TrimSpace(cfg.Tenant.DefaultSlug) == "" {
		return errors.New("default institution slug cannot be empty")
	}
	if strings.ContainsAny(cfg.Tenant.BaseDomain, "/:@") {
		return errors.New("tenant base domain must be a hostname without a scheme, port, or path")
	}
	if strings.ContainsAny(cfg.Tenant.DefaultSlug, ". /:@") {
		return errors.New("default institution slug must be a single DNS label")
	}

	// ------------------------------------------------------------------
	// Database
	// ------------------------------------------------------------------

	if cfg.Database.Host == "" {
		return errors.New("database host cannot be empty")
	}

	if cfg.Database.Port == "" {
		return errors.New("database port cannot be empty")
	}
	databasePort, err := strconv.Atoi(cfg.Database.Port)
	if err != nil || databasePort < 1 || databasePort > 65535 {
		return errors.New("database port must be between 1 and 65535")
	}

	if cfg.Database.User == "" {
		return errors.New("database user cannot be empty")
	}

	if cfg.Database.Name == "" {
		return errors.New("database name cannot be empty")
	}

	if cfg.Database.SSLMode == "" {
		return errors.New("database sslmode cannot be empty")
	}

	if cfg.Database.ConnectTimeout <= 0 {
		return errors.New("database connect timeout must be greater than zero")
	}

	if cfg.Database.MaxOpenConns <= 0 {
		return errors.New("database max open connections must be greater than zero")
	}

	if cfg.Database.MaxIdleConns <= 0 {
		return errors.New("database max idle connections must be greater than zero")
	}
	if cfg.Database.MaxIdleConns > cfg.Database.MaxOpenConns {
		return errors.New("database max idle connections cannot exceed max open connections")
	}
	if strings.EqualFold(strings.TrimSpace(cfg.Environment), "production") {
		if strings.TrimSpace(cfg.Database.Password) == "" || cfg.Database.Password == "postgres" {
			return errors.New("a non-default DB_PASSWORD is required in production")
		}
		switch strings.ToLower(strings.TrimSpace(cfg.Database.SSLMode)) {
		case "require", "verify-ca", "verify-full":
		default:
			return errors.New("DB_SSLMODE must require TLS in production")
		}
	}

	// ------------------------------------------------------------------
	// Authentication
	// ------------------------------------------------------------------

	if strings.TrimSpace(cfg.Auth.JWTSecret) == "" {
		return errors.New("JWT secret cannot be empty")
	}

	if strings.TrimSpace(cfg.Auth.JWTSecret) == "change-me-before-production" {
		return errors.New("JWT secret must not use the default placeholder")
	}

	if len([]byte(cfg.Auth.JWTSecret)) < 32 {
		return errors.New("JWT secret must be at least 32 bytes")
	}

	if cfg.Auth.AccessTokenExpiry <= 0 {
		return errors.New("access token expiry must be greater than zero")
	}

	if cfg.Auth.RefreshTokenExpiry <= 0 {
		return errors.New("refresh token expiry must be greater than zero")
	}

	if cfg.Auth.Issuer == "" {
		return errors.New("JWT issuer cannot be empty")
	}

	if cfg.Auth.Audience == "" {
		return errors.New("JWT audience cannot be empty")
	}

	// ------------------------------------------------------------------
	// Payments
	// ------------------------------------------------------------------
	if cfg.Environment == "production" && len([]byte(strings.TrimSpace(cfg.Payment.EncryptionKey))) != 32 {
		return errors.New("PAYMENT_CREDENTIAL_ENCRYPTION_KEY must be exactly 32 bytes in production")
	}

	// ------------------------------------------------------------------
	// Notification
	// ------------------------------------------------------------------

	if cfg.Notification.WorkerPoolSize <= 0 {
		return errors.New("notification worker pool size must be greater than zero")
	}

	if cfg.Notification.QueueSize <= 0 {
		return errors.New("notification queue size must be greater than zero")
	}

	if cfg.Notification.MaxRetries < 0 {
		return errors.New("notification max retries cannot be negative")
	}

	if cfg.Notification.RetryDelay <= 0 {
		return errors.New("notification retry delay must be greater than zero")
	}

	if cfg.Notification.ShutdownTimeout <= 0 {
		return errors.New("notification shutdown timeout must be greater than zero")
	}
	if (cfg.Notification.SMSAPIURL == "") != (cfg.Notification.SMSAPIToken == "") {
		return errors.New("SMS_API_URL and SMS_API_TOKEN must be configured together")
	}
	if cfg.Notification.SMSAPIURL != "" {
		smsURL, err := url.Parse(cfg.Notification.SMSAPIURL)
		if err != nil || smsURL.Scheme != "https" || smsURL.Host == "" ||
			smsURL.User != nil || smsURL.Fragment != "" {
			return errors.New("SMS_API_URL must be an absolute HTTPS URL")
		}
	}
	if (cfg.Notification.SMTPHost != "" || cfg.Notification.SMSAPIURL != "") &&
		len([]byte(strings.TrimSpace(cfg.Notification.PayloadEncryptionKey))) != 32 {
		return errors.New("NOTIFICATION_PAYLOAD_ENCRYPTION_KEY must be exactly 32 bytes when an email or SMS sender is configured")
	}
	if strings.TrimSpace(cfg.Notification.SMTPHost) == "" {
		if strings.EqualFold(strings.TrimSpace(cfg.Environment), "production") {
			return errors.New("SMTP_HOST is required in production for account verification")
		}
	} else {
		if strings.ContainsAny(cfg.Notification.SMTPHost, " /:@") {
			return errors.New("SMTP_HOST must be a hostname without a scheme, port, or path")
		}
		if cfg.Notification.SMTPPort < 1 || cfg.Notification.SMTPPort > 65535 {
			return errors.New("SMTP_PORT must be between 1 and 65535")
		}
		if (cfg.Notification.SMTPUsername == "") != (cfg.Notification.SMTPPassword == "") {
			return errors.New("SMTP_USERNAME and SMTP_PASSWORD must be configured together")
		}
		from, err := mail.ParseAddress(cfg.Notification.SMTPFrom)
		if err != nil || from.Address != cfg.Notification.SMTPFrom {
			return errors.New("SMTP_FROM must be a valid email address")
		}
		publicURL, err := url.Parse(cfg.Notification.PublicBaseURL)
		if err != nil || publicURL.Host == "" ||
			(publicURL.Scheme != "https" && publicURL.Scheme != "http") ||
			publicURL.User != nil || publicURL.RawQuery != "" || publicURL.Fragment != "" {
			return errors.New("PUBLIC_BASE_URL must be an absolute HTTP(S) URL without credentials, query, or fragment")
		}
		if strings.EqualFold(strings.TrimSpace(cfg.Environment), "production") &&
			publicURL.Scheme != "https" {
			return errors.New("PUBLIC_BASE_URL must use HTTPS in production")
		}
	}

	return nil
}

// MustValidate panics if the configuration is invalid.
// This is intended for application bootstrap.
func MustValidate(cfg *Config) {
	if err := Validate(cfg); err != nil {
		panic(fmt.Errorf("configuration validation failed: %w", err))
	}
}
