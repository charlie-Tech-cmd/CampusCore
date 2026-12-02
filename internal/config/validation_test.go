package config

import (
	"strings"
	"testing"
	"time"
)

func validConfigForValidationTests() *Config {
	return &Config{
		Environment: "test",
		Server: ServerConfig{
			Host:            "localhost",
			Port:            "8080",
			ReadTimeout:     15 * time.Second,
			WriteTimeout:    15 * time.Second,
			IdleTimeout:     60 * time.Second,
			ShutdownTimeout: 30 * time.Second,
		},
		Database: DatabaseConfig{
			Host:           "localhost",
			Port:           "5432",
			User:           "campuscore",
			Password:       "test-password",
			Name:           "campuscore_test",
			SSLMode:        "disable",
			ConnectTimeout: 10 * time.Second,
			MaxOpenConns:   10,
			MaxIdleConns:   5,
		},
		Auth: AuthConfig{
			JWTSecret:          "test-secret-with-at-least-32-bytes",
			AccessTokenExpiry:  15 * time.Minute,
			RefreshTokenExpiry: 168 * time.Hour,
			Issuer:             "CampusCore",
			Audience:           "CampusCore",
		},
		Notification: NotificationConfig{
			WorkerPoolSize:       2,
			QueueSize:            10,
			MaxRetries:           3,
			RetryDelay:           5 * time.Second,
			ShutdownTimeout:      30 * time.Second,
			PayloadEncryptionKey: "12345678901234567890123456789012",
		},
		Tenant: TenantConfig{
			BaseDomain:  "localhost",
			DefaultSlug: "campuscore-demo-university",
		},
		Payment: PaymentConfig{
			EncryptionKey: "12345678901234567890123456789012",
		},
	}
}

