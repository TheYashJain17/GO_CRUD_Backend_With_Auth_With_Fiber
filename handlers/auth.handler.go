package handlers

import (
	"net/http"
	"sample_go_crud/services"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	svc services.UserService
}

type SignupRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func NewAuthHandler(s services.UserService) *AuthHandler {

	return &AuthHandler{svc: s}

}

func (h *AuthHandler) Signup(c *gin.Context) {

	var req SignupRequest

	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return

	}

	u, err := h.svc.Signup(req.Name, req.Email, req.Password)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": u, "success": true})

}

func (h *AuthHandler) Login(c *gin.Context) {

	var req LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return

	}

	u, err := h.svc.Login(req.Email, req.Password)

	if err != nil {

		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid Credentials"})
		return

	}

	c.JSON(http.StatusOK, gin.H{"user": u})

}
