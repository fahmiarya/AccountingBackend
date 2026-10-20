//go:build integration

package tests

import (
	"testing"

	"accounting-go/internal/config"
	"accounting-go/internal/database"

	"github.com/joho/godotenv"
)

// TestDatabaseIntegration runs only when integration build tag is provided (-tags=integration)
func TestDatabaseIntegration(t *testing.T) {
	// Try loading .env from relative paths if not already loaded
	_ = godotenv.Load("../.env", ".env")

	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	db, err := database.Connect(cfg)
	if err != nil {
		t.Skipf("PostgreSQL is not reachable, skipping integration test: %v", err)
		return
	}
	defer func() {
		_ = db.Close()
	}()

	if err := db.SqlDB.Ping(); err != nil {
		t.Fatalf("Failed to ping database: %v", err)
	}

	if err := database.RunMigrations(db.SqlDB, cfg.MigrationsPath); err != nil {
		t.Fatalf("Failed to run migrations in integration test: %v", err)
	}
}
