package api

import (
	"context"
	"net/http"
	"time"

	sqlc "bank/internal/db/sqlc"
	"bank/internal/store"
	"bank/internal/token"

	"github.com/gin-gonic/gin"
)

// Pinger is anything that can check a database connection.
type Pinger interface {
	Ping(ctx context.Context) error
}

func NewRouter(db Pinger, queries *sqlc.Queries, tokens *token.Maker, st *store.Store, cookieSecure bool) *gin.Engine {
	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		if err := db.Ping(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	router.POST("/users", createUser(queries))
	router.GET("/users/me", requireAuth(tokens), getMe(queries))

	router.POST("/auth/login", login(queries, tokens, cookieSecure))
	router.POST("/auth/refresh", requireCSRFHeader, refresh(queries, tokens))
	router.POST("/auth/logout", requireCSRFHeader, logout(queries, cookieSecure))

	accounts := router.Group("/accounts", requireAuth(tokens))
	accounts.POST("", createAccount(queries))
	accounts.GET("", listAccounts(queries))
	accounts.GET("/:id", getAccount(queries))
	accounts.POST("/:id/deposit", deposit(st))
	accounts.GET("/:id/entries", listEntries(queries))

	router.POST("/transfers", requireAuth(tokens), createTransfer(st))

	return router
}