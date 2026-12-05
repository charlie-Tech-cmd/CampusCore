package migrate

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

const migrationTestDatabaseURL = "postgres://test-user:test-password@localhost:5432/campuscore_security_migration_test?sslmode=disable"

func TestValidateMigrationTestDatabaseURL(t *testing.T) {
	tests := []struct {
		name        string
		databaseURL string
		wantErr     error
	}{
		{name: "missing URL", wantErr: errMigrationTestDatabaseURLRequired},
		{name: "malformed URL with credentials", databaseURL: "postgres://user:secret%zz@localhost/db_migration_test", wantErr: errInvalidMigrationTestDatabaseURL},
		{name: "unsupported scheme", databaseURL: "mysql://user:password@localhost/db_migration_test", wantErr: errInvalidMigrationTestDatabaseURL},
		{name: "missing host", databaseURL: "postgres:///db_migration_test", wantErr: errInvalidMigrationTestDatabaseURL},
		{name: "database without required suffix", databaseURL: "postgres://localhost/campuscore_test", wantErr: errInvalidMigrationTestDatabaseURL},
		{name: "unexpected host", databaseURL: "postgres://user:password@db.example.com/campuscore_security_migration_test", wantErr: errUntrustedMigrationTestHost},
		{name: "lookalike local host", databaseURL: "postgres://localhost.example.com/campuscore_security_migration_test", wantErr: errUntrustedMigrationTestHost},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			opened := false
			_, err := preflightMigrationTestDatabaseWithOpener(
				context.Background(),
				test.databaseURL,
				func(string, string) (*sql.DB, error) {
					opened = true
					return nil, errors.New("unexpected connection attempt")
				},
			)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("preflight error = %v, want %v", err, test.wantErr)
			}
			if opened {
				t.Fatal("database connection attempted before URL validation succeeded")
			}
		})
	}

	t.Run("accepts explicitly allowed IPv6 loopback", func(t *testing.T) {
		databaseName, err := validateMigrationTestDatabaseURL(
			"postgres://[::1]:5432/campuscore_security_migration_test",
		)
		if err != nil {
			t.Fatalf("validate IPv6 loopback URL: %v", err)
		}
		if databaseName != "campuscore_security_migration_test" {
			t.Fatalf("database name = %q", databaseName)
		}
	})
}

func TestPreflightMigrationTestDatabaseConnection(t *testing.T) {
	tests := []struct {
		name            string
		currentDatabase string
		beginError      error
		queryError      error
		openError       error
		rollbackError   error
		wantErr         error
	}{
		{name: "matches configured database", currentDatabase: "campuscore_security_migration_test"},
		{name: "rejects database mismatch", currentDatabase: "campuscore_development", wantErr: errMigrationTestDatabaseMismatch},
		{name: "rejects connection failure", beginError: errors.New("password=test-password"), wantErr: errMigrationTestDatabaseConnect},
		{name: "rejects database verification failure", queryError: errors.New("connection failed"), wantErr: errMigrationTestDatabaseRead},
		{name: "rejects database open failure", openError: errors.New("connection failed"), wantErr: errMigrationTestDatabaseConnect},
		{name: "rejects read-only verification cleanup failure", currentDatabase: "campuscore_security_migration_test", rollbackError: errors.New("rollback failed"), wantErr: errMigrationTestDatabaseClose},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatalf("create SQL mock: %v", err)
			}
			defer db.Close()

			if test.openError == nil {
				if test.beginError != nil {
					mock.ExpectBegin().WillReturnError(test.beginError)
				} else {
					mock.ExpectBegin()
					if test.queryError != nil {
						mock.ExpectQuery("SELECT current_database\\(\\)").WillReturnError(test.queryError)
					} else {
						mock.ExpectQuery("SELECT current_database\\(\\)").
							WillReturnRows(sqlmock.NewRows([]string{"current_database"}).AddRow(test.currentDatabase))
					}
					mock.ExpectRollback().WillReturnError(test.rollbackError)
				}
			}

			_, err = preflightMigrationTestDatabaseWithOpener(
				context.Background(),
				migrationTestDatabaseURL,
				func(driverName, dataSourceName string) (*sql.DB, error) {
					if driverName != "postgres" {
						t.Errorf("driver name = %q, want postgres", driverName)
					}
					if dataSourceName != migrationTestDatabaseURL {
						t.Error("connection did not receive the configured migration-test URL")
					}
					if test.openError != nil {
						return nil, test.openError
					}
					return db, nil
				},
			)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("preflight error = %v, want %v", err, test.wantErr)
			}
			if err != nil && strings.Contains(err.Error(), "test-password") {
				t.Fatal("preflight error exposed database credentials")
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatalf("unmet SQL expectations: %v", err)
			}
		})
	}
}

func TestPreflightMigrationTestDatabaseDoesNotExposeURLCredentials(t *testing.T) {
	rawURL := "postgres://test-user:top-secret%zz@localhost/campuscore_security_migration_test"
	_, err := preflightMigrationTestDatabaseWithOpener(
		context.Background(),
		rawURL,
		func(string, string) (*sql.DB, error) {
			t.Fatal("database connection attempted for malformed URL")
			return nil, nil
		},
	)
	if err == nil {
		t.Fatal("expected malformed URL to be rejected")
	}
	if strings.Contains(err.Error(), "top-secret") {
		t.Fatal("preflight error exposed database credentials")
	}
}
