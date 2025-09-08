package main

import (
	"log"
	"os"

	"github.com/Nux-xader/go-rest-api/api/middleware"
	"github.com/Nux-xader/go-rest-api/api/router"
	"github.com/Nux-xader/go-rest-api/internal/platform/database"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

// @title           Go RESTful API
// @version         1.0
// @description     This is an Go RESTful API Boiler Template.
// @BasePath        /api
func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
		return
	}
	log.Println("Environment variables loaded successfully.")

	db, err := database.InitDB()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
		return
	}

	if err := database.MigrateDB(db); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	app := fiber.New(fiber.Config{
		ErrorHandler: middleware.GlobalErrorHandler,
	})

	router.SetupAllRoutes(app, db, validator.New())

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "3000"
	}
	log.Fatal(app.Listen(":" + port))
}
