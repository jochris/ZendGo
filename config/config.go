package config

import (
	"os"
	"strconv"
)

type Config struct {
	// Server
	Port            string
	Environment     string // development, staging, production
	GinMode         string
	
	// TLS/HTTPS
	EnableTLS       bool
	TLSCertFile     string
	TLSKeyFile      string
	
	// Database
	DBHost          string
	DBPort          string
	DBUser          string
	DBPassword      string
	DBName          string
	DBSSLMode       string
	DBMaxOpenConns  int
	DBMaxIdleConns  int
	DBConnMaxLifetime int
	
	// Security
	JWTSecret       string
	AdminAPIKey     string
	
	// Rate Limiting
	RateLimitCount  int
	RateLimitWindow int
	
	// Logging
	LogLevel        string // debug, info, warn, error
	LogFormat       string // json, console
	
	// Metrics
	EnableMetrics   bool
	MetricsPort     string
	
	// Session
	SessionDir      string
	
	// Backup
	BackupEnabled   bool
	BackupDir       string
	BackupSchedule  string // cron format
}

var AppConfig *Config

func LoadConfig() *Config {
	// Environment
	environment := getEnv("ENVIRONMENT", "development")
	ginMode := getEnv("GIN_MODE", "debug")
	if environment == "production" {
		ginMode = "release"
	}
	
	// Port
	port := getEnv("PORT", "3000")
	
	// TLS
	enableTLS := getEnv("ENABLE_TLS", "false") == "true"
	tlsCertFile := getEnv("TLS_CERT_FILE", "")
	tlsKeyFile := getEnv("TLS_KEY_FILE", "")
	
	// Rate Limiting
	rateLimitCount := 100
	if envCount := os.Getenv("RATE_LIMIT_COUNT"); envCount != "" {
		if count, err := strconv.Atoi(envCount); err == nil {
			rateLimitCount = count
		}
	}
	
	rateLimitWindow := 3600
	if envWindow := os.Getenv("RATE_LIMIT_WINDOW"); envWindow != "" {
		if window, err := strconv.Atoi(envWindow); err == nil {
			rateLimitWindow = window
		}
	}
	
	// Database connection pool
	maxOpenConns := 25
	if env := os.Getenv("DB_MAX_OPEN_CONNS"); env != "" {
		if val, err := strconv.Atoi(env); err == nil {
			maxOpenConns = val
		}
	}
	
	maxIdleConns := 5
	if env := os.Getenv("DB_MAX_IDLE_CONNS"); env != "" {
		if val, err := strconv.Atoi(env); err == nil {
			maxIdleConns = val
		}
	}
	
	connMaxLifetime := 300
	if env := os.Getenv("DB_CONN_MAX_LIFETIME"); env != "" {
		if val, err := strconv.Atoi(env); err == nil {
			connMaxLifetime = val
		}
	}
	
	// Logging
	logLevel := getEnv("LOG_LEVEL", "info")
	logFormat := getEnv("LOG_FORMAT", "json")
	if environment == "development" {
		logFormat = "console"
	}
	
	// Metrics
	enableMetrics := getEnv("ENABLE_METRICS", "true") == "true"
	metricsPort := getEnv("METRICS_PORT", "9090")
	
	// Backup
	backupEnabled := getEnv("BACKUP_ENABLED", "false") == "true"
	backupDir := getEnv("BACKUP_DIR", "./backups")
	backupSchedule := getEnv("BACKUP_SCHEDULE", "0 2 * * *") // Daily at 2 AM
	
	// Session directory
	sessionDir := getEnv("SESSION_DIR", "/tmp/zendgo_sessions")
	
	AppConfig = &Config{
		// Server
		Port:        port,
		Environment: environment,
		GinMode:     ginMode,
		
		// TLS
		EnableTLS:   enableTLS,
		TLSCertFile: tlsCertFile,
		TLSKeyFile:  tlsKeyFile,
		
		// Database
		DBHost:          getEnv("DB_HOST", "localhost"),
		DBPort:          getEnv("DB_PORT", "5432"),
		DBUser:          getEnv("DB_USER", "postgres"),
		DBPassword:      getEnv("DB_PASSWORD", ""),
		DBName:          getEnv("DB_NAME", "zendgo2"),
		DBSSLMode:       getEnv("DB_SSL_MODE", "disable"),
		DBMaxOpenConns:  maxOpenConns,
		DBMaxIdleConns:  maxIdleConns,
		DBConnMaxLifetime: connMaxLifetime,
		
		// Security
		JWTSecret:   getEnv("JWT_SECRET", "zendgo-secret-key-2024"),
		AdminAPIKey: getEnv("ADMIN_API_KEY", ""),
		
		// Rate Limiting
		RateLimitCount:  rateLimitCount,
		RateLimitWindow: rateLimitWindow,
		
		// Logging
		LogLevel:  logLevel,
		LogFormat: logFormat,
		
		// Metrics
		EnableMetrics: enableMetrics,
		MetricsPort:   metricsPort,
		
		// Session
		SessionDir: sessionDir,
		
		// Backup
		BackupEnabled:  backupEnabled,
		BackupDir:      backupDir,
		BackupSchedule: backupSchedule,
	}
	
	return AppConfig
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// IsProduction returns true if running in production environment
func IsProduction() bool {
	return AppConfig != nil && AppConfig.Environment == "production"
}

// IsDevelopment returns true if running in development environment
func IsDevelopment() bool {
	return AppConfig != nil && AppConfig.Environment == "development"
}
