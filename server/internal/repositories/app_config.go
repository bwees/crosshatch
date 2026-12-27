package repositories

import (
	"context"
	"errors"

	"crosshatch/internal/database/models"

	"gorm.io/gorm"
)

type AppConfigRepository struct {
	db *gorm.DB
}

// Get returns an empty value for a key that is not stored.
func (r *AppConfigRepository) Get(ctx context.Context, key string) (string, error) {
	config := models.AppConfig{}
	err := r.db.WithContext(ctx).First(&config, "key = ?", key).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil
	}
	return config.Value, err
}

func (r *AppConfigRepository) Create(ctx context.Context, configs ...models.AppConfig) error {
	return r.db.WithContext(ctx).Create(&configs).Error
}

func NewAppConfigRepository(db *gorm.DB) *AppConfigRepository {
	return &AppConfigRepository{db: db}
}
