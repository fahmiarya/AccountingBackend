package database

import (
	"database/sql"
	"fmt"
	"log"

	"accounting-go/internal/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Database struct {
	DB    *gorm.DB
	SqlDB *sql.DB
}

func Connect(cfg *config.Config) (*Database, error) {
	dsn := cfg.GetDSN()

	var gormLogLevel logger.LogLevel
	if cfg.AppEnv == "development" {
		gormLogLevel = logger.Info
	} else {
		gormLogLevel = logger.Warn
	}

	gormDB, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(gormLogLevel),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	sqlDB, err := gormDB.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	// Configure connection pooling
	sqlDB.SetMaxOpenConns(cfg.DBMaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.DBMaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.DBConnMaxLifetimeMinutes)
	sqlDB.SetConnMaxIdleTime(cfg.DBConnMaxIdleTimeMinutes)

	// Verify ping
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Println("Database connection established successfully")

	return &Database{
		DB:    gormDB,
		SqlDB: sqlDB,
	}, nil
}

func (d *Database) Close() error {
	if d.SqlDB != nil {
		log.Println("Closing database connection pool...")
		return d.SqlDB.Close()
	}
	return nil
}
