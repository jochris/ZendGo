package database

import (
	"fmt"
	"log"

	"zendgo/config"
	"zendgo/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB


func InitDB(cfg *config.Config) error {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=UTC",
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
		cfg.DBSSLMode,
	)

	if cfg.DBSSLRootCert != "" {
		dsn += fmt.Sprintf(" sslrootcert=%s", cfg.DBSSLRootCert)
	}

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	
	err = DB.AutoMigrate(
		&models.Session{},
		&models.APIKey{},
		&models.RateLimit{},
		&models.MessageLog{},
		&models.Webhook{},
		&models.WebhookEvent{},
		&models.AuditLog{},
		&models.MessageTemplate{},
		&models.MessageQueue{},
		&models.IPWhitelist{},
	)

	if err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}

	log.Println("Database connection established and migrated successfully")
	return nil
}


func GetDB() *gorm.DB {
	return DB
}
