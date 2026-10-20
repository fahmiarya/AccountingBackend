package tests

import (
	"strings"
	"testing"

	"accounting-go/internal/database"
)

func TestResolveMigrationsPath(t *testing.T) {
	path, err := database.ResolveMigrationsPath("migrations")
	if err != nil {
		t.Fatalf("Expected migrations path to resolve, got error: %v", err)
	}

	if !strings.HasSuffix(strings.ReplaceAll(path, "\\", "/"), "migrations") {
		t.Fatalf("Expected resolved path to end with 'migrations', got: %s", path)
	}
}

func TestValidateMigrationFiles(t *testing.T) {
	path, err := database.ResolveMigrationsPath("migrations")
	if err != nil {
		t.Fatalf("Failed to resolve migrations path: %v", err)
	}

	if err := database.ValidateMigrationFiles(path); err != nil {
		t.Fatalf("Migration validation failed: %v", err)
	}
}

func TestFormatSourceURL(t *testing.T) {
	// Test Windows drive path
	windowsPath := `D:\TA-J\AccountingGO\migrations`
	url := database.FormatSourceURL(windowsPath)
	expected := "file://D:/TA-J/AccountingGO/migrations"
	if url != expected {
		t.Fatalf("Expected '%s', got '%s'", expected, url)
	}

	// Test Unix path
	unixPath := `/var/app/migrations`
	unixURL := database.FormatSourceURL(unixPath)
	expectedUnix := "file:///var/app/migrations"
	if unixURL != expectedUnix {
		t.Fatalf("Expected '%s', got '%s'", expectedUnix, unixURL)
	}
}
