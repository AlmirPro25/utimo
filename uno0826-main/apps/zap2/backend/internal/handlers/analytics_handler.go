package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"manifest-architect/backend/internal/services"
)

type AnalyticsHandler struct {
	funnelService    *services.FunnelService
	analyticsService *services.AnalyticsService
}

func NewAnalyticsHandler(funnelService *services.FunnelService, analyticsService *services.AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{funnelService: funnelService, analyticsService: analyticsService}
}

func (h *AnalyticsHandler) GetFunnelOverview(c *gin.Context) {
	overview, err := h.funnelService.GetFunnelOverview()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao carregar overview do funil"})
		return
	}

	c.JSON(http.StatusOK, overview)
}

func (h *AnalyticsHandler) GetPerformanceMetrics(c *gin.Context) {
	metrics, err := h.analyticsService.GetPerformanceMetrics()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao carregar metricas"})
		return
	}

	c.JSON(http.StatusOK, metrics)
}
