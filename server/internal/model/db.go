package model

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"task-schedule-server/config"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDB(cfg *config.Config) (*gorm.DB, error) {
	var dialector gorm.Dialector

	switch cfg.Database.Driver {
	case "postgres":
		dialector = postgres.Open(cfg.Database.DSN)
	case "sqlite":
		fallthrough
	default:
		// Ensure directory exists for sqlite file
		dir := filepath.Dir(cfg.Database.DSN)
		if dir != "." && dir != "" {
			if err := os.MkdirAll(dir, 0755); err != nil {
				return nil, fmt.Errorf("failed to create db directory: %w", err)
			}
		}
		dialector = sqlite.Open(cfg.Database.DSN)
	}

	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}

	db, err := gorm.Open(dialector, gormConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Configure connection pool and SQLite WAL mode
	sqlDB, err := db.DB()
	if err == nil {
		sqlDB.SetMaxOpenConns(50)
		sqlDB.SetMaxIdleConns(10)
		sqlDB.SetConnMaxLifetime(60 * time.Minute)

		if cfg.Database.Driver != "postgres" {
			// Enable WAL journal mode & 5s busy timeout for SQLite concurrency
			db.Exec("PRAGMA journal_mode = WAL;")
			db.Exec("PRAGMA busy_timeout = 5000;")
			db.Exec("PRAGMA synchronous = NORMAL;")
		}
	}

	// Auto migration
	err = db.AutoMigrate(
		&User{},
		&LoginLock{},
		&Domain{},
		&Todo{},
		&TodoCategory{},
		&TotpAccount{},
		&NotificationLog{},
		&ApiMonitor{},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to auto-migrate database: %w", err)
	}

	DB = db
	log.Println("Database connection and migration completed successfully.")
	return db, nil
}
