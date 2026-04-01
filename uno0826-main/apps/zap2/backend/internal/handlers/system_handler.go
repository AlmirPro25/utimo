package handlers

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

type providerStatus struct {
	Enabled   bool   `json:"enabled"`
	Model     string `json:"model"`
	HasAPIKey bool   `json:"hasApiKey"`
	MaskedKey string `json:"maskedKey"`
}

type systemStatusResponse struct {
	Providers map[string]providerStatus `json:"providers"`
	Adapter   map[string]string         `json:"adapter"`
}

type SystemHandler struct {
	configHandler *ConfigHandler
	adapterURL    string
	adapterToken  string
	httpClient    *http.Client
}

func NewSystemHandler(configHandler *ConfigHandler) *SystemHandler {
	adapterURL := os.Getenv("ADAPTER_INTERNAL_URL")
	if adapterURL == "" {
		adapterURL = "http://whatsapp-adapter:3001"
	}

	return &SystemHandler{
		configHandler: configHandler,
		adapterURL:    adapterURL,
		adapterToken:  os.Getenv("ADAPTER_TOKEN"),
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (h *SystemHandler) GetStatus(c *gin.Context) {
	cfg := h.configHandler.GetConfigSnapshot()

	providers := map[string]providerStatus{
		"gemini": {
			Enabled:   cfg.AIProviders.Gemini.Enabled,
			Model:     cfg.AIProviders.Gemini.Model,
			HasAPIKey: cfg.AIProviders.Gemini.APIKey != "",
			MaskedKey: maskSecret(cfg.AIProviders.Gemini.APIKey),
		},
		"openai": {
			Enabled:   cfg.AIProviders.OpenAI.Enabled,
			Model:     cfg.AIProviders.OpenAI.Model,
			HasAPIKey: cfg.AIProviders.OpenAI.APIKey != "",
			MaskedKey: maskSecret(cfg.AIProviders.OpenAI.APIKey),
		},
		"nvidia": {
			Enabled:   cfg.AIProviders.Nvidia.Enabled,
			Model:     cfg.AIProviders.Nvidia.Model,
			HasAPIKey: cfg.AIProviders.Nvidia.APIKey != "",
			MaskedKey: maskSecret(cfg.AIProviders.Nvidia.APIKey),
		},
		"codex": {
			Enabled:   cfg.AIProviders.Codex.Enabled,
			Model:     cfg.AIProviders.Codex.Model,
			HasAPIKey: cfg.AIProviders.Codex.APIKey != "",
			MaskedKey: maskSecret(cfg.AIProviders.Codex.APIKey),
		},
	}

	c.JSON(http.StatusOK, systemStatusResponse{
		Providers: providers,
		Adapter: map[string]string{
			"statusEndpoint": "/api/v1/system/adapter/session",
			"resetEndpoint":  "/api/v1/system/adapter/reset",
		},
	})
}

func (h *SystemHandler) GetAdapterSession(c *gin.Context) {
	res, payload, err := h.requestAdapter(http.MethodGet, "/api/v1/session/qr", nil)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"status":        "offline",
			"qrCodeDataUrl": "",
			"message":       "adapter indisponivel no momento",
		})
		return
	}
	c.Data(res.StatusCode, "application/json", payload)
}

func (h *SystemHandler) ResetAdapterSession(c *gin.Context) {
	res, payload, err := h.requestAdapter(http.MethodPost, "/api/v1/session/restart", []byte("{}"))
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"status":  "offline",
			"message": "adapter indisponivel no momento",
		})
		return
	}
	c.Data(res.StatusCode, "application/json", payload)
}

func (h *SystemHandler) SetAdapterMode(c *gin.Context) {
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "payload invalido"})
		return
	}
	res, payload, err := h.requestAdapter(http.MethodPost, "/api/v1/session/mode", body)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"status":  "offline",
			"message": "adapter indisponivel no momento",
		})
		return
	}
	c.Data(res.StatusCode, "application/json", payload)
}

func (h *SystemHandler) proxyToAdapter(c *gin.Context, method, path string, body []byte) {
	res, payload, err := h.requestAdapter(method, path, body)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "adapter indisponivel", "details": err.Error()})
		return
	}
	c.Data(res.StatusCode, "application/json", payload)
}

func (h *SystemHandler) requestAdapter(method, path string, body []byte) (*http.Response, []byte, error) {
	req, err := http.NewRequest(method, h.adapterURL+path, bytes.NewReader(body))
	if err != nil {
		return nil, nil, err
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if h.adapterToken != "" {
		req.Header.Set("X-Adapter-Token", h.adapterToken)
	}

	res, err := h.httpClient.Do(req)
	if err != nil {
		return nil, nil, err
	}

	payload, err := io.ReadAll(res.Body)
	res.Body.Close()
	if err != nil {
		return nil, nil, err
	}

	return res, payload, nil
}
