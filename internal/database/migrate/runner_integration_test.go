package migrate

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	_ "github.com/lib/pq"
)

func TestRunAppliesAllMigrationsToCleanDatabase(t *testing.T) {
	databaseURL := os.Getenv("CAMPUSCORE_MIGRATION_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("CAMPUSCORE_MIGRATION_TEST_DATABASE_URL is not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := preflightMigrationTestDatabase(ctx, databaseURL); err != nil {
		t.Fatalf("migration test database preflight failed: %v", err)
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
		t.Fatal("apply test database migrations failed")
	}

	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		t.Fatal("could not open migration test database")
	}
	defer db.Close()

	var exists bool
	if err := db.QueryRow(`SELECT to_regclass('revoked_sessions') IS NOT NULL`).Scan(&exists); err != nil {
		t.Fatal("could not verify final migration table")
	}
	if !exists {
		t.Fatal("expected revoked_sessions table after all migrations")
	}

	if err := Run(databaseURL); err != nil {
		t.Fatal("rerunning test database migrations failed")
	}
}
