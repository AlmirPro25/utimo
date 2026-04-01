package repository

import (
	"time"

	"gorm.io/gorm"
	"manifest-architect/backend/internal/core"
	"manifest-architect/backend/internal/models"
)

type FunnelEventRepository struct {
	db *gorm.DB
}

func NewFunnelEventRepository(db *gorm.DB) (core.FunnelEventRepository, error) {
	repo := &FunnelEventRepository{db: db}
	if err := repo.ensureTable(); err != nil {
		return nil, err
	}
	return repo, nil
}

func (r *FunnelEventRepository) ensureTable() error {
	ddl := `
CREATE TABLE IF NOT EXISTS funnel_events (
    id INTEGER PRIMARY KEY,
    contact_id VARCHAR(255) NOT NULL,
    event_type VARCHAR(255) NOT NULL,
    stage VARCHAR(255),
    action_type VARCHAR(255),
    probability DECIMAL(5, 2) NOT NULL DEFAULT 0.00,
    churn_risk DECIMAL(5, 2) NOT NULL DEFAULT 0.00,
    metadata TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);`
	return r.db.Exec(ddl).Error
}

func (r *FunnelEventRepository) Create(event *models.FunnelEvent) error {
	return r.db.Create(event).Error
}

func (r *FunnelEventRepository) ListByTypeBetween(eventType string, from, to time.Time) ([]models.FunnelEvent, error) {
	var events []models.FunnelEvent
	err := r.db.
		Where("event_type = ? AND created_at >= ? AND created_at < ?", eventType, from, to).
		Order("created_at asc").
		Find(&events).Error
	if err != nil {
		return nil, err
	}
	return events, nil
}
