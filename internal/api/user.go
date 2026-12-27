package api

import (
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"time"

	sqlc "bank/internal/db/sqlc"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

// Shape of the incoming JSON.
type createUserRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	FullName string `json:"full_name"`
}

// Shape of the outgoing JSON. It has no password hash.
type userResponse struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	FullName  string    `json:"full_name"`
	CreatedAt time.Time `json:"created_at"`
}

func createUser(queries *sqlc.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Read JSON
		var req createUserRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON"})
			return
		}

		// 2. Validate
		email := strings.ToLower(strings.TrimSpace(req.Email))
		fullName := strings.TrimSpace(req.FullName)

		addr, err := mail.ParseAddress(email)
		if err != nil || addr.Address != email || fullName == "" ||
			len(req.Password) < 8 || len(req.Password) > 72 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid email, password or full_name"})
			return
		}

		// 3. Hash the password
		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
			return
		}

		// 4. Save
		user, err := queries.CreateUser(c.Request.Context(), sqlc.CreateUserParams{
			Email:        email,
			PasswordHash: string(hash),
			FullName:     fullName,
		})
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique violation
				c.JSON(http.StatusConflict, gin.H{"error": "email already taken"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
			return
		}

		// 5. Respond
		c.JSON(http.StatusCreated, userResponse{
			ID:        user.ID,
			Email:     user.Email,
			FullName:  user.FullName,
			CreatedAt: user.CreatedAt,
		})
	}
}

func getMe(queries *sqlc.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, err := queries.GetUserByID(c.Request.Context(), c.GetInt64(userIDKey))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
			return
		}
		c.JSON(http.StatusOK, userResponse{
			ID: user.ID, Email: user.Email, FullName: user.FullName, CreatedAt: user.CreatedAt,
		})
	}
}