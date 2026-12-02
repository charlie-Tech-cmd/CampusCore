package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type PostgresSessionRevocationStore struct {
	db *sql.DB
}

func NewPostgresSessionRevocationStore(db *sql.DB) *PostgresSessionRevocationStore {
	return &PostgresSessionRevocationStore{db: db}
}

func (s *PostgresSessionRevocationStore) RevokeSession(ctx context.Context, sessionID string, expiresAt time.Time) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM revoked_sessions WHERE expires_at <= NOW()`); err != nil {
		return fmt.Errorf("failed to clean expired session revocations: %w", err)
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO revoked_sessions (session_id, expires_at)
		VALUES ($1, $2)
		ON CONFLICT (session_id)
		DO UPDATE SET expires_at = GREATEST(revoked_sessions.expires_at, EXCLUDED.expires_at);
	`, sessionID, expiresAt)
	if err != nil {
		return fmt.Errorf("failed to revoke session: %w", err)
	}
	return nil
}

func (s *PostgresSessionRevocationStore) IsSessionRevoked(ctx context.Context, sessionID string) (bool, error) {
	var revoked bool
	err := s.db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM revoked_sessions
			WHERE session_id = $1 AND expires_at > NOW()
		);
	`, sessionID).Scan(&revoked)
	if err != nil {
		return false, fmt.Errorf("failed to check session revocation: %w", err)
	}
	return revoked, nil
}
