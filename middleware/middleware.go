package middleware

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"zendgo/models"
	"zendgo/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)


func AuthMiddleware(db *gorm.DB) gin.HandlerFunc {
	apiKeyService := services.NewAPIKeyService(db)

	return func(c *gin.Context) {
		
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			
			authHeader := c.GetHeader("Authorization")
			if strings.HasPrefix(authHeader, "Bearer ") {
				apiKey = strings.TrimPrefix(authHeader, "Bearer ")
			}
		}

		if apiKey == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "API key is required",
				"message": "Please provide your API key in X-API-Key header or Authorization: Bearer header",
			})
			c.Abort()
			return
		}

		
		validKey, err := apiKeyService.ValidateAPIKey(apiKey)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				c.JSON(http.StatusUnauthorized, gin.H{
					"success": false,
					"error":   "Invalid API key",
					"message": "The provided API key is not valid or has been revoked",
				})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{
					"success": false,
					"error":   "Failed to validate API key",
					"message": err.Error(),
				})
			}
			c.Abort()
			return
		}

		
		c.Set("api_key", validKey.Key)
		c.Set("api_key_id", validKey.ID)
		c.Set("rate_limit", validKey.RateLimit)
		c.Set("rate_window", validKey.RateWindow)

		c.Next()
	}
}


func RateLimitMiddleware(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey, exists := c.Get("api_key")
		if !exists {
			c.Next()
			return
		}

		rateLimit, _ := c.Get("rate_limit")
		rateWindow, _ := c.Get("rate_window")

		limit := rateLimit.(int)
		window := rateWindow.(int)

		endpoint := c.Request.URL.Path

		
		var rateLimitRecord models.RateLimit
		resetAt := time.Now().Add(time.Duration(window) * time.Second)

		result := db.Where("api_key = ? AND endpoint = ? AND reset_at > ?", apiKey, endpoint, time.Now()).First(&rateLimitRecord)

		if result.Error == gorm.ErrRecordNotFound {
			
			rateLimitRecord = models.RateLimit{
				APIKey:    apiKey.(string),
				Endpoint:  endpoint,
				Count:     1,
				ResetAt:   resetAt,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}
			db.Create(&rateLimitRecord)
		} else if result.Error == nil {
			
			if rateLimitRecord.Count >= limit {
				c.JSON(http.StatusTooManyRequests, gin.H{
					"success": false,
					"error":   "Rate limit exceeded",
					"message": "You have exceeded your rate limit. Please try again later.",
					"retry_after": time.Until(rateLimitRecord.ResetAt).Seconds(),
				})
				c.Abort()
				return
			}

			rateLimitRecord.Count++
			rateLimitRecord.UpdatedAt = time.Now()
			db.Save(&rateLimitRecord)
		} else {
			c.Next()
			return
		}

		// Set rate limit headers (fixed: use strconv.Itoa instead of string(rune()))
		c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", limit))
		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", limit - rateLimitRecord.Count))
		c.Header("X-RateLimit-Reset", fmt.Sprintf("%d", rateLimitRecord.ResetAt.Unix()))

		c.Next()
	}
}


func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization, X-API-Key")
		c.Header("Access-Control-Expose-Headers", "X-RateLimit-Limit, X-RateLimit-Remaining, X-RateLimit-Reset")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}


func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		statusCode := c.Writer.Status()

		
		if len(query) > 0 {
			path += "?" + query
		}

		c.Set("latency", latency)
		c.Set("status_code", statusCode)
	}
}
