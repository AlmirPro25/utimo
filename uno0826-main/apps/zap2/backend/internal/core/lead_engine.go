package core

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"manifest-architect/backend/internal/models"
)

// InboundMessage representa uma mensagem de entrada do WhatsApp Adapter.
type InboundMessage struct {
	ID          string `json:"id"`
	From        string `json:"from"`
	To          string `json:"to"`
	Timestamp   int64  `json:"timestamp"`
	Body        string `json:"body"`
	ContactName string `json:"contactName"`
}

// UserConfig representa a configuracao global do agente de IA.
type ProviderCredentials struct {
	Enabled bool   `json:"enabled"`
	Model   string `json:"model"`
	APIKey  string `json:"apiKey"`
}

type AIProvidersConfig struct {
	Gemini ProviderCredentials `json:"gemini"`
	OpenAI ProviderCredentials `json:"openai"`
	Nvidia ProviderCredentials `json:"nvidia"`
	Codex  ProviderCredentials `json:"codex"`
}

// UserConfig representa a configuracao global do agente de IA.
type UserConfig struct {
	CommunicationStyle string            `json:"communicationStyle"`
	ForbiddenTerms     []string          `json:"forbiddenTerms"`
	ResponseLength     int               `json:"responseLength"`
	ProactiveInterval  string            `json:"proactiveInterval"`
	AIProviders        AIProvidersConfig `json:"aiProviders"`
}

// FunnelContext representa o estado atual de um lead no funil de vendas.
type FunnelContext struct {
	ContactID       string      `json:"contactId"`
	Stage           FunnelStage `json:"stage"`
	LeadScore       int         `json:"leadScore"`
	PurchaseIntent  int         `json:"purchaseIntent"`
	NextBestAction  string      `json:"nextBestAction"`
	LastInteraction time.Time   `json:"lastInteraction"`
	Summary         string      `json:"summary"`
}

// FunnelStage representa o estagio de um lead.
type FunnelStage string

const (
	StageUnknown   FunnelStage = "desconhecido"
	StageCold      FunnelStage = "lead_frio"
	StageWarm      FunnelStage = "lead_morno"
	StageHot       FunnelStage = "lead_quente"
	StageClient    FunnelStage = "cliente"
	StageRecurrent FunnelStage = "cliente_recorrente"
)

// FunnelOverview representa o resumo geral dos leads por estagio.
type FunnelOverview struct {
	TotalContacts int                 `json:"totalContacts"`
	Stages        map[FunnelStage]int `json:"stages"`
}

// LeadScoringEngine e a interface para o motor de pontuacao de leads.
type LeadScoringEngine interface {
	CalculateScore(contact *models.Contact, messages []models.ConversationMessage) (int, int, FunnelStage)
}

func NewLeadScoringEngine() LeadScoringEngine {
	return &defaultLeadScoringEngine{}
}

type defaultLeadScoringEngine struct{}

func (e *defaultLeadScoringEngine) CalculateScore(contact *models.Contact, messages []models.ConversationMessage) (int, int, FunnelStage) {
	engagementScore := len(messages) * 2

	purchaseIntent := 0
	lastUserMessageBody := ""
	if len(messages) > 0 {
		lastUserMessageBody = messages[len(messages)-1].Body
	}

	keywords := []string{"pix", "pagamento", "valor", "comprar", "preco", "preÃ§o"}
	for _, kw := range keywords {
		if containsIgnoreCase(lastUserMessageBody, kw) {
			purchaseIntent = 80
			break
		}
	}

	if engagementScore > 10 && purchaseIntent == 0 {
		purchaseIntent = 40
	}

	var stage FunnelStage
	if purchaseIntent >= 70 {
		stage = StageHot
	} else if engagementScore >= 10 {
		stage = StageWarm
	} else if engagementScore > 0 {
		stage = StageCold
	} else {
		stage = StageUnknown
	}

	leadScore := (engagementScore * 2) + purchaseIntent
	if leadScore > 100 {
		leadScore = 100
	}

	return leadScore, purchaseIntent, stage
}

func containsIgnoreCase(s, sub string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(sub))
}

// ContactRepository define a interface para persistencia de contatos.
type ContactRepository interface {
	GetByID(id string) (*models.Contact, error)
	GetByNumber(number string) (*models.Contact, error)
	List(offset, limit int) ([]models.Contact, error)
	CreateOrUpdate(contact *models.Contact) error
	GetConversationHistory(contactID string) ([]models.ConversationMessage, error)
	AddConversationMessage(message *models.ConversationMessage) error
}

// MediaRepository define a interface para persistencia de midias.
type MediaRepository interface {
	GetByID(id uuid.UUID) (*models.Media, error)
	ListAll() ([]models.Media, error)
	Create(media *models.Media) error
	Update(media *models.Media) error
	Delete(id uuid.UUID) error
}

// FunnelPort define as acoes do funil de vendas.
type FunnelPort interface {
	ProcessInboundMessage(message InboundMessage) error
	GetFunnelContext(contactID string) (*FunnelContext, error)
	GetFunnelOverview() (*FunnelOverview, error)
}

// AgentConfigStore define persistencia da configuracao do agente.
type AgentConfigStore interface {
	Load() (*UserConfig, error)
	Save(config *UserConfig) error
}

// FunnelEventRepository define persistencia e consulta de eventos do funil.
type FunnelEventRepository interface {
	Create(event *models.FunnelEvent) error
	ListByTypeBetween(eventType string, from, to time.Time) ([]models.FunnelEvent, error)
}
