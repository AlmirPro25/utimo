package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Contact representa um lead no sistema.
type Contact struct {
	ID              string         `json:"id" gorm:"primaryKey"`
	Number          string         `json:"number" gorm:"uniqueIndex"`
	Name            string         `json:"name"`
	Stage           string         `json:"stage" gorm:"default:'desconhecido'"`
	LeadScore       int            `json:"leadScore" gorm:"default:0"`
	PurchaseIntent  int            `json:"purchaseIntent" gorm:"default:0"`
	LastInteraction time.Time      `json:"lastInteraction"`
	Profile         string         `json:"profile" gorm:"type:text"`
	ForbiddenTopics string         `json:"forbiddenTopics" gorm:"type:text"`
	CreatedAt       time.Time      `json:"createdAt"`
	UpdatedAt       time.Time      `json:"updatedAt"`
	DeletedAt       gorm.DeletedAt `json:"-" gorm:"index"`
}

// ConversationMessage representa uma mensagem no historico de conversas.
type ConversationMessage struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	ContactID string         `json:"contactId" gorm:"index"`
	Role      string         `json:"role" gorm:"default:'user'"`
	Body      string         `json:"body" gorm:"type:text"`
	Timestamp time.Time      `json:"timestamp"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

// Media representa um item na galeria de midias.
type Media struct {
	ID          uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey"`
	Filename    string         `json:"filename" gorm:"uniqueIndex"`
	Filepath    string         `json:"filepath" gorm:"type:text"`
	Type        string         `json:"type"`
	Description string         `json:"description" gorm:"type:text"`
	Tags        string         `json:"tags" gorm:"type:text"`
	Price       float64        `json:"price"`
	ViewOnce    bool           `json:"viewOnce"`
	AIAnalyzed  bool           `json:"aiAnalyzed"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

// PerformanceMetrics representa as metricas de performance do dashboard.
type PerformanceMetrics struct {
	TotalLeads       int             `json:"totalLeads"`
	TotalSales       int             `json:"totalSales"`
	ConversionRate   float64         `json:"conversionRate"`
	EngagementRate   float64         `json:"engagementRate"`
	SalesToday       int             `json:"salesToday"`
	RevenueToday     float64         `json:"revenueToday"`
	RecentLeadScores []int           `json:"recentLeadScores"`
	FunnelChartData  FunnelChartData `json:"funnelChartData"`
}

// FunnelChartData representa os dados do grafico de funil.
type FunnelChartData struct {
	Stages []string `json:"stages"`
	Data   []int    `json:"data"`
}

// FunnelEvent representa um evento operacional do funil.
type FunnelEvent struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	ContactID   string    `json:"contactId" gorm:"index"`
	EventType   string    `json:"eventType"`
	Stage       string    `json:"stage"`
	ActionType  string    `json:"actionType"`
	Probability float64   `json:"probability"`
	ChurnRisk   float64   `json:"churnRisk"`
	Metadata    string    `json:"metadata" gorm:"type:text"`
	CreatedAt   time.Time `json:"createdAt"`
}
