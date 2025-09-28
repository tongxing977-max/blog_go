package middleware

import (
	"net/http"
	"star_blog/config"
	"star_blog/models"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func TokenAuthMiddleware(db *gorm.DB, cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			token = c.Query("token")
		}
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization token required"})
			c.Abort()
			return
		}

		if strings.HasPrefix(token, "Bearer ") {
			token = strings.TrimPrefix(token, "Bearer ")
		}

		var userToken models.Token
		if err := db.Where("key = ?", token).Preload("User").First(&userToken).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		c.Set("user_id", userToken.UserID)
		c.Set("user", userToken.User)
		c.Set("token", token)
		c.Next()
	}
}

func OptionalTokenAuthMiddleware(db *gorm.DB, cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			token = c.Query("token")
		}

		if token != "" {
			if strings.HasPrefix(token, "Bearer ") {
				token = strings.TrimPrefix(token, "Bearer ")
			}

			var userToken models.Token
			if err := db.Where("key = ?", token).Preload("User").First(&userToken).Error; err == nil {
				c.Set("user_id", userToken.UserID)
				c.Set("user", userToken.User)
				c.Set("token", token)
			}
		}

		c.Next()
	}
}