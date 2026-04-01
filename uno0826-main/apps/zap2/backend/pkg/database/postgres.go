package database

import (
	"log"
	"os"
	"path/filepath"
	"strings"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"manifest-architect/backend/internal/models"
)

func NewPostgresDB() (*gorm.DB, error) {
	dsn := os.Getenv("DATABASE_URL")
	allowSQLiteFallback := strings.EqualFold(os.Getenv("ALLOW_SQLITE_FALLBACK"), "true")
	sqlitePath := os.Getenv("SQLITE_PATH")
	if sqlitePath == "" {
		sqlitePath = "./data/manifest.db"
	}

	if dsn == "" {
		if allowSQLiteFallback {
			return openSQLite(sqlitePath)
		}
		return nil, gorm.ErrInvalidDB
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		if allowSQLiteFallback {
			log.Printf("Postgres indisponivel, ativando fallback SQLite em %s: %v", sqlitePath, err)
			return openSQLite(sqlitePath)
		}
		return nil, err
	}

	// Em producao, o schema ja e criado por migrations (schema.sql).
	// Habilite DB_AUTOMIGRATE=true apenas em desenvolvimento.
	if os.Getenv("DB_AUTOMIGRATE") == "true" {
		if err := db.AutoMigrate(
			&models.Contact{},
			&models.ConversationMessage{},
			&models.Media{},
		); err != nil {
			return nil, err
		}
	}

	return db, nil
}

func openSQLite(path string) (*gorm.DB, error) {
	dir := filepath.Dir(path)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}

	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// SQLite local precisa de schema automatico para funcionar sem migrations SQL de Postgres.
	if err := db.AutoMigrate(
		&models.Contact{},
		&models.ConversationMessage{},
		&models.Media{},
	); err != nil {
		return nil, err
	}

	return db, nil
}
