package repository

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestRevokeSessionDeletesExpiredRowsAndUpsertsRevocation(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	expiresAt := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	mock.ExpectExec(regexp.QuoteMeta("DELETE FROM revoked_sessions WHERE expires_at <= NOW()")).
		WillReturnResult(sqlmock.NewResult(0, 3))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO revoked_sessions")).
		WithArgs("session-1", expiresAt).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewPostgresSessionRevocationStore(db).RevokeSession(context.Background(), "session-1", expiresAt); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestRevokeSessionReturnsCleanupErrors(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectExec(regexp.QuoteMeta("DELETE FROM revoked_sessions WHERE expires_at <= NOW()")).
		WillReturnError(errors.New("database unavailable"))

	err = NewPostgresSessionRevocationStore(db).RevokeSession(
		context.Background(),
		"session-1",
		time.Now().Add(time.Hour),
	)
	if err == nil {
		t.Fatal("expected cleanup failure to be returned")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestIsSessionRevokedReadsDatabaseState(t *testing.T) {
	for _, revoked := range []bool{false, true} {
		t.Run(map[bool]string{false: "active", true: "revoked"}[revoked], func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()

			mock.ExpectQuery(regexp.QuoteMeta("SELECT EXISTS (")).
				WithArgs("session-1").
				WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(revoked))

			got, err := NewPostgresSessionRevocationStore(db).IsSessionRevoked(context.Background(), "session-1")
			if err != nil {
				t.Fatal(err)
			}
			if got != revoked {
				t.Fatalf("expected revoked=%v, got %v", revoked, got)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
