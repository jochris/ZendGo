package database

import (
	"fmt"
	"log"
	"time"

	"zendgo/config"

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
		Logger: logger.Default.LogMode(logger.Silent),
	})

	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	// Optimize Connection Pool
	sqlDB, err := DB.DB()
	if err == nil {
		// SetMaxIdleConns sets the maximum number of connections in the idle connection pool.
		sqlDB.SetMaxIdleConns(5)
		// SetMaxOpenConns sets the maximum number of open connections to the database.
		// Reduced from 100 to 20 to prevent "too many clients" error on managed DBs.
		sqlDB.SetMaxOpenConns(20)
		// SetConnMaxLifetime sets the maximum amount of time a connection may be reused.
		sqlDB.SetConnMaxLifetime(time.Hour)
	}

	// Disable AutoMigrate for faster startup in production
	// err = DB.AutoMigrate(
	// 	&models.Session{},
	// 	&models.APIKey{},
	// 	&models.RateLimit{},
	// 	&models.Webhook{},
	// 	&models.AuditLog{},
	// 	&models.MessageQueue{},
	// 	&models.IPWhitelist{},
	// )

	// if err != nil {
	// 	return fmt.Errorf("failed to migrate database: %w", err)
	// }

	log.Println("Database connection established")
	return nil
}


func GetDB() *gorm.DB {
	return DB
}
