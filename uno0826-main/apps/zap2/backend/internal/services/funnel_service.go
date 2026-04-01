package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"manifest-architect/backend/internal/core"
	"manifest-architect/backend/internal/models"
)

type FunnelService struct {
	contactRepo     core.ContactRepository
	mediaRepo       core.MediaRepository
	eventRepo       core.FunnelEventRepository
	scoringEngine   core.LeadScoringEngine
	codexRelay      *codexRelay
	httpClient      *http.Client
	configSnapshot  func() core.UserConfig
	defaultCodexMod string
}

func NewFunnelService(contactRepo core.ContactRepository, mediaRepo core.MediaRepository, eventRepo core.FunnelEventRepository, configSnapshot func() core.UserConfig) *FunnelService {
	defaultCodexModel := os.Getenv("CODEX_MODEL")
	if defaultCodexModel == "" {
		defaultCodexModel = "gpt-5.4-mini"
	}

	return &FunnelService{
		contactRepo:     contactRepo,
		mediaRepo:       mediaRepo,
		eventRepo:       eventRepo,
		scoringEngine:   core.NewLeadScoringEngine(),
		codexRelay:      newCodexRelay(),
		configSnapshot:  configSnapshot,
		defaultCodexMod: defaultCodexModel,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

func (s *FunnelService) ProcessInboundMessage(message core.InboundMessage) error {
	log.Printf("[FunnelService] Processando mensagem de %s: %s", message.ContactName, message.Body)

	contact, err := s.contactRepo.GetByNumber(message.From)
	if err != nil {
		return err
	}

	previousStage := ""
	if contact == nil {
		contact = &models.Contact{
			ID:     message.From,
			Number: message.From,
			Name:   message.ContactName,
			Stage:  string(core.StageCold),
		}
	} else if contact.Name == "" && message.ContactName != "" {
		contact.Name = message.ContactName
		previousStage = contact.Stage
	}
	if previousStage == "" {
		previousStage = contact.Stage
	}

	// Garante que o contato exista antes de salvar historico com FK.
	if err := s.contactRepo.CreateOrUpdate(contact); err != nil {
		return err
	}

	s.recordFunnelEvent(contact.ID, "inbound_received", contact.Stage, "message_received", float64(contact.PurchaseIntent), 0, map[string]any{
		"bodyLength": len(strings.TrimSpace(message.Body)),
	})

	if previousStage != "" && previousStage != contact.Stage {
		s.recordFunnelEvent(contact.ID, "stage_transition", contact.Stage, "auto_scoring", float64(contact.PurchaseIntent), 0, map[string]any{
			"fromStage": previousStage,
			"toStage":   contact.Stage,
		})
	}
	if previousStage != string(core.StageClient) && contact.Stage == string(core.StageClient) {
		s.recordFunnelEvent(contact.ID, "sale_closed", contact.Stage, "auto_stage_change", 100, 0, map[string]any{
			"revenue": 0,
		})
	}

	inboundAt := inboundTimestamp(message.Timestamp)
	inboundMessage := models.ConversationMessage{
		ContactID: contact.ID,
		Role:      "user",
		Body:      message.Body,
		Timestamp: inboundAt,
	}
	if err := s.contactRepo.AddConversationMessage(&inboundMessage); err != nil {
		return err
	}

	messages, err := s.contactRepo.GetConversationHistory(contact.ID)
	if err != nil {
		return err
	}
	if len(messages) == 0 {
		messages = []models.ConversationMessage{inboundMessage}
	}

	leadScore, purchaseIntent, stage := s.scoringEngine.CalculateScore(contact, messages)
	contact.LeadScore = leadScore
	contact.PurchaseIntent = purchaseIntent
	contact.Stage = string(stage)
	contact.LastInteraction = inboundAt

	if err := s.contactRepo.CreateOrUpdate(contact); err != nil {
		return err
	}

	if s.autoReplyEnabled() {
		s.tryAutoReply(message, contact)
	}

	return nil
}

func (s *FunnelService) GetFunnelContext(contactID string) (*core.FunnelContext, error) {
	contact, err := s.contactRepo.GetByID(contactID)
	if err != nil {
		return nil, err
	}
	if contact == nil {
		return nil, fmt.Errorf("contato nao encontrado")
	}

	return &core.FunnelContext{
		ContactID:       contactID,
		Stage:           core.FunnelStage(contact.Stage),
		LeadScore:       contact.LeadScore,
		PurchaseIntent:  contact.PurchaseIntent,
		NextBestAction:  "follow_up",
		LastInteraction: contact.LastInteraction,
		Summary:         "Contexto atualizado a partir das interacoes recentes.",
	}, nil
}

func (s *FunnelService) GetFunnelOverview() (*core.FunnelOverview, error) {
	allContacts, err := s.contactRepo.List(0, 1000)
	if err != nil {
		return nil, err
	}

	stages := make(map[core.FunnelStage]int)
	for _, contact := range allContacts {
		stages[core.FunnelStage(contact.Stage)]++
	}

	return &core.FunnelOverview{
		TotalContacts: len(allContacts),
		Stages:        stages,
	}, nil
}

func (s *FunnelService) autoReplyEnabled() bool {
	v := strings.TrimSpace(strings.ToLower(os.Getenv("AUTO_REPLY_ENABLED")))
	return v == "" || v == "1" || v == "true" || v == "yes"
}

func (s *FunnelService) tryAutoReply(message core.InboundMessage, contact *models.Contact) {
	if strings.TrimSpace(message.Body) == "" {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	prompt := buildCodexPrompt(message, contact)
	reply, err := s.codexRelay.GenerateReply(ctx, s.resolveCodexModel(), prompt)
	if err != nil {
		log.Printf("[FunnelService] Falha no relay Codex: %v", err)
		return
	}

	if strings.TrimSpace(reply) == "" {
		return
	}

	if err := s.sendOutboundMessage(message.From, reply); err != nil {
		log.Printf("[FunnelService] Falha ao enviar resposta via adapter: %v", err)
		return
	}

	log.Printf("[FunnelService] Resposta automatica enviada para %s", message.From)
}

func buildCodexPrompt(message core.InboundMessage, contact *models.Contact) string {
	suggestion := "Objetivo: avancar para proximo passo comercial com clareza e sem insistencia."
	if contact.PurchaseIntent >= 70 {
		suggestion = "Objetivo: fechar agendamento ou proposta agora com CTA direto."
	} else if contact.LeadScore >= 60 {
		suggestion = "Objetivo: qualificar rapidamente e sugerir acao concreta (demo, chamada, proposta)."
	}

	return fmt.Sprintf(
		"Contexto local do sistema:\n- Contato: %s\n- Telefone: %s\n- Stage: %s\n- LeadScore: %d\n- PurchaseIntent: %d\n- Sugestao local: %s\n\nMensagem recebida do cliente:\n\"%s\"\n\nTarefa:\n1) Responder em pt-BR em ate 3 frases.\n2) Ser objetivo e comercial.\n3) Incluir um proximo passo claro.\n4) Nao inventar preco, prazo ou disponibilidade.",
		contact.Name,
		contact.Number,
		contact.Stage,
		contact.LeadScore,
		contact.PurchaseIntent,
		suggestion,
		message.Body,
	)
}

func (s *FunnelService) resolveCodexModel() string {
	model := s.defaultCodexMod
	if s.configSnapshot != nil {
		cfg := s.configSnapshot()
		if m := strings.TrimSpace(cfg.AIProviders.Codex.Model); m != "" {
			model = m
		}
	}
	if model == "" {
		model = "gpt-5.4-mini"
	}
	return model
}

func (s *FunnelService) sendOutboundMessage(to, text string) error {
	adapterURL := os.Getenv("ADAPTER_INTERNAL_URL")
	if adapterURL == "" {
		adapterURL = "http://localhost:3001"
	}
	adapterToken := os.Getenv("ADAPTER_TOKEN")

	payload := map[string]string{
		"to":      to,
		"message": text,
	}
	raw, _ := json.Marshal(payload)

	req, err := http.NewRequest(http.MethodPost, adapterURL+"/api/v1/messaging/outbound", bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if adapterToken != "" {
		req.Header.Set("X-Adapter-Token", adapterToken)
	}

	res, err := s.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(res.Body, 2048))
		return fmt.Errorf("adapter retornou %d: %s", res.StatusCode, strings.TrimSpace(string(body)))
	}

	return nil
}

func inboundTimestamp(raw int64) time.Time {
	if raw <= 0 {
		return time.Now()
	}
	// whatsapp-web.js envia timestamp em segundos unix.
	return time.Unix(raw, 0)
}

func (s *FunnelService) recordFunnelEvent(contactID, eventType, stage, actionType string, probability, churnRisk float64, metadata map[string]any) {
	if s.eventRepo == nil || contactID == "" || eventType == "" {
		return
	}
	raw, _ := json.Marshal(metadata)
	event := &models.FunnelEvent{
		ContactID:   contactID,
		EventType:   eventType,
		Stage:       stage,
		ActionType:  actionType,
		Probability: probability,
		ChurnRisk:   churnRisk,
		Metadata:    string(raw),
		CreatedAt:   time.Now(),
	}
	if err := s.eventRepo.Create(event); err != nil {
		log.Printf("[FunnelService] Falha ao persistir evento %s: %v", eventType, err)
	}
}
