package services

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const codexResponsesURL = "https://chatgpt.com/backend-api/codex/responses"

type codexRelay struct {
	client       *http.Client
	instructions string
	origin       string
	userAgent    string
}

func newCodexRelay() *codexRelay {
	instructions := os.Getenv("CODEX_INSTRUCTIONS")
	if instructions == "" {
		instructions = "Voce e um assistente comercial objetivo em portugues do Brasil. Responda curto, util e sem inventar dados."
	}

	origin := os.Getenv("FRONTEND_ORIGIN")
	if origin == "" {
		origin = "http://localhost:3000"
	}

	return &codexRelay{
		client: &http.Client{
			Timeout: 45 * time.Second,
		},
		instructions: instructions,
		origin:       origin,
		userAgent:    "manifest-architect/1.0",
	}
}

func (r *codexRelay) GenerateReply(ctx context.Context, model, prompt string) (string, error) {
	token, err := loadCodexAccessToken()
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(model) == "" {
		model = "gpt-5.4-mini"
	}

	payload := map[string]any{
		"model":        model,
		"instructions": r.instructions,
		"input": []map[string]any{
			{
				"type": "message",
				"role": "user",
				"content": []map[string]any{
					{
						"type": "input_text",
						"text": prompt,
					},
				},
			},
		},
		"tools":  []any{},
		"stream": true,
		"store":  false,
	}

	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, codexResponsesURL, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", r.userAgent)
	req.Header.Set("Origin", r.origin)

	res, err := r.client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()

	if res.StatusCode >= 400 {
		raw, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
		return "", fmt.Errorf("codex relay http %d: %s", res.StatusCode, strings.TrimSpace(string(raw)))
	}

	output, err := parseCodexSSE(res.Body)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(output) == "" {
		return "", errors.New("resposta vazia do codex")
	}
	return strings.TrimSpace(output), nil
}

type codexAuthFile struct {
	Tokens struct {
		AccessToken string `json:"access_token"`
	} `json:"tokens"`
}

func loadCodexAccessToken() (string, error) {
	authPath := resolveCodexAuthPath()
	raw, err := os.ReadFile(authPath)
	if err != nil {
		return "", fmt.Errorf("nao foi possivel ler auth do codex em %s: %w", authPath, err)
	}

	var auth codexAuthFile
	if err := json.Unmarshal(raw, &auth); err != nil {
		return "", fmt.Errorf("auth do codex invalido: %w", err)
	}
	if auth.Tokens.AccessToken == "" {
		return "", errors.New("access_token ausente no auth do codex")
	}

	exp, ok := jwtExp(auth.Tokens.AccessToken)
	if ok && time.Now().After(exp) {
		return "", errors.New("token do codex expirado; rode 'codex login' novamente")
	}

	return auth.Tokens.AccessToken, nil
}

func resolveCodexAuthPath() string {
	if codexHome := os.Getenv("CODEX_HOME"); codexHome != "" {
		return filepath.Join(codexHome, "auth.json")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ".codex/auth.json"
	}
	return filepath.Join(home, ".codex", "auth.json")
}

func jwtExp(token string) (time.Time, bool) {
	parts := strings.Split(token, ".")
	if len(parts) < 2 {
		return time.Time{}, false
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return time.Time{}, false
	}
	var payload map[string]any
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return time.Time{}, false
	}

	switch v := payload["exp"].(type) {
	case float64:
		return time.Unix(int64(v), 0), true
	case int64:
		return time.Unix(v, 0), true
	default:
		return time.Time{}, false
	}
}

func parseCodexSSE(r io.Reader) (string, error) {
	scanner := bufio.NewScanner(r)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	var out strings.Builder
	var doneText string
	var completedResponse map[string]any

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "" || data == "[DONE]" {
			continue
		}

		var evt map[string]any
		if err := json.Unmarshal([]byte(data), &evt); err != nil {
			continue
		}

		t, _ := evt["type"].(string)
		switch t {
		case "response.output_text.delta":
			if delta, ok := evt["delta"].(string); ok {
				out.WriteString(delta)
			}
		case "response.output_text.done":
			if text, ok := evt["text"].(string); ok {
				doneText = text
			}
		case "response.completed":
			if resp, ok := evt["response"].(map[string]any); ok {
				completedResponse = resp
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return "", err
	}

	if out.Len() > 0 {
		return out.String(), nil
	}
	if strings.TrimSpace(doneText) != "" {
		return doneText, nil
	}

	if completedResponse != nil {
		fallback := extractOutputText(completedResponse)
		if fallback != "" {
			return fallback, nil
		}
	}

	return "", nil
}

func extractOutputText(response map[string]any) string {
	itemsRaw, ok := response["output"].([]any)
	if !ok {
		return ""
	}

	var out strings.Builder
	for _, item := range itemsRaw {
		itemMap, ok := item.(map[string]any)
		if !ok {
			continue
		}
		contentRaw, ok := itemMap["content"].([]any)
		if !ok {
			continue
		}
		for _, c := range contentRaw {
			cm, ok := c.(map[string]any)
			if !ok {
				continue
			}
			if text, ok := cm["text"].(string); ok {
				out.WriteString(text)
			}
		}
	}
	return strings.TrimSpace(out.String())
}
