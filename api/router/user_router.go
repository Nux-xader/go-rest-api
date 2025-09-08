package router

import (
	"github.com/Nux-xader/go-rest-api/api/handler"
	"github.com/Nux-xader/go-rest-api/api/middleware"
	"github.com/Nux-xader/go-rest-api/internal/app/user"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// SetupUserRoutes initializes user-related routes.
func SetupUserRoutes(route fiber.Router, db *gorm.DB, validate *validator.Validate) {
	userHandler := handler.NewUserHandler(user.NewUserRepository(db), validate)

	// authentication routes
	route.Post("/register", userHandler.Register)
	route.Post("/login", userHandler.Login)

	// JWT protected routes
	userRoutes := route.Group("/users", middleware.JWTAuth())
	userRoutes.Get("/:id", userHandler.GetUserByID)
	userRoutes.Get("/slug/:username", userHandler.GetUserByUsername)
	userRoutes.Put("/:id", userHandler.UpdateUser)
	userRoutes.Delete("/:id", userHandler.DeleteUser)
	userRoutes.Get("/", userHandler.GetAllUsers)
}
