package handlers

import (
	"log"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"manifest-architect/backend/internal/core"
)

type ConfigHandler struct {
	mu     sync.RWMutex
	config core.UserConfig
	store  core.AgentConfigStore
}

func NewConfigHandler(store core.AgentConfigStore) *ConfigHandler {
	cfg := defaultConfig()

	if store != nil {
		if persisted, err := store.Load(); err != nil {
			log.Printf("[ConfigHandler] Falha ao carregar configuracao persistida: %v", err)
		} else if persisted != nil {
			cfg = *persisted
		}
	}

	return &ConfigHandler{
		config: cfg,
		store:  store,
	}
}

func (h *ConfigHandler) GetConfigSnapshot() core.UserConfig {
	h.mu.RLock()
	cfg := h.config
	h.mu.RUnlock()
	return cfg
}

func (h *ConfigHandler) GetAgentConfig(c *gin.Context) {
	h.mu.RLock()
	cfg := h.config
	h.mu.RUnlock()

	cfg.AIProviders.Gemini.APIKey = maskSecret(cfg.AIProviders.Gemini.APIKey)
	cfg.AIProviders.OpenAI.APIKey = maskSecret(cfg.AIProviders.OpenAI.APIKey)
	cfg.AIProviders.Nvidia.APIKey = maskSecret(cfg.AIProviders.Nvidia.APIKey)
	cfg.AIProviders.Codex.APIKey = maskSecret(cfg.AIProviders.Codex.APIKey)

	c.JSON(http.StatusOK, cfg)
}

func (h *ConfigHandler) UpdateAgentConfig(c *gin.Context) {
	var updated core.UserConfig
	if err := c.ShouldBindJSON(&updated); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	h.mu.Lock()
	if isMasked(updated.AIProviders.Gemini.APIKey) {
		updated.AIProviders.Gemini.APIKey = h.config.AIProviders.Gemini.APIKey
	}
	if isMasked(updated.AIProviders.OpenAI.APIKey) {
		updated.AIProviders.OpenAI.APIKey = h.config.AIProviders.OpenAI.APIKey
	}
	if isMasked(updated.AIProviders.Nvidia.APIKey) {
		updated.AIProviders.Nvidia.APIKey = h.config.AIProviders.Nvidia.APIKey
	}
	if isMasked(updated.AIProviders.Codex.APIKey) {
		updated.AIProviders.Codex.APIKey = h.config.AIProviders.Codex.APIKey
	}

	if h.store != nil {
		if err := h.store.Save(&updated); err != nil {
			h.mu.Unlock()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao persistir configuracao"})
			return
		}
	}

	h.config = updated
	cfg := h.config
	h.mu.Unlock()

	cfg.AIProviders.Gemini.APIKey = maskSecret(cfg.AIProviders.Gemini.APIKey)
	cfg.AIProviders.OpenAI.APIKey = maskSecret(cfg.AIProviders.OpenAI.APIKey)
	cfg.AIProviders.Nvidia.APIKey = maskSecret(cfg.AIProviders.Nvidia.APIKey)
	cfg.AIProviders.Codex.APIKey = maskSecret(cfg.AIProviders.Codex.APIKey)

	c.JSON(http.StatusOK, cfg)
}

func maskSecret(v string) string {
	if v == "" {
		return ""
	}
	if len(v) <= 6 {
		return "******"
	}
	return v[:3] + "***" + v[len(v)-3:]
}

func isMasked(v string) bool {
	return len(v) >= 3 && containsMask(v)
}

func containsMask(v string) bool {
	for _, r := range v {
		if r == '*' {
			return true
		}
	}
	return false
}

func defaultConfig() core.UserConfig {
	return core.UserConfig{
		CommunicationStyle: "direto",
		ForbiddenTerms:     []string{"macho", "gatinha"},
		ResponseLength:     150,
		ProactiveInterval:  "*/30 * * * *",
		AIProviders: core.AIProvidersConfig{
			Gemini: core.ProviderCredentials{Enabled: true, Model: "gemini-2.5-flash"},
			OpenAI: core.ProviderCredentials{Enabled: false, Model: "gpt-5-mini"},
			Nvidia: core.ProviderCredentials{Enabled: false, Model: "meta/llama-3.1-70b-instruct"},
			Codex:  core.ProviderCredentials{Enabled: true, Model: "gpt-5.4-mini"},
		},
	}
}
