package middlewares

import (
	"log"
	"net/http"
	"sample_go_crud/utils"
	"strings"

	"github.com/gofiber/fiber/v2"
)

func AuthMiddleware() fiber.Handler {

	return func(c *fiber.Ctx) error {

		auth := c.Get("Authorization")

		if auth == "" {

			return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "Missing Authorization Header"})

		}

		parts := strings.SplitN(auth, " ", 2)

		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {

			return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid Authorization Header"})

		}
		// log.Println("The parts we are getting from middlware is", parts)

		tokenStr := parts[1]

		// log.Println("The token we are getting from middlware is", tokenStr)

		userId, userEmail, err := utils.ParseToken(tokenStr)

		if err != nil {

			return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "invalid token"})

		}

		log.Println("The user info we are getting is", userId, userEmail)

		c.Locals("userId", userId)
		c.Locals("userEmail", userEmail)
		return c.Next()

	}

}
