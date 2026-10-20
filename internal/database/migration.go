package database

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file" // register file driver for migration sources
)

// ResolveMigrationsPath finds the migrations directory using absolute and relative fallbacks
func ResolveMigrationsPath(inputPath string) (string, error) {
	// 1. Direct check from current working directory
	absPath, err := filepath.Abs(inputPath)
	if err == nil {
		if stat, err := os.Stat(absPath); err == nil && stat.IsDir() {
			return absPath, nil
		}
	}

	// 2. Search upwards from current working directory (up to 4 levels)
	if wd, err := os.Getwd(); err == nil {
		curr := wd
		for i := 0; i < 4; i++ {
			candidate := filepath.Join(curr, inputPath)
			if stat, err := os.Stat(candidate); err == nil && stat.IsDir() {
				return candidate, nil
			}
			parent := filepath.Dir(curr)
			if parent == curr {
				break
			}
			curr = parent
		}
	}

	// 3. Check relative to current executable location
	if execPath, err := os.Executable(); err == nil {
		execDir := filepath.Dir(execPath)
		candidate := filepath.Join(execDir, inputPath)
		if stat, err := os.Stat(candidate); err == nil && stat.IsDir() {
			return candidate, nil
		}
		candidateParent := filepath.Join(filepath.Dir(execDir), inputPath)
		if stat, err := os.Stat(candidateParent); err == nil && stat.IsDir() {
			return candidateParent, nil
		}
	}

	return "", fmt.Errorf("migrations directory '%s' could not be found", inputPath)
}

// ValidateMigrationFiles verifies that .up.sql and .down.sql files are present in the directory
func ValidateMigrationFiles(dirPath string) error {
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return fmt.Errorf("failed to read migrations directory '%s': %w", dirPath, err)
	}

	var upCount, downCount int
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasSuffix(name, ".up.sql") {
			upCount++
		}
		if strings.HasSuffix(name, ".down.sql") {
			downCount++
		}
	}

	if upCount == 0 {
		return fmt.Errorf("no .up.sql migration files found in '%s'", dirPath)
	}
	if downCount == 0 {
		return fmt.Errorf("no .down.sql migration files found in '%s'", dirPath)
	}

	log.Printf("Found %d up and %d down migration file(s) in %s", upCount, downCount, dirPath)
	return nil
}

// FormatSourceURL builds a valid source URL for golang-migrate on Windows and Unix platforms
func FormatSourceURL(absPath string) string {
	cleanPath := filepath.ToSlash(absPath)
	// On Windows, absPath typically starts with a drive letter (e.g., "D:/...").
	// golang-migrate's file driver parses the URL using net/url.Parse and evaluates u.Host + u.Path.
	// If the URL has three slashes like "file:///D:/...", u.Path becomes "/D:/...",
	// which causes os.DirFS on Windows to fail with:
	// "open .: The filename, directory name, or volume label syntax is incorrect."
	//
	// By stripping any leading slash before the drive letter and formatting as "file://" + cleanPath,
	// u.Host is parsed as "D:" and u.Path is parsed as "/path", so u.Host + u.Path yields "D:/path",
	// which is valid for os.DirFS.
	//
	// On Unix, cleanPath starts with "/", so "file://" + cleanPath naturally becomes "file:///path".
	if filepath.VolumeName(absPath) != "" {
		cleanPath = strings.TrimPrefix(cleanPath, "/")
	} else if !strings.HasPrefix(cleanPath, "/") {
		cleanPath = "/" + cleanPath
	}

	return fmt.Sprintf("file://%s", cleanPath)
}

// RunMigrations executes database migrations up to the latest version
func RunMigrations(db *sql.DB, migrationsPath string) error {
	resolvedPath, err := ResolveMigrationsPath(migrationsPath)
	if err != nil {
		return fmt.Errorf("migration resolution failed: %w", err)
	}

	if err := ValidateMigrationFiles(resolvedPath); err != nil {
		return fmt.Errorf("migration validation failed: %w", err)
	}

	sourceURL := FormatSourceURL(resolvedPath)
	log.Printf("Applying database migrations from source: %s", sourceURL)

	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		return fmt.Errorf("could not initialize postgres migration driver: %w", err)
	}

	m, err := migrate.NewWithDatabaseInstance(sourceURL, "postgres", driver)
	if err != nil {
		return fmt.Errorf("failed to initialize migration instance with source '%s': %w", sourceURL, err)
	}

	if err := m.Up(); err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			log.Println("Database schema is already up to date (no new migrations)")
			return nil
		}
		return fmt.Errorf("migration execution failed: %w", err)
	}

	log.Println("Database migrations applied successfully")
	return nil
}

// RollbackMigration rolls back 1 step of database migration
func RollbackMigration(db *sql.DB, migrationsPath string) error {
	resolvedPath, err := ResolveMigrationsPath(migrationsPath)
	if err != nil {
		return fmt.Errorf("migration resolution failed: %w", err)
	}

	if err := ValidateMigrationFiles(resolvedPath); err != nil {
		return fmt.Errorf("migration validation failed: %w", err)
	}

	sourceURL := FormatSourceURL(resolvedPath)
	log.Printf("Rolling back database migration from source: %s", sourceURL)

	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		return fmt.Errorf("could not initialize postgres migration driver: %w", err)
	}

	m, err := migrate.NewWithDatabaseInstance(sourceURL, "postgres", driver)
	if err != nil {
		return fmt.Errorf("failed to initialize migration instance with source '%s': %w", sourceURL, err)
	}

	if err := m.Steps(-1); err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			log.Println("No migrations to rollback")
			return nil
		}
		return fmt.Errorf("migration rollback failed: %w", err)
	}

	log.Println("Database migration rollback completed successfully")
	return nil
}
