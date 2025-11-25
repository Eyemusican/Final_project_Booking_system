// internal/middleware/auth.go
package middleware

import (
	"college-booking-system/internal/config"
	"college-booking-system/internal/models"
	"college-booking-system/pkg/utils"
	"strings"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")

		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(401, gin.H{"error": "No token provided"})
			c.Abort()
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")

		claims, err := utils.VerifyToken(token)
		if err != nil {
			c.JSON(401, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		var user models.User
		if err := config.DB.Select("id, email, username, role, is_active").
			Where("id = ?", claims.UserID).
			First(&user).Error; err != nil {
			c.JSON(401, gin.H{"error": "User not found or inactive"})
			c.Abort()
			return
		}

		if !user.IsActive {
			c.JSON(401, gin.H{"error": "User not found or inactive"})
			c.Abort()
			return
		}

		c.Set("user", user)
		c.Next()
	}
}

func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		userInterface, exists := c.Get("user")
		if !exists {
			c.JSON(403, gin.H{"error": "Admin access required"})
			c.Abort()
			return
		}

		user := userInterface.(models.User)

		if user.Role != models.RoleAdmin && user.Role != models.RoleSuperAdmin {
			c.JSON(403, gin.H{"error": "Admin access required"})
			c.Abort()
			return
		}

		c.Next()
	}
}