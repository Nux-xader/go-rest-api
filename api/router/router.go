package router

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	// swagger docs
	_ "github.com/Nux-xader/go-rest-api/docs" // Import generated docs
	swagger "github.com/gofiber/swagger"      // swagger middleware for Fiber
)

// set up all application routes.
// This function is called only once from main.go.
func SetupAllRoutes(app *fiber.App, db *gorm.DB, validate *validator.Validate) {
	api := app.Group("/api")

	api.Get("/docs", func(c *fiber.Ctx) error {
		return c.SendFile("./static/scalar.html")
	})

	// Routes for API documentation (Swagger/Scalar UI)
	api.Get("/swagger/*", swagger.HandlerDefault) // default swagger UI

	// Set up routes for the User module
	SetupUserRoutes(api, db, validate)
}
