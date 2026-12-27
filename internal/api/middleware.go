package api

import (
	"net/http"
	"strings"

	"bank/internal/token"

	"github.com/gin-gonic/gin"
)

const userIDKey = "userID"

func requireAuth(tokens *token.Maker) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, found := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		if !found {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}
		userID, err := tokens.Verify(raw)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}
		c.Set(userIDKey, userID) // handlers read the caller id from here
		c.Next()
	}
}