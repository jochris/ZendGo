package main

import (
	"context"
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
	"zendgo/utils/logger"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

var (
	version   = "1.0.0"
	buildTime = "development"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Initialize structured logging
	logger.Init(cfg.LogLevel, cfg.LogFormat)
	log := logger.GetLogger("main")

	log.Info().Str("version", version).Str("environment", cfg.Environment).Msg("Starting ZendGo WhatsApp Gateway")

	// Set Gin mode based on config
	gin.SetMode(cfg.GinMode)

	// Initialize database
	if err := database.InitDB(cfg); err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize database")
	}
	db := database.GetDB()

	// Initialize cache
	memCache := cache.NewMemoryCache()
	log.Info().Int("initial_capacity", memCache.Count()).Msg("Memory cache initialized")

	// Initialize WhatsApp service
	whatsappService := services.NewWhatsAppService(db, memCache)

	// Initialize handlers
	apiKeyHandler := handlers.NewAPIKeyHandler(db)
	sessionHandler := handlers.NewSessionHandler(db, whatsappService)
	messageHandler := handlers.NewMessageHandler(db, whatsappService)
	buttonHandler := handlers.NewButtonHandler(db, whatsappService)
	healthHandler := handlers.NewHealthHandler(db)
	metricsHandler := handlers.NewMetricsHandler(db)

	// Create Gin router
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.LoggerMiddleware())
	r.Use(middleware.CORSMiddleware())
	r.LoadHTMLGlob("templates/*")

	// Setup routes
	setupRoutes(r, cfg, db, healthHandler, metricsHandler, apiKeyHandler, sessionHandler, messageHandler, buttonHandler)

	// Create HTTP server
	addr := ":" + cfg.Port
	server := &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Start server in goroutine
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

	// Start metrics server if enabled
	if cfg.EnableMetrics {
		go startMetricsServer(cfg.MetricsPort, metricsHandler, log)
	}

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	<-quit

	log.Info().Msg("Shutdown signal received")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	log.Info().Msg("Shutting down server...")

	if err := server.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("Server forced to shutdown")
	}

	// Disconnect WhatsApp clients
	log.Info().Msg("Disconnecting WhatsApp clients...")
	whatsappService.DisconnectAll()

	log.Info().Msg("ZendGo WhatsApp Gateway stopped")
}

func setupRoutes(
	r *gin.Engine,
	cfg *config.Config,
	db *gorm.DB,
	healthHandler *handlers.HealthHandler,
	metricsHandler *handlers.MetricsHandler,
	apiKeyHandler *handlers.APIKeyHandler,
	sessionHandler *handlers.SessionHandler,
	messageHandler *handlers.MessageHandler,
	buttonHandler *handlers.ButtonHandler,
) {
	// Static routes (no auth required)
	r.GET("/", func(c *gin.Context) {
		c.HTML(200, "index.html", gin.H{
			"title":   "ZendGo - Enterprise WhatsApp Gateway",
			"version": version,
		})
	})

	// Health endpoints
	r.GET("/health", healthHandler.Health)
	r.GET("/ready", healthHandler.Ready)
	r.GET("/live", healthHandler.Live)
	r.GET("/stats", healthHandler.Stats)

	// Metrics endpoints
	r.GET("/metrics", metricsHandler.Metrics)
	r.GET("/metrics/json", metricsHandler.MetricsJSON)

	// API documentation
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

	// API routes
	api := r.Group("/api")
	{
		// API Key routes (no auth required for creation)
		keys := api.Group("/keys")
		{
			keys.POST("", apiKeyHandler.CreateAPIKey)
			keys.GET("", apiKeyHandler.ListAPIKeys)
			keys.GET("/:key", apiKeyHandler.GetAPIKey)
			keys.DELETE("/:key", apiKeyHandler.RevokeAPIKey)
			keys.PUT("/:key", apiKeyHandler.UpdateAPIKey)
			keys.DELETE("/:key/permanent", apiKeyHandler.DeleteAPIKey)
		}

		// Protected routes
		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware(db))
		protected.Use(middleware.RateLimitMiddleware(db))
		{
			// Session routes
			sessions := protected.Group("/sessions")
			{
				sessions.POST("", sessionHandler.CreateSession)
				sessions.GET("", sessionHandler.ListSessions)
				sessions.GET("/:session_id", sessionHandler.GetSession)
				sessions.GET("/:session_id/status", sessionHandler.GetSessionStatus)
				sessions.POST("/:session_id/pair", sessionHandler.GeneratePairingCode)
				sessions.POST("/:session_id/disconnect", sessionHandler.DisconnectSession)
				sessions.DELETE("/:session_id", sessionHandler.DeleteSession)
			}

			// Message routes
			messages := protected.Group("/messages")
			{
				messages.POST("/text", messageHandler.SendTextMessage)
				messages.POST("/image", messageHandler.SendImageMessage)
				messages.POST("/video", messageHandler.SendVideoMessage)
				messages.POST("/document", messageHandler.SendDocumentMessage)
				messages.POST("/audio", messageHandler.SendAudioMessage)
				messages.POST("/location", messageHandler.SendLocationMessage)
				messages.POST("/contact", messageHandler.SendContactMessage)
				messages.GET("/history", messageHandler.GetMessageLogs)
				messages.GET("/history/:id", messageHandler.GetMessageDetail)

				messages.POST("/cta-button", buttonHandler.SendCTAButtonMessage)
				messages.POST("/list", buttonHandler.SendListMessage)
			}
		}
	}
}

func startMetricsServer(port string, metricsHandler *handlers.MetricsHandler, log zerolog.Logger) {
	mux := http.NewServeMux()
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		// Create a fake gin context for the metrics handler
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
