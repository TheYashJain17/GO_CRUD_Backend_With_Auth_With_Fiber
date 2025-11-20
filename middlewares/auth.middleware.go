package middlewares

import (
	"net/http"
	"sample_go_crud/utils"
	"strings"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {

	return func(c *gin.Context) {

		auth := c.GetHeader("Authorization")

		if auth == "" {

			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Missing Authorization Header"})
			return

		}

		parts := strings.SplitN(auth, " ", 2)

		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {

			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid Authorization Header"})
			return

		}

		tokenStr := parts[1]

		userId, err := utils.ParseToken(tokenStr)

		if err != nil {

			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return

		}

		c.Set("userId", userId)
		c.Next()

	}

}
