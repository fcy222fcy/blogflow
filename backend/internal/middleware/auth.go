package middleware

import (
	"strings"

	"blogflow/pkg/auth"
	"blogflow/pkg/response"

	"github.com/gin-gonic/gin"
)

const UserIDKey = "userID"
const UsernameKey = "username"

func Auth(tokenManager *auth.TokenManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			response.Unauthorized(c, "missing authorization token")
			c.Abort()
			return
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			response.Unauthorized(c, "invalid authorization token")
			c.Abort()
			return
		}

		claims, err := tokenManager.Parse(strings.TrimSpace(parts[1]))
		if err != nil {
			response.Unauthorized(c, "invalid authorization token")
			c.Abort()
			return
		}

		c.Set(UserIDKey, claims.UserID)
		c.Set(UsernameKey, claims.Username)
		c.Next()
	}
}
