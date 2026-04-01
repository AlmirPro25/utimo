package repository

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
	"manifest-architect/backend/internal/core"
	"manifest-architect/backend/internal/models"
)

type MediaRepository struct {
	db *gorm.DB
}

func NewMediaRepository(db *gorm.DB) core.MediaRepository {
	return &MediaRepository{db: db}
}

func (r *MediaRepository) GetByID(id uuid.UUID) (*models.Media, error) {
	var media models.Media
	if err := r.db.First(&media, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &media, nil
}

func (r *MediaRepository) ListAll() ([]models.Media, error) {
	var media []models.Media
	if err := r.db.Order("created_at desc").Find(&media).Error; err != nil {
		return nil, err
	}
	return media, nil
}

func (r *MediaRepository) Create(media *models.Media) error {
	return r.db.Create(media).Error
}

func (r *MediaRepository) Update(media *models.Media) error {
	return r.db.Save(media).Error
}

func (r *MediaRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Media{}, "id = ?", id).Error
}
