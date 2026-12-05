package migrate

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"strings"
)

var (
	errMigrationTestDatabaseURLRequired = errors.New("migration test database URL is required")
	errInvalidMigrationTestDatabaseURL  = errors.New("invalid PostgreSQL migration test database URL")
	errUntrustedMigrationTestHost       = errors.New("migration test database host is not allowed")
	errMigrationTestDatabaseMismatch    = errors.New("connected database does not match the configured migration test database")
	errMigrationTestDatabaseConnect     = errors.New("could not verify the migration test database connection")
	errMigrationTestDatabaseRead        = errors.New("could not verify the connected migration test database")
	errMigrationTestDatabaseClose       = errors.New("could not close the read-only migration test database check")
)

type migrationTestDatabaseOpener func(driverName, dataSourceName string) (*sql.DB, error)

func preflightMigrationTestDatabase(ctx context.Context, databaseURL string) (string, error) {
	return preflightMigrationTestDatabaseWithOpener(ctx, databaseURL, sql.Open)
}

func preflightMigrationTestDatabaseWithOpener(
	ctx context.Context,
	databaseURL string,
	openDatabase migrationTestDatabaseOpener,
) (string, error) {
	databaseName, err := validateMigrationTestDatabaseURL(databaseURL)
	if err != nil {
		return "", err
	}

	db, err := openDatabase("postgres", databaseURL)
	if err != nil {
		return "", errMigrationTestDatabaseConnect
	}
	defer db.Close()

	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return "", errMigrationTestDatabaseConnect
	}

	var connectedDatabase string
	if err := tx.QueryRowContext(ctx, `SELECT current_database()`).Scan(&connectedDatabase); err != nil {
		if rollbackErr := tx.Rollback(); rollbackErr != nil {
			return "", errMigrationTestDatabaseClose
		}
		return "", errMigrationTestDatabaseRead
	}
	if connectedDatabase != databaseName {
		if err := tx.Rollback(); err != nil {
			return "", errMigrationTestDatabaseClose
		}
		return "", errMigrationTestDatabaseMismatch
	}
	if err := tx.Rollback(); err != nil {
		return "", errMigrationTestDatabaseClose
	}

	return databaseName, nil
}

func validateMigrationTestDatabaseURL(databaseURL string) (string, error) {
	if strings.TrimSpace(databaseURL) == "" {
		return "", errMigrationTestDatabaseURLRequired
	}

	parsedURL, err := url.Parse(databaseURL)
	if err != nil || (parsedURL.Scheme != "postgres" && parsedURL.Scheme != "postgresql") ||
		parsedURL.Opaque != "" || parsedURL.Hostname() == "" {
		return "", errInvalidMigrationTestDatabaseURL
	}

	host := strings.ToLower(parsedURL.Hostname())
	if host != "localhost" && host != "127.0.0.1" && host != "::1" {
		return "", errUntrustedMigrationTestHost
	}

	databaseName := strings.TrimPrefix(parsedURL.Path, "/")
	if databaseName == parsedURL.Path || databaseName == "" || strings.Contains(databaseName, "/") ||
		!strings.HasSuffix(databaseName, "_migration_test") {
		return "", errInvalidMigrationTestDatabaseURL
	}

	return databaseName, nil
}
