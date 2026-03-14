package handlers

import (
	"fmt"
	"net/http"
	"runtime"
	"strings"
	"time"

	"zendgo/config"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// MetricsHandler handles Prometheus-compatible metrics endpoint
type MetricsHandler struct {
	db *gorm.DB
}

// NewMetricsHandler creates a new MetricsHandler
func NewMetricsHandler(db *gorm.DB) *MetricsHandler {
	return &MetricsHandler{db: db}
}

// Metrics returns Prometheus-format metrics
func (h *MetricsHandler) Metrics(c *gin.Context) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	
	var metrics strings.Builder
	
	// Help headers
	metrics.WriteString("# HELP zendgo_uptime_seconds Service uptime in seconds\n")
	metrics.WriteString("# TYPE zendgo_uptime_seconds counter\n")
	metrics.WriteString(fmt.Sprintf("zendgo_uptime_seconds %.2f\n", time.Since(startTime).Seconds()))
	
	metrics.WriteString("# HELP zendgo_info Service information\n")
	metrics.WriteString("# TYPE zendgo_info gauge\n")
	metrics.WriteString(fmt.Sprintf("zendgo_info{version=\"1.0.0\",environment=\"%s\",go_version=\"%s\"} 1\n", 
		config.AppConfig.Environment, runtime.Version()))
	
	// Memory metrics
	metrics.WriteString("# HELP zendgo_memory_alloc_bytes Current memory allocated (bytes)\n")
	metrics.WriteString("# TYPE zendgo_memory_alloc_bytes gauge\n")
	metrics.WriteString(fmt.Sprintf("zendgo_memory_alloc_bytes %d\n", m.Alloc))
	
	metrics.WriteString("# HELP zendgo_memory_total_alloc_bytes Total memory allocated (bytes)\n")
	metrics.WriteString("# TYPE zendgo_memory_total_alloc_bytes counter\n")
	metrics.WriteString(fmt.Sprintf("zendgo_memory_total_alloc_bytes %d\n", m.TotalAlloc))
	
	metrics.WriteString("# HELP zendgo_memory_sys_bytes System memory (bytes)\n")
	metrics.WriteString("# TYPE zendgo_memory_sys_bytes gauge\n")
	metrics.WriteString(fmt.Sprintf("zendgo_memory_sys_bytes %d\n", m.Sys))
	
	metrics.WriteString("# HELP zendgo_memory_heap_objects Number of heap objects\n")
	metrics.WriteString("# TYPE zendgo_memory_heap_objects gauge\n")
	metrics.WriteString(fmt.Sprintf("zendgo_memory_heap_objects %d\n", m.HeapObjects))
	
	metrics.WriteString("# HELP zendgo_goroutines Number of goroutines\n")
	metrics.WriteString("# TYPE zendgo_goroutines gauge\n")
	metrics.WriteString(fmt.Sprintf("zendgo_goroutines %d\n", runtime.NumGoroutine()))
	
	metrics.WriteString("# HELP zendgo_gc_pause_ns_total Total GC pause time (nanoseconds)\n")
	metrics.WriteString("# TYPE zendgo_gc_pause_ns_total counter\n")
	metrics.WriteString(fmt.Sprintf("zendgo_gc_pause_ns_total %d\n", m.PauseTotalNs))
	
	metrics.WriteString("# HELP zendgo_gc_num Number of GC cycles\n")
	metrics.WriteString("# TYPE zendgo_gc_num counter\n")
	metrics.WriteString(fmt.Sprintf("zendgo_gc_num %d\n", m.NumGC))
	
	// CPU metrics
	metrics.WriteString("# HELP zendgo_num_cpu Number of CPU cores\n")
	metrics.WriteString("# TYPE zendgo_num_cpu gauge\n")
	metrics.WriteString(fmt.Sprintf("zendgo_num_cpu %d\n", runtime.NumCPU()))
	
	// Database metrics
	if h.db != nil {
		sqlDB, err := h.db.DB()
		if err == nil {
			stats := sqlDB.Stats()
			
			metrics.WriteString("# HELP zendgo_db_connections_open Current number of open DB connections\n")
			metrics.WriteString("# TYPE zendgo_db_connections_open gauge\n")
			metrics.WriteString(fmt.Sprintf("zendgo_db_connections_open %d\n", stats.OpenConnections))
			
			metrics.WriteString("# HELP zendgo_db_connections_in_use Current number of DB connections in use\n")
			metrics.WriteString("# TYPE zendgo_db_connections_in_use gauge\n")
			metrics.WriteString(fmt.Sprintf("zendgo_db_connections_in_use %d\n", stats.InUse))
			
			metrics.WriteString("# HELP zendgo_db_connections_idle Current number of idle DB connections\n")
			metrics.WriteString("# TYPE zendgo_db_connections_idle gauge\n")
			metrics.WriteString(fmt.Sprintf("zendgo_db_connections_idle %d\n", stats.Idle))
			
			metrics.WriteString("# HELP zendgo_db_wait_count_total Total number of DB connection waits\n")
			metrics.WriteString("# TYPE zendgo_db_wait_count_total counter\n")
			metrics.WriteString(fmt.Sprintf("zendgo_db_wait_count_total %d\n", stats.MaxIdleClosed+stats.MaxIdleTimeClosed+stats.MaxLifetimeClosed))
		}
	}
	
	c.Header("Content-Type", "text/plain; version=0.0.4")
	c.String(http.StatusOK, metrics.String())
}

// MetricsJSON returns metrics in JSON format
func (h *MetricsHandler) MetricsJSON(c *gin.Context) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	
	response := gin.H{
		"success": true,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"data": gin.H{
			"uptime_seconds": time.Since(startTime).Seconds(),
			"service": gin.H{
				"version": "1.0.0",
				"environment": config.AppConfig.Environment,
				"go_version": runtime.Version(),
			},
			"runtime": gin.H{
				"goroutines": runtime.NumGoroutine(),
				"num_cpu": runtime.NumCPU(),
				"num_gc": m.NumGC,
			},
			"memory": gin.H{
				"alloc_bytes": m.Alloc,
				"total_alloc_bytes": m.TotalAlloc,
				"sys_bytes": m.Sys,
				"heap_objects": m.HeapObjects,
				"heap_alloc_bytes": m.HeapAlloc,
			},
			"gc": gin.H{
				"pause_total_ns": m.PauseTotalNs,
				"pause_ns_last": m.PauseNs[(m.NumGC+255)%256],
			},
		},
	}
	
	// Add database metrics if available
	if h.db != nil {
		sqlDB, err := h.db.DB()
		if err == nil {
			stats := sqlDB.Stats()
			response["data"].(gin.H)["database"] = gin.H{
				"connections_open": stats.OpenConnections,
				"connections_in_use": stats.InUse,
				"connections_idle": stats.Idle,
			}
		}
	}
	
	c.JSON(http.StatusOK, response)
}
