package migrate

import (
	"database/sql"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "github.com/lib/pq"
)

func TestRunAppliesAllMigrationsToCleanDatabase(t *testing.T) {
	databaseURL := os.Getenv("CAMPUSCORE_MIGRATION_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("CAMPUSCORE_MIGRATION_TEST_DATABASE_URL is not set")
	}
	parsedURL, err := url.Parse(databaseURL)
	if err != nil {
		t.Fatalf("parse test database URL: %v", err)
	}
	if !strings.HasSuffix(parsedURL.Path, "_migration_test") {
		t.Fatalf("refusing to migrate a database not suffixed _migration_test: %q", parsedURL.Path)
	}

	packageDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	repositoryRoot := filepath.Clean(filepath.Join(packageDir, "..", "..", ".."))
	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(repositoryRoot); err != nil {
		t.Fatalf("change to repository root: %v", err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(originalDir); err != nil {
			t.Errorf("restore working directory: %v", err)
		}
	})

	if err := Run(databaseURL); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	defer db.Close()

	var exists bool
	if err := db.QueryRow(`SELECT to_regclass('revoked_sessions') IS NOT NULL`).Scan(&exists); err != nil {
		t.Fatalf("check final migration table: %v", err)
	}
	if !exists {
		t.Fatal("expected revoked_sessions table after all migrations")
	}

	if err := Run(databaseURL); err != nil {
		t.Fatalf("rerun migrations: %v", err)
	}
}
