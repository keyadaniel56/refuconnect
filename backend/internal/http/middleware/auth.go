package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/keyadaniel56/refuconnect/backend/internal/auth"
	"github.com/keyadaniel56/refuconnect/backend/pkg/response"
)

func AuthRequired(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.GetHeader("Authorization")
		if !strings.HasPrefix(h, "Bearer ") {
			response.Fail(c, http.StatusUnauthorized, "unauthorized", "Missing bearer token", nil)
			c.Abort()
			return
		}
		tokenStr := strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
		claims, err := auth.ParseToken(tokenStr, secret)
		if err != nil {
			response.Fail(c, http.StatusUnauthorized, "unauthorized", "Invalid token", nil)
			c.Abort()
			return
		}
		c.Set("user_id", claims.UserID)
		c.Set("role", claims.Role)
		c.Next()
	}
}
