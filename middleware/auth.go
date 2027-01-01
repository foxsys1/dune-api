package middleware

import (
	"net/http"
	"strings"
	"dune-api/utils"
	"github.com/gin-gonic/gin"
)

func AuthMiddleware(jwtSecret []byte) gin.HandlerFunc {
	return func(c *gin.Context) {
		authorization := c.GetHeader("Authorization")
		if !strings.HasPrefix(authorization, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"err": "the authorization header has no prefix: Bearer "})
			return
		}
		tokenString := strings.TrimPrefix(authorization, "Bearer ")
		claims, err := utils.ParseToken(tokenString, jwtSecret)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"err": "failed to parse token"})
			return
		}
		c.Set("agent_id", claims.AgentID)
		c.Set("codename", claims.Codename)
		c.Set("house", claims.House)
		c.Next()
	}
}