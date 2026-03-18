package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"zendgo/cache"
	"zendgo/config"
	"zendgo/database"
	"zendgo/handlers"
	"zendgo/middleware"
	"zendgo/services"
	"zendgo/storage"
	"zendgo/utils/logger"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

var (
	version   = "1.0.0"
	buildTime = "development"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Load config
	cfg := config.LoadConfig()

	
	logger.Init(cfg.LogLevel, cfg.LogFormat)
	log := logger.GetLogger("main")

	log.Info().Str("version", version).Str("environment", cfg.Environment).Msg("Starting ZendGo WhatsApp Gateway")

	
	gin.SetMode(cfg.GinMode)

	
	if err := database.InitDB(cfg); err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize database")
	}
	db := database.GetDB()

	
	memCache := cache.NewMemoryCache()
	log.Info().Int("initial_capacity", memCache.Count()).Msg("Memory cache initialized")

	
	sessionStore, err := storage.NewFileSessionStore(cfg.SessionDir)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize file session store")
	}
	log.Info().Str("base_dir", cfg.SessionDir).Msg("File session store initialized")

	whatsappService := services.NewWhatsAppService(db, memCache, sessionStore, cfg.SessionDir)
	
	// Restore sessions in background
	go func() {
		// Wait a bit for everything to settle
		time.Sleep(5 * time.Second)
		whatsappService.RestoreSessions()
	}()

	webhookService := services.NewWebhookService(db, sessionStore)
	auditService := services.NewAuditService(db)
	queueService := services.NewMessageQueueService(db, 5, whatsappService) 

	
	apiKeyHandler := handlers.NewAPIKeyHandler(db)
	sessionHandler := handlers.NewSessionHandler(db, whatsappService)
	messageHandler := handlers.NewMessageHandler(db, whatsappService, sessionStore)
	buttonHandler := handlers.NewButtonHandler(whatsappService, sessionStore)
	healthHandler := handlers.NewHealthHandler(db)
	metricsHandler := handlers.NewMetricsHandler(db)
	webhookHandler := handlers.NewWebhookHandler(db, webhookService)
	auditHandler := handlers.NewAuditHandler(auditService)
	templateHandler := handlers.NewMessageTemplateHandler(db)

	
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.LoggerMiddleware())
	r.Use(middleware.CORSMiddleware())
	r.Use(middleware.SecurityHeadersMiddleware())
	r.Use(middleware.RequestIDMiddleware())
	r.LoadHTMLGlob("templates/*")

	
	setupRoutes(r, cfg, db, sessionStore, healthHandler, metricsHandler, apiKeyHandler, sessionHandler, messageHandler, buttonHandler, webhookHandler, auditHandler, templateHandler, whatsappService)

	
	addr := ":" + cfg.Port
	server := &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  60 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	
	go func() {
		log.Info().
			Str("address", addr).
			Str("environment", cfg.Environment).
			Str("log_level", cfg.LogLevel).
			Str("log_format", cfg.LogFormat).
			Bool("tls_enabled", cfg.EnableTLS).
			Msg("HTTP server started")

		log.Info().Str("database", "PostgreSQL").Str("host", cfg.DBHost).Str("port", cfg.DBPort).Msg("Database connected")
		log.Info().Int("rate_limit", cfg.RateLimitCount).Int("window_seconds", cfg.RateLimitWindow).Msg("Rate limiting configured")

		var err error
		if cfg.EnableTLS && cfg.TLSCertFile != "" && cfg.TLSKeyFile != "" {
			log.Info().Str("cert_file", cfg.TLSCertFile).Str("key_file", cfg.TLSKeyFile).Msg("Starting HTTPS server")
			err = server.ListenAndServeTLS(cfg.TLSCertFile, cfg.TLSKeyFile)
		} else {
			if cfg.EnableTLS {
				log.Warn().Msg("TLS enabled but certificate files not configured, falling back to HTTP")
			}
			err = server.ListenAndServe()
		}

		if err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("Server failed to start")
		}
	}()

	
	if cfg.EnableMetrics {
		go startMetricsServer(cfg.MetricsPort, metricsHandler, log)
	}

	
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	<-quit

	log.Info().Msg("Shutdown signal received")

	
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	log.Info().Msg("Shutting down server...")

	if err := server.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("Server forced to shutdown")
	}

	
	log.Info().Msg("Disconnecting WhatsApp clients...")
	whatsappService.DisconnectAll()

	
	log.Info().Msg("Shutting down webhook service...")
	webhookService.Shutdown()

	
	log.Info().Msg("Shutting down queue service...")
	queueService.Shutdown()

	log.Info().Msg("ZendGo WhatsApp Gateway stopped")
}

