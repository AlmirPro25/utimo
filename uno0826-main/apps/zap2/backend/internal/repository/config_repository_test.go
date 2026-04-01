package repository

import (
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"manifest-architect/backend/internal/core"
)

func TestConfigRepositorySaveAndLoad(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("falha ao abrir sqlite em memoria: %v", err)
	}

	repo, err := NewConfigRepository(db)
	if err != nil {
		t.Fatalf("falha ao criar repo de config: %v", err)
	}

	cfg := &core.UserConfig{
		CommunicationStyle: "consultivo",
		ForbiddenTerms:     []string{"foo"},
		ResponseLength:     200,
		ProactiveInterval:  "*/15 * * * *",
		AIProviders: core.AIProvidersConfig{
			Codex: core.ProviderCredentials{Enabled: true, Model: "gpt-5.4-mini", APIKey: "secret"},
		},
	}

	if err := repo.Save(cfg); err != nil {
		t.Fatalf("falha ao salvar config: %v", err)
	}

	loaded, err := repo.Load()
	if err != nil {
		t.Fatalf("falha ao carregar config: %v", err)
	}
	if loaded == nil {
		t.Fatal("config carregada nao pode ser nil")
	}
	if loaded.CommunicationStyle != cfg.CommunicationStyle {
		t.Fatalf("communicationStyle esperado %q obtido %q", cfg.CommunicationStyle, loaded.CommunicationStyle)
	}
	if loaded.AIProviders.Codex.Model != cfg.AIProviders.Codex.Model {
		t.Fatalf("modelo codex esperado %q obtido %q", cfg.AIProviders.Codex.Model, loaded.AIProviders.Codex.Model)
	}
	if loaded.AIProviders.Codex.APIKey != cfg.AIProviders.Codex.APIKey {
		t.Fatalf("api key codex esperada %q obtida %q", cfg.AIProviders.Codex.APIKey, loaded.AIProviders.Codex.APIKey)
	}
}
