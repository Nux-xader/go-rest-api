package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"

	"github.com/Nux-xader/go-rest-api/api/dto"
)

// JWTAuth middleware for validating JWT tokens
func JWTAuth() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			c.Status(fiber.StatusUnauthorized)
			return c.JSON(dto.JSON{Msg: "Missing or malformed JWT"})
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.Status(fiber.StatusUnauthorized)
			return c.JSON(dto.JSON{Msg: "Invalid or malformed JWT"})
		}

		tokenString := parts[1]
		token, err := ValidateToken(tokenString)
		if err != nil {
			c.Status(fiber.StatusUnauthorized)
			return c.JSON(dto.JSON{Msg: "Invalid or expired JWT"})
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok || !token.Valid {
			c.Status(fiber.StatusUnauthorized)
			return c.JSON(dto.JSON{Msg: "Invalid token claims"})
		}

		userID, ok := claims["user_id"].(float64) // JWT numbers are float64 by default
		if !ok {
			c.Status(fiber.StatusUnauthorized)
			return c.JSON(dto.JSON{Msg: "User ID not found in token"})
		}

		c.Locals("userID", uint(userID)) // Store userID in context for subsequent handlers

		return c.Next()
	}
}
