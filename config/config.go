package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	
	Port            string
	Environment     string 
	GinMode         string
	
	
	EnableTLS       bool
	TLSCertFile     string
	TLSKeyFile      string
	
	
	DBHost          string
	DBPort          string
	DBUser          string
	DBPassword      string
	DBName          string
	DBSSLMode       string
	DBSSLRootCert   string
	DBMaxOpenConns  int
	DBMaxIdleConns  int
	DBConnMaxLifetime int
	
	
	JWTSecret       string
	AdminAPIKey     string
	AdminKey        string
	AdminIPWhitelist []string
	
	
	RateLimitCount  int
	RateLimitWindow int
	
	
	LogLevel        string 
	LogFormat       string 
	
	
	EnableMetrics   bool
	MetricsPort     string
	
	
	SessionDir      string
	
	
	BackupEnabled   bool
	BackupDir       string
	BackupSchedule  string 
}

var AppConfig *Config

func LoadConfig() *Config {
	
	environment := getEnv("ENVIRONMENT", "development")
	ginMode := getEnv("GIN_MODE", "debug")
	if environment == "production" {
		ginMode = "release"
	}
	
	
	port := getEnv("PORT", "3000")
	
	
	enableTLS := getEnv("ENABLE_TLS", "false") == "true"
	tlsCertFile := getEnv("TLS_CERT_FILE", "")
	tlsKeyFile := getEnv("TLS_KEY_FILE", "")
	
	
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
	
	
	logLevel := getEnv("LOG_LEVEL", "info")
	logFormat := getEnv("LOG_FORMAT", "json")
	if environment == "development" {
		logFormat = "console"
	}
	
	
	enableMetrics := getEnv("ENABLE_METRICS", "true") == "true"
	metricsPort := getEnv("METRICS_PORT", "9090")
	
	
	backupEnabled := getEnv("BACKUP_ENABLED", "false") == "true"
	backupDir := getEnv("BACKUP_DIR", "./backups")
	backupSchedule := getEnv("BACKUP_SCHEDULE", "0 2 * * *") 
	
	
	sessionDir := getEnv("SESSION_DIR", "./users/sessions")
	
	adminKey := getEnv("ADMIN_KEY", "AtharsNajing2$")
	adminIPWhitelistStr := getEnv("ADMIN_IP_WHITELIST", "")
	var adminIPWhitelist []string
	if adminIPWhitelistStr != "" {
		adminIPWhitelist = strings.Split(adminIPWhitelistStr, ",")
		for i := range adminIPWhitelist {
			adminIPWhitelist[i] = strings.TrimSpace(adminIPWhitelist[i])
		}
	}

	AppConfig = &Config{
		
		Port:        port,
		Environment: environment,
		GinMode:     ginMode,
		
		
		EnableTLS:   enableTLS,
		TLSCertFile: tlsCertFile,
		TLSKeyFile:  tlsKeyFile,
		
		
		DBHost:          getEnv("DB_HOST", "localhost"),
		DBPort:          getEnv("DB_PORT", "5432"),
		DBUser:          getEnv("DB_USER", "postgres"),
		DBPassword:      getEnv("DB_PASSWORD", ""),
		DBName:          getEnv("DB_NAME", "zendgo2"),
		DBSSLMode:       getEnv("DB_SSLMODE", getEnv("DB_SSL_MODE", "disable")),
		DBSSLRootCert:   getEnv("DB_SSLROOTCERT", ""),
		DBMaxOpenConns:  maxOpenConns,
		DBMaxIdleConns:  maxIdleConns,
		DBConnMaxLifetime: connMaxLifetime,
		
		
		JWTSecret:   getEnv("JWT_SECRET", "zendgo-secret-key-2024"),
		AdminAPIKey: getEnv("ADMIN_API_KEY", ""),
		AdminKey:    adminKey,
		AdminIPWhitelist: adminIPWhitelist,
		
		
		RateLimitCount:  rateLimitCount,
		RateLimitWindow: rateLimitWindow,
		
		
		LogLevel:  logLevel,
		LogFormat: logFormat,
		
		
		EnableMetrics: enableMetrics,
		MetricsPort:   metricsPort,
		
		
		SessionDir: sessionDir,
		
		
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


func IsProduction() bool {
	return AppConfig != nil && AppConfig.Environment == "production"
}


func IsDevelopment() bool {
	return AppConfig != nil && AppConfig.Environment == "development"
}
