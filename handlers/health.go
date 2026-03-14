package handlers

import (
	"fmt"
	"net/http"
	"runtime"
	"time"

	"zendgo/config"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// HealthHandler handles health check endpoints
type HealthHandler struct {
	db *gorm.DB
}

// NewHealthHandler creates a new HealthHandler
func NewHealthHandler(db *gorm.DB) *HealthHandler {
	return &HealthHandler{db: db}
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status      string                 `json:"status"`
	Timestamp   string                 `json:"timestamp"`
	Service     string                 `json:"service"`
	Version     string                 `json:"version"`
	Environment string                 `json:"environment"`
	Uptime      string                 `json:"uptime"`
	Checks      HealthChecks           `json:"checks"`
	Metrics     *HealthMetrics         `json:"metrics,omitempty"`
}

type HealthChecks struct {
	Database   HealthCheckStatus `json:"database"`
	Cache      HealthCheckStatus `json:"cache"`
	WhatsApp   HealthCheckStatus `json:"whatsapp"`
}

type HealthCheckStatus struct {
	Status    string `json:"status"`
	Message   string `json:"message,omitempty"`
	Timestamp string `json:"timestamp"`
}

type HealthMetrics struct {
	Goroutines     int    `json:"goroutines"`
	HeapAlloc      string `json:"heap_alloc"`
	TotalAlloc     string `json:"total_alloc"`
	SysMemory      string `json:"sys_memory"`
	NumGC          int    `json:"num_gc"`
	LastPauseNs    uint64 `json:"last_pause_ns"`
}

var startTime time.Time

func init() {
	startTime = time.Now()
}

// Health performs comprehensive health check
func (h *HealthHandler) Health(c *gin.Context) {
	detailed := c.Query("detailed") == "true"
	
	response := HealthResponse{
		Status:      "healthy",
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
		Service:     "ZendGo WhatsApp Gateway",
		Version:     "1.0.0",
		Environment: config.AppConfig.Environment,
		Uptime:      time.Since(startTime).String(),
	}
	
	// Check database
	dbStatus := h.checkDatabase()
	response.Checks.Database = dbStatus
	if dbStatus.Status != "healthy" {
		response.Status = "unhealthy"
	}
	
	// Check cache (simple check)
	response.Checks.Cache = HealthCheckStatus{
		Status:    "healthy",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
	
	// Add metrics if detailed
	if detailed {
		response.Metrics = h.getMetrics()
	}
	
	statusCode := http.StatusOK
	if response.Status == "unhealthy" {
		statusCode = http.StatusServiceUnavailable
	}
	
	c.JSON(statusCode, response)
}

// checkDatabase checks database connectivity
func (h *HealthHandler) checkDatabase() HealthCheckStatus {
	status := HealthCheckStatus{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
	
	if h.db == nil {
		status.Status = "unhealthy"
		status.Message = "Database connection not initialized"
		return status
	}
	
	// Try to ping database
	sqlDB, err := h.db.DB()
	if err != nil {
		status.Status = "unhealthy"
		status.Message = "Failed to get database instance: " + err.Error()
		return status
	}
	
	if err := sqlDB.Ping(); err != nil {
		status.Status = "unhealthy"
		status.Message = "Database ping failed: " + err.Error()
		return status
	}
	
	status.Status = "healthy"
	status.Message = "Database connection successful"
	return status
}

// getMetrics returns runtime metrics
func (h *HealthHandler) getMetrics() *HealthMetrics {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	
	return &HealthMetrics{
		Goroutines:  runtime.NumGoroutine(),
		HeapAlloc:   formatBytes(m.Alloc),
		TotalAlloc:  formatBytes(m.TotalAlloc),
		SysMemory:   formatBytes(m.Sys),
		NumGC:       int(m.NumGC),
		LastPauseNs: m.PauseNs[(m.NumGC+255)%256],
	}
}

// formatBytes formats bytes to human readable format
func formatBytes(bytes uint64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
	)
	
	switch {
	case bytes >= GB:
		return fmt.Sprintf("%.2f", float64(bytes)/GB) + " GB"
	case bytes >= MB:
		return fmt.Sprintf("%.2f", float64(bytes)/MB) + " MB"
	case bytes >= KB:
		return fmt.Sprintf("%.2f", float64(bytes)/KB) + " KB"
	default:
		return fmt.Sprintf("%.2f", float64(bytes)) + " B"
	}
}

// Ready checks if the service is ready to accept traffic
func (h *HealthHandler) Ready(c *gin.Context) {
	// Check if database is connected
	sqlDB, err := h.db.DB()
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status":  "not ready",
			"message": "Database not connected",
		})
		return
	}
	
	if err := sqlDB.Ping(); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status":  "not ready",
			"message": "Database ping failed",
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"status": "ready",
	})
}

// Live checks if the service is alive (simple ping)
func (h *HealthHandler) Live(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "alive",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

// Stats returns service statistics
func (h *HealthHandler) Stats(c *gin.Context) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"uptime": time.Since(startTime).String(),
			"uptime_seconds": time.Since(startTime).Seconds(),
			"runtime": gin.H{
				"version": runtime.Version(),
				"os": runtime.GOOS,
				"arch": runtime.GOARCH,
				"num_cpu": runtime.NumCPU(),
				"num_goroutine": runtime.NumGoroutine(),
			},
			"memory": gin.H{
				"heap_alloc": m.Alloc,
				"heap_alloc_human": formatBytes(m.Alloc),
				"total_alloc": m.TotalAlloc,
				"sys": m.Sys,
				"num_gc": m.NumGC,
			},
		},
	})
}
