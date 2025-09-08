package database

import (
	"fmt"
	"log"
	"os"

	"github.com/Nux-xader/go-rest-api/internal/app/user"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// InitDB initializes the connection to the PostgreSQL database using GORM
func InitDB() (*gorm.DB, error) {
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	dbSSLMode := os.Getenv("DB_SSLMODE")

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s %s %s",
		dbHost, dbUser, dbPassword, dbName, dbPort, "sslmode="+dbSSLMode, "TimeZone=Asia/Jakarta")

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info), // Add logger
	})
	if err != nil {
		return nil, fmt.Errorf("failed to open GORM database connection: %w", err)
	}

	log.Println("GORM PostgreSQL database connection successful!")
	return db, nil
}

// MigrateDB performs database schema migration
func MigrateDB(db *gorm.DB) error {
	err := db.AutoMigrate(&user.User{}) // Perform migration here
	if err != nil {
		return fmt.Errorf("failed to auto migrate database: %w", err)
	}
	log.Println("Database migration completed successfully.")
	return nil
}
