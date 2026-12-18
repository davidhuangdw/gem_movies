package db

import (
	"fmt"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// NewSQLite opens a SQLite database connection and runs AutoMigrate for the given models.
func NewSQLite(dsn string, models ...any) (*gorm.DB, error) {
	gdb, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("open sqlite %q: %w", dsn, err)
	}
	if sqlDB, err := gdb.DB(); err == nil {
		// SQLite supports a single concurrent writer; keep one connection to avoid SQLITE_BUSY.
		sqlDB.SetMaxOpenConns(1)
	}
	_ = gdb.Exec("PRAGMA busy_timeout = 5000;").Error
	if len(models) > 0 {
		if err := gdb.AutoMigrate(models...); err != nil {
			return nil, fmt.Errorf("auto migrate: %w", err)
		}
	}
	return gdb, nil
}
