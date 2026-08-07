package auth

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"go-container/app/config"
	"go-container/app/database"
	"go-container/app/models"
)

func RequireAuth(c *gin.Context) {
	// Browsers' native WebSocket API can't set the Authorization header, so
	// the token is also accepted as a query param for those routes.
	tokenString := c.Query("token")
	if tokenString == "" {
		header := c.GetHeader("Authorization")
		trimmed := strings.TrimPrefix(header, "Bearer ")
		if trimmed == header {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing bearer token"})
			return
		}
		tokenString = trimmed
	}

	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		return []byte(config.SECRET_KEY), nil
	})
	if err != nil || !token.Valid {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return
	}

	var user models.User
	if err := database.DB.Where("username = ?", claims.Username).First(&user).Error; err != nil || !user.IsActive {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "account is deactivated"})
		return
	}

	c.Set("username", user.Username)
	c.Set("role", user.Role)
	c.Set("user_id", user.ID)
	c.Next()
}

// CurrentUserID returns the ID of the authenticated user set by RequireAuth.
func CurrentUserID(c *gin.Context) uint {
	id, _ := c.Get("user_id")
	uid, _ := id.(uint)
	return uid
}

// CurrentRole returns the role of the authenticated user set by RequireAuth.
func CurrentRole(c *gin.Context) models.Role {
	role, _ := c.Get("role")
	r, _ := role.(models.Role)
	return r
}

func RequireRole(roles ...models.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := c.Get("role")
		userRole, _ := role.(models.Role)

		for _, r := range roles {
			if userRole == r {
				c.Next()
				return
			}
		}

		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
	}
}
