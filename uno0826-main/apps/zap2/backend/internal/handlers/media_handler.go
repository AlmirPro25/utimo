package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"manifest-architect/backend/internal/services"
)

type MediaHandler struct {
	mediaService *services.MediaService
}

func NewMediaHandler(mediaService *services.MediaService) *MediaHandler {
	return &MediaHandler{mediaService: mediaService}
}

func (h *MediaHandler) ListMedia(c *gin.Context) {
	media, err := h.mediaService.ListAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao listar midias"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"media": media})
}

func (h *MediaHandler) GetMediaById(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de midia invalido"})
		return
	}

	media, err := h.mediaService.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "midia nao encontrada"})
		return
	}

	c.JSON(http.StatusOK, media)
}

func (h *MediaHandler) UploadMedia(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "arquivo nao enviado"})
		return
	}
	defer file.Close()

	description := c.PostForm("description")
	tags := c.PostForm("tags")

	media, err := h.mediaService.UploadAndAnalyzeMedia(file, header, description, tags)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao salvar midia"})
		return
	}

	c.JSON(http.StatusCreated, media)
}
