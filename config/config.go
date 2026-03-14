package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port           string
	DBHost         string
	DBPort         string
	DBUser         string
	DBPassword     string
	DBName         string
	JWTSecret      string
	RateLimitCount int
	RateLimitWindow int 
}

var AppConfig *Config

func LoadConfig() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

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

	AppConfig = &Config{
		Port:           port,
		DBHost:         getEnv("DB_HOST", "localhost"),
		DBPort:         getEnv("DB_PORT", "5432"),
		DBUser:         getEnv("DB_USER", "postgres"),
		DBPassword:     getEnv("DB_PASSWORD", ""),
		DBName:         getEnv("DB_NAME", "zendgo2"),
		JWTSecret:      getEnv("JWT_SECRET", "zendgo-secret-key-2024"),
		RateLimitCount: rateLimitCount,
		RateLimitWindow: rateLimitWindow,
	}

	return AppConfig
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
