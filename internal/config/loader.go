package config

import "github.com/joho/godotenv"

// Load loads the application configuration from the environment.
func Load() (*Config, error) {
	// Load .env if present. Environment variables already set
	// in the OS take precedence.
	_ = godotenv.Load()

	cfg := &Config{
		Environment:  getEnv("APP_ENV", "development"),
		Server:       loadServerConfig(),
		Database:     loadDatabaseConfig(),
		Auth:         loadAuthConfig(),
		Notification: loadNotificationConfig(),
		Tenant:       loadTenantConfig(),
		Payment:      loadPaymentConfig(),
	}

	if err := Validate(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}
