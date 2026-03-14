package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"zendgo/cache"
	"zendgo/config"
	"zendgo/database"
	"zendgo/handlers"
	"zendgo/middleware"
	"zendgo/services"

	"github.com/gin-gonic/gin"
)

func main() {
	
	cfg := config.LoadConfig()

	
	if err := database.InitDB(cfg); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	db := database.GetDB()

	
	memCache := cache.NewMemoryCache()

	
	whatsappService := services.NewWhatsAppService(db, memCache)

	
	apiKeyHandler := handlers.NewAPIKeyHandler(db)
	sessionHandler := handlers.NewSessionHandler(db, whatsappService)
	messageHandler := handlers.NewMessageHandler(db, whatsappService)
	buttonHandler := handlers.NewButtonHandler(db, whatsappService)

	
	ginMode := os.Getenv("GIN_MODE")
	if ginMode == "" {
		ginMode = gin.ReleaseMode
	}
	gin.SetMode(ginMode)

	
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.LoggerMiddleware())
	r.Use(middleware.CORSMiddleware())
	r.LoadHTMLGlob("templates/*")


	r.GET("/", func(c *gin.Context) {
		c.HTML(200, "index.html", gin.H{
			"title": "ZendGo - WhatsApp Gateway",
		})
	})


	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "ZendGo WhatsApp Gateway",
			"version": "1.0.0",
		})
	})

	
	r.GET("/docs", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"success": true,
			"service": "ZendGo WhatsApp Gateway",
			"version": "1.0.0",
			"documentation": gin.H{
				"endpoints": gin.H{
					"health": "GET /health",
					"docs": "GET /docs",
					"apiKeys": gin.H{
						"create": "POST /api/keys",
						"list": "GET /api/keys",
						"get": "GET /api/keys/:key",
						"update": "PUT /api/keys/:key",
						"revoke": "DELETE /api/keys/:key",
						"delete": "DELETE /api/keys/:key/permanent",
					},
					"sessions": gin.H{
						"create": "POST /api/sessions",
						"list": "GET /api/sessions",
						"get": "GET /api/sessions/:session_id",
						"status": "GET /api/sessions/:session_id/status",
						"pair": "POST /api/sessions/:session_id/pair",
						"disconnect": "POST /api/sessions/:session_id/disconnect",
						"delete": "DELETE /api/sessions/:session_id",
					},
					"messages": gin.H{
						"text": "POST /api/messages/text",
						"image": "POST /api/messages/image",
						"video": "POST /api/messages/video",
						"document": "POST /api/messages/document",
						"audio": "POST /api/messages/audio",
						"location": "POST /api/messages/location",
						"contact": "POST /api/messages/contact",
						"cta-button": "POST /api/messages/cta-button",
						"list": "POST /api/messages/list",
					},
					"history": gin.H{
						"list": "GET /api/messages/history",
						"detail": "GET /api/messages/history/:id",
					},
				},
				"authentication": "Include API key in X-API-Key header or Authorization header: Bearer <your-api-key>",
				"footer": "Powered by zendgo.web.id",
			},
		})
	})

	
	api := r.Group("/api")
	{
		
		keys := api.Group("/keys")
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
				sessions.POST("", sessionHandler.CreateSession)
				sessions.GET("", sessionHandler.ListSessions)
				sessions.GET("/:session_id", sessionHandler.GetSession)
				sessions.GET("/:session_id/status", sessionHandler.GetSessionStatus)
				sessions.POST("/:session_id/pair", sessionHandler.GeneratePairingCode)
				sessions.POST("/:session_id/disconnect", sessionHandler.DisconnectSession)
				sessions.DELETE("/:session_id", sessionHandler.DeleteSession)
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
				messages.GET("/history", messageHandler.GetMessageLogs)
				messages.GET("/history/:id", messageHandler.GetMessageDetail)
				
				
				messages.POST("/cta-button", buttonHandler.SendCTAButtonMessage)
				messages.POST("/list", buttonHandler.SendListMessage)
			}
		}
	}

	
	go func() {
		log.Printf("Starting ZendGo WhatsApp Gateway on port %s", cfg.Port)
		log.Printf("Environment: %s", ginMode)
		log.Printf("Database: PostgreSQL (%s:%s)", cfg.DBHost, cfg.DBPort)
		log.Printf("Rate Limit: %d requests per %d seconds", cfg.RateLimitCount, cfg.RateLimitWindow)

		if err := r.Run(":" + cfg.Port); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down ZendGo WhatsApp Gateway...")
}
