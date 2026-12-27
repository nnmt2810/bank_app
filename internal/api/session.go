package api

import (
	"context"
	"crypto/subtle"
	"errors"
	"net/http"
	"strings"
	"time"

	sqlc "bank/internal/db/sqlc"
	"bank/internal/token"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type refreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

var errInvalidSession = errors.New("invalid session")

// findSession returns the session only if the token matches it.
func findSession(ctx context.Context, q *sqlc.Queries, raw string) (sqlc.Session, error) {
	idPart, _, found := strings.Cut(raw, ".")
	id, err := uuid.Parse(idPart)
	if !found || err != nil {
		return sqlc.Session{}, errInvalidSession
	}
	session, err := q.GetSession(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return sqlc.Session{}, errInvalidSession
	}
	if err != nil {
		return sqlc.Session{}, err
	}
	if subtle.ConstantTimeCompare([]byte(hashToken(raw)), []byte(session.RefreshTokenHash)) != 1 {
		return sqlc.Session{}, errInvalidSession
	}
	return session, nil
}

func refresh(q *sqlc.Queries, tokens *token.Maker) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req refreshRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "refresh_token is required"})
			return
		}
		session, err := findSession(c.Request.Context(), q, req.RefreshToken)
		if err != nil && !errors.Is(err, errInvalidSession) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
			return
		}
		// RevokedAt.Valid is true when the column is not NULL.
		if err != nil || session.RevokedAt.Valid || time.Now().After(session.ExpiresAt) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid refresh token"})
			return
		}
		accessToken, err := tokens.Create(session.UserID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"access_token": accessToken})
	}
}

func logout(q *sqlc.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req refreshRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "refresh_token is required"})
			return
		}
		session, err := findSession(c.Request.Context(), q, req.RefreshToken)
		if err == nil {
			err = q.RevokeSession(c.Request.Context(), session.ID)
		}
		if err != nil && !errors.Is(err, errInvalidSession) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
			return
		}
		c.Status(http.StatusNoContent)
	}
}