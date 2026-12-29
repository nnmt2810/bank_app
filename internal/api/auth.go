package api

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"

	sqlc "bank/internal/db/sqlc"
	"bank/internal/token"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

const refreshTTL = 7 * 24 * time.Hour

type loginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func login(queries *sqlc.Queries, tokens *token.Maker, secure bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req loginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "email and password are required"})
			return
		}
		ctx := c.Request.Context()
		internalError := func() {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		}

		user, err := queries.GetUserByEmail(ctx, strings.ToLower(strings.TrimSpace(req.Email)))
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			internalError()
			return
		}
		// Unknown email and wrong password get the same answer.
		if err != nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
			return
		}

		accessToken, err := tokens.Create(user.ID)
		if err != nil {
			internalError()
			return
		}

		secret := make([]byte, 32)
		if _, err := rand.Read(secret); err != nil {
			internalError()
			return
		}
		sessionID := uuid.New()
		refreshToken := sessionID.String() + "." + base64.RawURLEncoding.EncodeToString(secret)

		_, err = queries.CreateSession(ctx, sqlc.CreateSessionParams{
			ID:               sessionID,
			UserID:           user.ID,
			RefreshTokenHash: hashToken(refreshToken),
			ExpiresAt:        time.Now().Add(refreshTTL),
		})
		if err != nil {
			internalError()
			return
		}

		setRefreshCookie(c, refreshToken, int(refreshTTL.Seconds()), secure)
		c.JSON(http.StatusOK, gin.H{
			"access_token": accessToken,
			"user": userResponse{
				ID: user.ID, Email: user.Email, FullName: user.FullName, CreatedAt: user.CreatedAt,
			},
		})
	}
}