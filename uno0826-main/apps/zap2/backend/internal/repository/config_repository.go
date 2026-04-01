package repository

import (
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"
	"manifest-architect/backend/internal/core"
)

const agentConfigKey = "agent_config"

type systemConfigRecord struct {
	ConfigKey  string    `gorm:"column:config_key;primaryKey;size:128"`
	ConfigJSON string    `gorm:"column:config_json;type:text;not null"`
	UpdatedAt  time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (systemConfigRecord) TableName() string {
	return "system_configs"
}

type ConfigRepository struct {
	db *gorm.DB
}

func NewConfigRepository(db *gorm.DB) (*ConfigRepository, error) {
	repo := &ConfigRepository{db: db}
	if err := repo.ensureTable(); err != nil {
		return nil, err
	}
	return repo, nil
}

func (r *ConfigRepository) ensureTable() error {
	ddl := `
CREATE TABLE IF NOT EXISTS system_configs (
    config_key VARCHAR(128) PRIMARY KEY,
    config_json TEXT NOT NULL,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);`
	return r.db.Exec(ddl).Error
}

func (r *ConfigRepository) Load() (*core.UserConfig, error) {
	var row systemConfigRecord
	err := r.db.Where("config_key = ?", agentConfigKey).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var cfg core.UserConfig
	if err := json.Unmarshal([]byte(row.ConfigJSON), &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (r *ConfigRepository) Save(config *core.UserConfig) error {
	raw, err := json.Marshal(config)
	if err != nil {
		return err
	}

	row := systemConfigRecord{
		ConfigKey:  agentConfigKey,
		ConfigJSON: string(raw),
	}
	return r.db.Save(&row).Error
}
