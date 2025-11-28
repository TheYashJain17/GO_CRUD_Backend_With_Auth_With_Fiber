package handlers

import (
	"net/http"
	"sample_go_crud/services"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	svc services.UserService
}

type SignupRequest struct {
	Name     string `json:"name" validate:"required"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

var validate = validator.New()

func NewAuthHandler(s services.UserService) *AuthHandler {

	return &AuthHandler{svc: s}

}

func (h *AuthHandler) Signup(c *fiber.Ctx) error {

	var req SignupRequest

	if err := c.BodyParser(&req); err != nil {

		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})

	}

	if err := validate.Struct(&req); err != nil {

		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})

	}

	u, err := h.svc.Signup(req.Name, req.Email, req.Password)

	if err != nil {

		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"user": u, "success": true})

}

func (h *AuthHandler) Login(c *fiber.Ctx) error {

	var req LoginRequest

	if err := c.BodyParser(&req); err != nil {

		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})

	}
	if err := validate.Struct(&req); err != nil {

		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})

	}

	token, err := h.svc.Login(req.Email, req.Password)

	if err != nil {

		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid Credentials"})

	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"token": token})

}
