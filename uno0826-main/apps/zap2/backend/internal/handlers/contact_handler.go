package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"manifest-architect/backend/internal/core"
	"manifest-architect/backend/internal/models"
)

type ContactHandler struct {
	repo          core.ContactRepository
	funnelService core.FunnelPort
	eventRepo     core.FunnelEventRepository
}

func NewContactHandler(repo core.ContactRepository, funnelService core.FunnelPort, eventRepo core.FunnelEventRepository) *ContactHandler {
	return &ContactHandler{repo: repo, funnelService: funnelService, eventRepo: eventRepo}
}

func (h *ContactHandler) ListContacts(c *gin.Context) {
	limit := 20
	offset := 0

	if raw := c.Query("limit"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 && n <= 200 {
			limit = n
		}
	}
	if raw := c.Query("offset"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n >= 0 {
			offset = n
		}
	}

	contacts, err := h.repo.List(offset, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao listar contatos"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"contacts": contacts, "limit": limit, "offset": offset})
}

func (h *ContactHandler) GetContactDetails(c *gin.Context) {
	id := c.Param("id")

	contact, err := h.repo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao buscar contato"})
		return
	}
	if contact == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "contato nao encontrado"})
		return
	}

	context, err := h.funnelService.GetFunnelContext(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao montar contexto do funil"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"contact": contact, "funnelContext": context})
}

type updateContactRequest struct {
	Name            *string  `json:"name"`
	Profile         *string  `json:"profile"`
	ForbiddenTopics *string  `json:"forbiddenTopics"`
	Stage           *string  `json:"stage"`
	SaleRevenue     *float64 `json:"saleRevenue"`
}

func (h *ContactHandler) UpdateContactProfile(c *gin.Context) {
	id := c.Param("id")

	var req updateContactRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "payload invalido"})
		return
	}

	contact, err := h.repo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao buscar contato"})
		return
	}
	if contact == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "contato nao encontrado"})
		return
	}
	previousStage := contact.Stage

	if req.Name != nil {
		contact.Name = *req.Name
	}
	if req.Profile != nil {
		contact.Profile = *req.Profile
	}
	if req.ForbiddenTopics != nil {
		contact.ForbiddenTopics = *req.ForbiddenTopics
	}
	if req.Stage != nil {
		contact.Stage = *req.Stage
	}

	if err := h.repo.CreateOrUpdate(contact); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao atualizar contato"})
		return
	}
	h.recordManualStageEvents(contact.ID, previousStage, contact.Stage, req.SaleRevenue)

	c.JSON(http.StatusOK, contact)
}

func (h *ContactHandler) recordManualStageEvents(contactID, previousStage, currentStage string, saleRevenue *float64) {
	if h.eventRepo == nil || previousStage == currentStage {
		return
	}
	metaRaw, _ := json.Marshal(map[string]any{
		"fromStage": previousStage,
		"toStage":   currentStage,
		"source":    "manual_update",
	})
	_ = h.eventRepo.Create(&models.FunnelEvent{
		ContactID:   contactID,
		EventType:   "stage_transition",
		Stage:       currentStage,
		ActionType:  "manual_update",
		Probability: 0,
		ChurnRisk:   0,
		Metadata:    string(metaRaw),
		CreatedAt:   time.Now(),
	})

	if previousStage != string(core.StageClient) && currentStage == string(core.StageClient) {
		revenue := 0.0
		if saleRevenue != nil && *saleRevenue > 0 {
			revenue = *saleRevenue
		}
		revenueRaw, _ := json.Marshal(map[string]any{
			"revenue": revenue,
			"source":  "manual_update",
		})
		_ = h.eventRepo.Create(&models.FunnelEvent{
			ContactID:   contactID,
			EventType:   "sale_closed",
			Stage:       currentStage,
			ActionType:  "manual_update",
			Probability: 100,
			ChurnRisk:   0,
			Metadata:    string(revenueRaw),
			CreatedAt:   time.Now(),
		})
	}
}
