package config

import (
	"bank-api/models"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB holds the global database instance
var DB *gorm.DB

// ConnectDatabase initializes the database connection and runs migrations
func ConnectDatabase() {
	dsn := buildDSN()

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(getLogLevel()),
	})
	if err != nil {
		log.Fatalf("❌ Failed to connect to database: %v", err)
	}

	// Configure connection pool
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("❌ Failed to get database instance: %v", err)
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)

	// Auto migrate models
	if err := db.AutoMigrate(
		&models.User{},
		&models.Account{},
		&models.Transaction{},
	); err != nil {
		log.Fatalf("❌ Failed to run migrations: %v", err)
	}

	DB = db
	log.Println("✅ Database connected and migrations completed")
}

// buildDSN constructs the database connection string
func buildDSN() string {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is required for the Supabase database connection")
	}

	return dsn
}

// getLogLevel returns the appropriate GORM log level
func getLogLevel() logger.LogLevel {
	if os.Getenv("APP_ENV") == "production" {
		return logger.Error
	}
	return logger.Info
}