func TestValidateProductionRequiresTLSAndSecureCookies(t *testing.T) {
	tests := []struct {
		name        string
		configure   func(*Config)
		wantErrText string
	}{
		{
			name:        "missing TLS files",
			configure:   func(*Config) {},
			wantErrText: "TLS certificate and key files are required in production",
		},
		{
			name: "insecure authentication cookie",
			configure: func(cfg *Config) {
				cfg.Server.TLSCertFile = "server.crt"
				cfg.Server.TLSKeyFile = "server.key"
			},
			wantErrText: "secure authentication cookies are required in production",
		},
		{
			name: "valid production configuration",
			configure: func(cfg *Config) {
				cfg.Server.TLSCertFile = "server.crt"
				cfg.Server.TLSKeyFile = "server.key"
				cfg.Auth.CookieSecure = true
				cfg.Tenant.BaseDomain = "campuscore.edu"
				cfg.Database.SSLMode = "verify-full"
				cfg.Notification.SMTPHost = "smtp.campuscore.edu"
				cfg.Notification.SMTPPort = 587
				cfg.Notification.SMTPUsername = "mailer"
				cfg.Notification.SMTPPassword = "secret"
				cfg.Notification.SMTPFrom = "admissions@campuscore.edu"
				cfg.Notification.PublicBaseURL = "https://campuscore.edu"
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfigForValidationTests()
			cfg.Environment = "production"
			tt.configure(cfg)

			err := Validate(cfg)
			if tt.wantErrText == "" {
				if err != nil {
					t.Fatalf("Validate() returned unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErrText) {
				t.Fatalf("Validate() error = %v, want it to contain %q", err, tt.wantErrText)
			}
		})
	}
}

func TestValidateProductionRequiresSecureDatabaseSettings(t *testing.T) {
	tests := []struct {
		name        string
		configure   func(*Config)
		wantErrText string
	}{
		{
			name: "default database password",
			configure: func(cfg *Config) {
				cfg.Database.Password = "postgres"
				cfg.Database.SSLMode = "verify-full"
			},
			wantErrText: "a non-default DB_PASSWORD is required in production",
		},
		{
			name: "database TLS disabled",
			configure: func(cfg *Config) {
				cfg.Database.SSLMode = "disable"
			},
			wantErrText: "DB_SSLMODE must require TLS in production",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfigForValidationTests()
			cfg.Environment = "production"
			cfg.Server.TLSCertFile = "server.crt"
			cfg.Server.TLSKeyFile = "server.key"
			cfg.Auth.CookieSecure = true
			cfg.Tenant.BaseDomain = "campuscore.edu"
			cfg.Notification.SMTPHost = "smtp.campuscore.edu"
			cfg.Notification.SMTPPort = 587
			cfg.Notification.SMTPFrom = "admissions@campuscore.edu"
			cfg.Notification.PublicBaseURL = "https://campuscore.edu"
			tt.configure(cfg)

			err := Validate(cfg)
			if err == nil || !strings.Contains(err.Error(), tt.wantErrText) {
				t.Fatalf("Validate() error = %v, want it to contain %q", err, tt.wantErrText)
			}
		})
	}
}

func TestValidateRequiresPositiveDatabaseConnectTimeout(t *testing.T) {
	cfg := validConfigForValidationTests()
	cfg.Database.ConnectTimeout = 0

	if err := Validate(cfg); err == nil || !strings.Contains(err.Error(), "database connect timeout") {
		t.Fatalf("expected database connect timeout validation error, got %v", err)
	}
}

func TestValidateSMTPConfigurationRequiresCompleteSecureSettings(t *testing.T) {
	cfg := validConfigForValidationTests()
	cfg.Notification.SMTPHost = "smtp.campuscore.edu"
	cfg.Notification.SMTPPort = 587
	cfg.Notification.SMTPUsername = "mailer"
	cfg.Notification.SMTPFrom = "admissions@campuscore.edu"
	cfg.Notification.PublicBaseURL = "https://campuscore.edu"
	if err := Validate(cfg); err == nil || !strings.Contains(err.Error(), "SMTP_USERNAME and SMTP_PASSWORD") {
		t.Fatalf("expected partial SMTP credentials to be rejected, got %v", err)
	}

	cfg.Notification.SMTPUsername = "mailer"
	cfg.Notification.SMTPPassword = "secret"
	cfg.Notification.SMTPFrom = "admissions@campuscore.edu"
	cfg.Notification.PublicBaseURL = "http://campuscore.edu"
	cfg.Environment = "production"
	cfg.Server.TLSCertFile = "server.crt"
	cfg.Server.TLSKeyFile = "server.key"
	cfg.Auth.CookieSecure = true
	cfg.Tenant.BaseDomain = "campuscore.edu"
	cfg.Database.SSLMode = "verify-full"
	if err := Validate(cfg); err == nil || !strings.Contains(err.Error(), "PUBLIC_BASE_URL must use HTTPS") {
		t.Fatalf("expected insecure public URL to be rejected, got %v", err)
	}
}

func TestValidateJWTSecret(t *testing.T) {
	tests := []struct {
		name        string
		secret      string
		wantErrText string
	}{
		{
			name:        "empty secret",
			secret:      "",
			wantErrText: "JWT secret cannot be empty",
		},
		{
			name:        "whitespace-only secret",
			secret:      "   \t ",
			wantErrText: "JWT secret cannot be empty",
		},
		{
			name:        "default placeholder",
			secret:      "change-me-before-production",
			wantErrText: "JWT secret must not use the default placeholder",
		},
		{
			name:        "short secret",
			secret:      "short-secret",
			wantErrText: "JWT secret must be at least 32 bytes",
		},
		{
			name:   "valid secret",
			secret: "a-random-looking-test-secret-of-32-bytes-or-more",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfigForValidationTests()
			cfg.Auth.JWTSecret = tt.secret

			err := Validate(cfg)

			if tt.wantErrText == "" {
				if err != nil {
					t.Fatalf("Validate() returned unexpected error: %v", err)
				}
				return
			}

			if err == nil {
				t.Fatalf("Validate() expected error containing %q, got nil", tt.wantErrText)
			}

			if !strings.Contains(err.Error(), tt.wantErrText) {
				t.Fatalf("Validate() error = %q, want it to contain %q", err.Error(), tt.wantErrText)
			}
		})
	}
}
