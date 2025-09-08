package middleware

import (
	"github.com/Nux-xader/go-rest-api/api/dto"
	"github.com/gofiber/fiber/v2"
)

// GlobalErrorHandler handles all errors not caught by route handlers.
func GlobalErrorHandler(c *fiber.Ctx, err error) error {
	// Default status code is 500 Internal Server Error
	code := fiber.StatusInternalServerError
	msg := "Internal server error"

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		msg = e.Message
	}

	// Send JSON response
	return c.Status(code).JSON(dto.JSON{Msg: msg})
}
