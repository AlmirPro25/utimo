package handlers

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"manifest-architect/backend/internal/core"
)

type MessagingHandler struct {
	funnelService core.FunnelPort
}

func NewMessagingHandler(funnelService core.FunnelPort) *MessagingHandler {
	return &MessagingHandler{funnelService: funnelService}
}

func (h *MessagingHandler) InboundMessage(c *gin.Context) {
	// Protecao opcional de integracao entre adapter e backend.
	if token := os.Getenv("ADAPTER_TOKEN"); token != "" {
		if c.GetHeader("X-Adapter-Token") != token {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "token do adapter invalido"})
			return
		}
	}

	var inboundMessage core.InboundMessage
	if err := c.ShouldBindJSON(&inboundMessage); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "json invalido"})
		return
	}

	if err := h.funnelService.ProcessInboundMessage(inboundMessage); err != nil {
		log.Printf("[Handler] Erro ao processar mensagem no FunnelService: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "erro interno ao processar mensagem"})
		return
	}

	log.Printf("[Handler] Mensagem de %s processada com sucesso.", inboundMessage.ContactName)
	c.Status(http.StatusNoContent)
}
