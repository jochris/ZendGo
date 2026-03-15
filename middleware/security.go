package middleware

import (
	"bytes"
	"net/http"

	"zendgo/config"
	"zendgo/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)


func IPWhitelistMiddleware(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey, exists := c.Get("api_key")
		if !exists {
			c.Next()
			return
		}

		clientIP := c.ClientIP()
		
		
		var blacklistCount int64
		db.Model(&models.IPWhitelist{}).
			Where("api_key = ? AND type = ? AND ip_address = ?", apiKey, "blacklist", clientIP).
			Count(&blacklistCount)

		if blacklistCount > 0 {
			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"error":   "Access denied",
				"message": "Your IP address is blacklisted",
			})
			c.Abort()
			return
		}

		
		var whitelistCount int64
		db.Model(&models.IPWhitelist{}).
			Where("api_key = ? AND type = ?", apiKey, "whitelist").
			Count(&whitelistCount)

		
		if whitelistCount > 0 {
			var allowedIP int64
			db.Model(&models.IPWhitelist{}).
				Where("api_key = ? AND type = ? AND ip_address = ?", apiKey, "whitelist", clientIP).
				Count(&allowedIP)

			if allowedIP == 0 {
				c.JSON(http.StatusForbidden, gin.H{
					"success": false,
					"error":   "Access denied",
					"message": "Your IP address is not in the whitelist",
				})
				c.Abort()
				return
			}
		}

		c.Next()
	}
}


func AuditMiddleware(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		
		blw := &bodyLogWriter{body: bytes.NewBufferString(""), ResponseWriter: c.Writer}
		c.Writer = blw

		
		c.Next()

		
		apiKey, _ := c.Get("api_key")
		if apiKey == "" {
			return
		}

		
		auditLog := &models.AuditLog{
			APIKey:       apiKey.(string),
			Action:       c.Request.Method,
			Resource:     "api:" + c.Request.URL.Path,
			IPAddress:    c.ClientIP(),
			UserAgent:    c.Request.UserAgent(),
			StatusCode:   c.Writer.Status(),
			RequestBody:  "", 
			ResponseBody: blw.body.String(),
		}

		db.Create(auditLog)
	}
}

type bodyLogWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w *bodyLogWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}


func SecurityHeadersMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		
		c.Header("X-Frame-Options", "DENY")
		
		
		c.Header("X-Content-Type-Options", "nosniff")
		
		
		c.Header("X-XSS-Protection", "1; mode=block")
		
		
		c.Header("Content-Security-Policy", "default-src 'self'")
		
		
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		
		
		c.Header("Permissions-Policy", "geolocation=(), microphone=(), camera=()")

		c.Next()
	}
}


func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = generateRequestID()
		}
		
		c.Set("request_id", requestID)
		c.Header("X-Request-ID", requestID)
		
		c.Next()
	}
}

func AdminSecurityMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		adminKey := c.GetHeader("X-admin-key")
		clientIP := c.ClientIP()

		// Check Admin Key
		if adminKey != "" && adminKey == config.AppConfig.AdminKey {
			c.Next()
			return
		}

		// Check IP Whitelist
		if len(config.AppConfig.AdminIPWhitelist) > 0 {
			for _, allowedIP := range config.AppConfig.AdminIPWhitelist {
				if clientIP == allowedIP {
					c.Next()
					return
				}
			}
		}

		// If neither is valid
		c.JSON(http.StatusForbidden, gin.H{
			"success": false,
			"error":   "Access denied",
			"message": "Valid X-admin-key or whitelisted IP address is required",
		})
		c.Abort()
	}
}

func generateRequestID() string {
	
	
	return randomString(16)
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[i%len(letters)]
	}
	return string(b)
}
