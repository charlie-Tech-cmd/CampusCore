package main

import (
	"context"
	"log"
	"log/slog"

	"campuscore/internal/config"
	dbmigrate "campuscore/internal/database/migrate"
	"campuscore/internal/notification"
)

func main() {
	// Load and validate application configuration.
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}
	configureLogging(cfg.Environment)
	slog.Info("starting CampusCore", "environment", cfg.Environment)

	// Connect to PostgreSQL.
	dbContainer, err := ConnectPostgres(cfg.Database)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer dbContainer.Pool.Close()

	// Run database migrations before starting the application.
	if err := dbmigrate.Run(cfg.Database.MigrationURL()); err != nil {
		log.Fatalf("failed to run database migrations: %v", err)
	}

	// Build the HTTP server and background workers.
	var emailSender notification.EmailSender
	if cfg.Notification.SMTPHost != "" {
		emailSender, err = notification.NewSMTPSender(notification.SMTPConfig{
			Host:     cfg.Notification.SMTPHost,
			Port:     cfg.Notification.SMTPPort,
			Username: cfg.Notification.SMTPUsername,
			Password: cfg.Notification.SMTPPassword,
			From:     cfg.Notification.SMTPFrom,
		})
		if err != nil {
			log.Fatalf("failed to configure SMTP email delivery: %v", err)
		}
	}

	server, worker, err := newServer(
		dbContainer.Pool,
		cfg.Server,
		cfg.Auth,
		cfg.Tenant,
		cfg.Payment,
		cfg.Notification,
		emailSender,
		cfg.Notification.PublicBaseURL,
		cfg.Environment,
	)
	if err != nil {
		log.Fatalf("failed to configure application services: %v", err)
	}

	// Stop the worker with a bounded deadline before closing the database.
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), cfg.Notification.ShutdownTimeout)
		defer cancel()
		worker.Stop(ctx)
	}()

	// Start serving requests and retain any unexpected listener error.
	serverErrors := startServer(server, cfg.Server.TLSCertFile, cfg.Server.TLSKeyFile)

	// Wait until a shutdown signal or an unexpected server error occurs.
	waitForShutdown(server, serverErrors, cfg.Server.ShutdownTimeout)
}
