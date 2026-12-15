package config

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Nama koneksi pada Database.DB. Repository memakai: r.db.DB[config.DBElms]
const DBElms = "postgres-elms"

// Database menampung koneksi GORM per nama (pola yang sama dengan kantor).
type Database struct {
	DB map[string]*gorm.DB
}

// InitDatabase membuka koneksi ke PostgreSQL ELMS dan mengatur connection pool.
func InitDatabase(cfg Config) (*Database, error) {
	gl := logger.New(log.New(os.Stdout, "", log.LstdFlags), logger.Config{
		SlowThreshold:             300 * time.Millisecond,
		LogLevel:                  logger.Warn,
		IgnoreRecordNotFoundError: true,
	})
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{
		Logger:  gl,
		NowFunc: func() time.Time { return time.Now().UTC() },
	})
	if err != nil {
		return nil, fmt.Errorf("buka koneksi %s: %w", DBElms, err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(20) // TDD 13.4
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	d := &Database{DB: map[string]*gorm.DB{DBElms: db}}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := d.Ping(ctx); err != nil {
		return nil, fmt.Errorf("ping %s: %w", DBElms, err)
	}
	return d, nil
}

// Ping dipakai /readyz.
func (d *Database) Ping(ctx context.Context) error {
	for name, db := range d.DB {
		sqlDB, err := db.DB()
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if err := sqlDB.PingContext(ctx); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	return nil
}

// Close menutup semua koneksi saat shutdown.
func (d *Database) Close() {
	for _, db := range d.DB {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	}
}
