package database

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"

	"crosshatch/internal/config"
	"crosshatch/internal/database/models"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func Open(c config.Config) (*gorm.DB, error) {
	if err := os.MkdirAll(c.DataDir, 0o755); err != nil {
		return nil, err
	}
	return gorm.Open(sqlite.Open(filepath.Join(c.DataDir, "crosshatch.db")), &gorm.Config{})
}

// OpenSQL gives gusset the connection to close at the shutdown.
func OpenSQL(db *gorm.DB) (*sql.DB, error) { return db.DB() }

type Migrator struct {
	db *gorm.DB
}

func NewMigrator(db *gorm.DB) *Migrator { return &Migrator{db: db} }

func (m *Migrator) Migrate(ctx context.Context) error {
	db := m.db.WithContext(ctx)
	if err := db.AutoMigrate(
		&models.Printer{},
		&models.Filament{},
		&models.User{},
		&models.Session{},
		&models.PushSubscription{},
		&models.NotificationSetting{},
		&models.AppConfig{},
	); err != nil {
		return err
	}
	return seedFilaments(db)
}