func setupRoutes(
	r *gin.Engine,
	cfg *config.Config,
	db *gorm.DB,
	sessionStore *storage.FileSessionStore,
	healthHandler *handlers.HealthHandler,
	metricsHandler *handlers.MetricsHandler,
	apiKeyHandler *handlers.APIKeyHandler,
	sessionHandler *handlers.SessionHandler,
	messageHandler *handlers.MessageHandler,
	buttonHandler *handlers.ButtonHandler,
	webhookHandler *handlers.WebhookHandler,
	auditHandler *handlers.AuditHandler,
	templateHandler *handlers.MessageTemplateHandler,
	whatsappService *services.WhatsAppService,
) {
	
	
	fileSessionHandler := handlers.NewFileSessionHandler(sessionStore, whatsappService)
	fileWebhookHandler := handlers.NewFileWebhookHandler(sessionStore)
	fileTemplateHandler := handlers.NewFileTemplateHandler(sessionStore)
	
	r.GET("/", func(c *gin.Context) {
		c.HTML(200, "index.html", gin.H{
			"title":   "ZendGo - Enterprise WhatsApp Gateway",
			"version": version,
		})
	})

	
	r.GET("/health", healthHandler.Health)
	r.GET("/ready", healthHandler.Ready)
	r.GET("/live", healthHandler.Live)
	r.GET("/stats", healthHandler.Stats)

	
	r.GET("/metrics", metricsHandler.Metrics)
	r.GET("/metrics/json", metricsHandler.MetricsJSON)

	
	r.GET("/docs", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"success":     true,
			"service":     "ZendGo WhatsApp Gateway",
			"version":     version,
			"environment": cfg.Environment,
			"documentation": gin.H{
				"endpoints": gin.H{
					"health": gin.H{
						"list":   "GET /health",
						"ready":  "GET /ready",
						"live":   "GET /live",
						"stats":  "GET /stats",
						"detailed": "GET /health?detailed=true",
					},
					"metrics": gin.H{
						"prometheus": "GET /metrics",
						"json":       "GET /metrics/json",
					},
					"docs": "GET /docs",
					"apiKeys": gin.H{
						"create":   "POST /api/keys",
						"list":     "GET /api/keys",
						"get":      "GET /api/keys/:key",
						"update":   "PUT /api/keys/:key",
						"revoke":   "DELETE /api/keys/:key",
						"delete":   "DELETE /api/keys/:key/permanent",
					},
					"sessions": gin.H{
						"create":     "POST /api/sessions",
						"list":       "GET /api/sessions",
						"get":        "GET /api/sessions/:session_id",
						"status":     "GET /api/sessions/:session_id/status",
						"pair":       "POST /api/sessions/:session_id/pair",
						"pair_qr":    "POST /api/sessions/:session_id/pair/qr",
						"disconnect": "POST /api/sessions/:session_id/disconnect",
						"delete":     "DELETE /api/sessions/:session_id",
					},
					"messages": gin.H{
						"text":     "POST /api/messages/text",
						"image":    "POST /api/messages/image",
						"video":    "POST /api/messages/video",
						"document": "POST /api/messages/document",
						"audio":    "POST /api/messages/audio",
						"location": "POST /api/messages/location",
						"contact":  "POST /api/messages/contact",
						"cta-button": "POST /api/messages/cta-button",
						"list":     "POST /api/messages/list",
						"history":  "GET /api/messages/history",
						"detail":   "GET /api/messages/history/:id",
					},
				},
				"authentication": "Include API key in X-API-Key header or Authorization header: Bearer <your-api-key>",
				"footer":         "Powered by zendgo.web.id",
			},
		})
	})

	
	api := r.Group("/api")
	{

	keys := api.Group("/keys")
	keys.Use(middleware.AdminSecurityMiddleware())
	{
		keys.POST("", apiKeyHandler.CreateAPIKey)
		keys.GET("", apiKeyHandler.ListAPIKeys)
		keys.GET("/:key", apiKeyHandler.GetAPIKey)
		keys.DELETE("/:key", apiKeyHandler.RevokeAPIKey)
		keys.PUT("/:key", apiKeyHandler.UpdateAPIKey)
		keys.DELETE("/:key/permanent", apiKeyHandler.DeleteAPIKey)
	}
		
		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware(db))
		protected.Use(middleware.RateLimitMiddleware(db))
		{
			
			sessions := protected.Group("/sessions")
			{
				sessions.POST("", fileSessionHandler.CreateSession)
				sessions.GET("", fileSessionHandler.ListSessions)
				sessions.GET("/:session_id", fileSessionHandler.GetSession)
				sessions.GET("/:session_id/status", fileSessionHandler.GetSessionStatus)
				sessions.POST("/:session_id/pair", fileSessionHandler.GeneratePairingCode)
				sessions.POST("/:session_id/pair/qr", fileSessionHandler.GeneratePairingQR)
				sessions.POST("/:session_id/disconnect", fileSessionHandler.DisconnectSession)
				sessions.DELETE("/:session_id", fileSessionHandler.DeleteSession)
			}


			messages := protected.Group("/messages")
			{
				messages.POST("/text", messageHandler.SendTextMessage)
				messages.POST("/image", messageHandler.SendImageMessage)
				messages.POST("/video", messageHandler.SendVideoMessage)
				messages.POST("/document", messageHandler.SendDocumentMessage)
				messages.POST("/audio", messageHandler.SendAudioMessage)
				messages.POST("/location", messageHandler.SendLocationMessage)
				messages.POST("/contact", messageHandler.SendContactMessage)
				
				// Specific Button Endpoints
				buttonGroup := messages.Group("/button")
				{
					buttonGroup.POST("/cta-url", buttonHandler.SendCTAUrl)
					buttonGroup.POST("/cta-call", buttonHandler.SendCTACall)
					buttonGroup.POST("/cta-copy", buttonHandler.SendCTACopy)
					buttonGroup.POST("/quick-reply", buttonHandler.SendQuickReply)
					buttonGroup.POST("/mix", buttonHandler.SendFullButtonMessage) // Legacy
				}
				
				messages.GET("/history", messageHandler.GetMessageLogs)
				messages.GET("/history/:id", messageHandler.GetMessageDetail)
			}


			webhooks := protected.Group("/sessions/:session_id/webhooks")
			{
				webhooks.POST("", fileWebhookHandler.CreateWebhook)
				webhooks.GET("", fileWebhookHandler.ListWebhooks)
				webhooks.GET("/events", fileTemplateHandler.GetWebhookEvents)
				webhooks.DELETE("/:id", fileWebhookHandler.DeleteWebhook)
			}


			audit := protected.Group("/audit")
			{
				audit.GET("/logs", auditHandler.GetAuditLogs)
				audit.GET("/summary", auditHandler.GetAuditSummary)
			}


			templates := protected.Group("/sessions/:session_id/templates")
			{
				templates.POST("", fileTemplateHandler.CreateTemplate)
				templates.GET("", fileTemplateHandler.ListTemplates)
				templates.GET("/:id", fileTemplateHandler.GetTemplate)
				templates.PUT("/:id", fileTemplateHandler.UpdateTemplate)
				templates.DELETE("/:id", fileTemplateHandler.DeleteTemplate)
				templates.POST("/:id/render", fileTemplateHandler.RenderTemplate)
			}
		}
	}
}

func startMetricsServer(port string, metricsHandler *handlers.MetricsHandler, log zerolog.Logger) {
	mux := http.NewServeMux()
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		
		c, _ := gin.CreateTestContext(w)
		c.Request = r
		metricsHandler.Metrics(c)
	})

	addr := ":" + port
	metricsServer := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Info().Str("address", addr).Msg("Metrics server started")

	if err := metricsServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Error().Err(err).Msg("Metrics server failed")
	}
}
