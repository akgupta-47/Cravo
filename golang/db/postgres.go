package database

import (
	"fmt"
	"log"
	"os"
	"time"

	models "github.com/akgupta-47/go-service/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB // Global variable to store DB connection

// ConnectSqlDB initializes the PostgreSQL connection
func ConnectSqlDB() error {

	user := os.Getenv("POSTGRES_USER")
	password := os.Getenv("POSTGRES_PASSWORD")
	host := os.Getenv("POSTGRES_HOST")
	port := os.Getenv("POSTGRES_PORT")
	dbname := os.Getenv("POSTGRES_DB")
	sslmode := os.Getenv("SSL_MODE")
	if sslmode == "" {
		sslmode = "disable"
	}

	// Define your database connection details
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		host, user, password, dbname, port, sslmode)

	// Open connection using GORM (retry: postgres may still be starting)
	var db *gorm.DB
	var err error
	for attempt := 1; attempt <= 10; attempt++ {
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err == nil {
			break
		}
		log.Printf("postgres not ready (attempt %d): %v", attempt, err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		return fmt.Errorf("failed to connect to the database: %w", err)
	}

	if err := db.AutoMigrate(&models.Order{}, &models.OrderItem{}, &models.Bid{}); err != nil {
		return fmt.Errorf("auto migrate failed: %w", err)
	}

	// Assign DB connection to global variable
	DB = db

	// Log success message
	fmt.Println("✅ Successfully connected to the PostgreSQL database")
	return nil
}
