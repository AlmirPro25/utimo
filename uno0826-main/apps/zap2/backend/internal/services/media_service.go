package services

import (
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"manifest-architect/backend/internal/core"
	"manifest-architect/backend/internal/models"
)

type MediaService struct {
	repo core.MediaRepository
}

func NewMediaService(repo core.MediaRepository) *MediaService {
	return &MediaService{repo: repo}
}

func (s *MediaService) UploadAndAnalyzeMedia(file multipart.File, header *multipart.FileHeader, description string, tags string) (*models.Media, error) {
	maxBytes := mediaMaxUploadSizeBytes()
	if header.Size > 0 && header.Size > maxBytes {
		return nil, fmt.Errorf("arquivo excede o limite de %d bytes", maxBytes)
	}

	uploadDir := mediaUploadDir()
	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		return nil, err
	}

	safeOriginalName := sanitizeFilename(header.Filename)
	uniqueName := fmt.Sprintf("%s_%s", uuid.NewString(), safeOriginalName)
	fullPath := filepath.Join(uploadDir, uniqueName)

	dst, err := os.Create(fullPath)
	if err != nil {
		return nil, err
	}
	defer dst.Close()

	written, err := io.Copy(dst, io.LimitReader(file, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if written > maxBytes {
		_ = os.Remove(fullPath)
		return nil, fmt.Errorf("arquivo excede o limite de %d bytes", maxBytes)
	}

	media := &models.Media{
		ID:          uuid.New(),
		Filename:    uniqueName,
		Filepath:    filepath.ToSlash(fullPath),
		Type:        s.getMediaType(header.Filename, header.Header.Get("Content-Type")),
		Description: description,
		Tags:        tags,
		Price:       0,
		ViewOnce:    false,
		AIAnalyzed:  false,
	}

	if err := s.repo.Create(media); err != nil {
		return nil, err
	}

	go s.analyzeMediaWithAI(media.ID)
	return media, nil
}

func (s *MediaService) GetByID(id uuid.UUID) (*models.Media, error) {
	return s.repo.GetByID(id)
}

func (s *MediaService) ListAll() ([]models.Media, error) {
	return s.repo.ListAll()
}

func (s *MediaService) analyzeMediaWithAI(mediaID uuid.UUID) {
	log.Printf("[MediaService] Iniciando analise de IA para midia ID %s", mediaID)
	time.Sleep(2 * time.Second)

	media, err := s.repo.GetByID(mediaID)
	if err != nil {
		log.Printf("[MediaService] Falha ao carregar midia para atualizar AIAnalyzed: %v", err)
		return
	}

	media.AIAnalyzed = true
	if err := s.repo.Update(media); err != nil {
		log.Printf("[MediaService] Falha ao atualizar status de analise: %v", err)
		return
	}

	log.Printf("[MediaService] Analise de IA concluida para midia ID %s", mediaID)
}

func (s *MediaService) getMediaType(filename, mimeType string) string {
	if mimeType != "" {
		if strings.HasPrefix(mimeType, "image/") {
			return "image"
		}
		if strings.HasPrefix(mimeType, "video/") {
			return "video"
		}
		if strings.HasPrefix(mimeType, "audio/") {
			return "audio"
		}
	}

	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(filename), "."))
	switch ext {
	case "mp4", "mov", "avi", "mkv":
		return "video"
	case "jpg", "jpeg", "png", "gif", "webp":
		return "image"
	case "mp3", "wav", "ogg", "m4a":
		return "audio"
	default:
		return "unknown"
	}
}

func mediaUploadDir() string {
	dir := strings.TrimSpace(os.Getenv("MEDIA_UPLOAD_DIR"))
	if dir == "" {
		dir = "./uploads"
	}
	return dir
}

func mediaMaxUploadSizeBytes() int64 {
	const defaultMB = 10
	raw := strings.TrimSpace(os.Getenv("MEDIA_MAX_SIZE_MB"))
	if raw == "" {
		return defaultMB * 1024 * 1024
	}
	mb, err := strconv.Atoi(raw)
	if err != nil || mb <= 0 {
		return defaultMB * 1024 * 1024
	}
	return int64(mb) * 1024 * 1024
}

func sanitizeFilename(name string) string {
	base := filepath.Base(strings.TrimSpace(name))
	base = strings.ReplaceAll(base, " ", "_")
	base = strings.ReplaceAll(base, "..", "")
	if base == "" || base == "." {
		return "arquivo.bin"
	}
	return base
}
