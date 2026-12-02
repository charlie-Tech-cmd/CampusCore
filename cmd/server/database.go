package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"

	"campuscore/internal/config"

	_ "github.com/lib/pq"
)

// DBContainer wraps the PostgreSQL connection pool.
type DBContainer struct {
	Pool *sql.DB
}

// ConnectPostgres creates and validates the PostgreSQL connection pool.
func ConnectPostgres(cfg config.DatabaseConfig) (*DBContainer, error) {
	slog.Info(
		"connecting to PostgreSQL",
		"host", cfg.Host,
		"port", cfg.Port,
		"database", cfg.Name,
		"sslmode", cfg.SSLMode,
	)
	pool, err := sql.Open("postgres", cfg.ConnectionString())
	if err != nil {
		return nil, fmt.Errorf("opening database connection: %w", err)
	}

	pool.SetMaxOpenConns(cfg.MaxOpenConns)
	pool.SetMaxIdleConns(cfg.MaxIdleConns)
	pool.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	pool.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)

	ctx, cancel := context.WithTimeout(context.Background(), cfg.ConnectTimeout)
	defer cancel()
	if err := pool.PingContext(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	slog.Info("database connected")

	return &DBContainer{
		Pool: pool,
	}, nil
}
