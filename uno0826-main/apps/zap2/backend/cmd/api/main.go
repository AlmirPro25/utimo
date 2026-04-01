package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"manifest-architect/backend/internal/handlers"
	"manifest-architect/backend/internal/middleware"
	"manifest-architect/backend/internal/repository"
	"manifest-architect/backend/internal/services"
	"manifest-architect/backend/pkg/database"
)

func main() {
	_ = godotenv.Load(".env")

	db, err := database.NewPostgresDB()
	if err != nil {
		log.Fatalf("Falha ao conectar ao banco de dados: %v", err)
	}

	contactRepo := repository.NewContactRepository(db)
	mediaRepo := repository.NewMediaRepository(db)
	eventRepo, err := repository.NewFunnelEventRepository(db)
	if err != nil {
		log.Fatalf("Falha ao preparar persistencia de eventos: %v", err)
	}
	configRepo, err := repository.NewConfigRepository(db)
	if err != nil {
		log.Fatalf("Falha ao preparar persistencia de configuracao: %v", err)
	}
	configHandler := handlers.NewConfigHandler(configRepo)

	funnelService := services.NewFunnelService(contactRepo, mediaRepo, eventRepo, configHandler.GetConfigSnapshot)
	mediaService := services.NewMediaService(mediaRepo)
	analyticsService := services.NewAnalyticsService(contactRepo, eventRepo)

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.RequestID())
	r.Use(middleware.StructuredLogger())
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.CORSFromEnv())
	r.Use(middleware.RateLimitFromEnv())

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	apiV1 := r.Group("/api/v1")
	{
		messagingHandler := handlers.NewMessagingHandler(funnelService)
		apiV1.POST("/messaging/inbound", messagingHandler.InboundMessage)

		protected := apiV1.Group("")
		protected.Use(optionalBasicAuth())

		contactHandler := handlers.NewContactHandler(contactRepo, funnelService, eventRepo)
		protected.GET("/contacts", contactHandler.ListContacts)
		protected.GET("/contacts/:id", contactHandler.GetContactDetails)
		protected.PATCH("/contacts/:id", contactHandler.UpdateContactProfile)

		mediaHandler := handlers.NewMediaHandler(mediaService)
		protected.GET("/media", mediaHandler.ListMedia)
		protected.POST("/media", mediaHandler.UploadMedia)
		protected.GET("/media/:id", mediaHandler.GetMediaById)

		analyticsHandler := handlers.NewAnalyticsHandler(funnelService, analyticsService)
		protected.GET("/analytics/funnel-overview", analyticsHandler.GetFunnelOverview)
		protected.GET("/analytics/performance", analyticsHandler.GetPerformanceMetrics)

		protected.GET("/agent/config", configHandler.GetAgentConfig)
		protected.PATCH("/agent/config", configHandler.UpdateAgentConfig)

		systemHandler := handlers.NewSystemHandler(configHandler)
		protected.GET("/system/status", systemHandler.GetStatus)
		protected.GET("/system/adapter/session", systemHandler.GetAdapterSession)
		protected.POST("/system/adapter/reset", systemHandler.ResetAdapterSession)
		protected.POST("/system/adapter/mode", systemHandler.SetAdapterMode)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Go Backend rodando na porta %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Falha ao iniciar servidor:", err)
	}
}

func optionalBasicAuth() gin.HandlerFunc {
	user := os.Getenv("DASHBOARD_USER")
	pass := os.Getenv("DASHBOARD_PASS")
	if user == "" || pass == "" {
		return func(c *gin.Context) { c.Next() }
	}
	return gin.BasicAuth(gin.Accounts{user: pass})
}
