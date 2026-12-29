package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	refreshCookie = "refresh_token"
	csrfHeader    = "X-CSRF-Protection"
)

// setRefreshCookie writes the cookie. A negative maxAge deletes it.
func setRefreshCookie(c *gin.Context, value string, maxAge int, secure bool) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     refreshCookie,
		Value:    value,
		Path:     "/auth",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteStrictMode,
	})
}

func requireCSRFHeader(c *gin.Context) {
	if c.GetHeader(csrfHeader) != "1" {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "missing CSRF header"})
		return
	}
	c.Next()
}