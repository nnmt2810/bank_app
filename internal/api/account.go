package api

import (
	"errors"
	"net/http"
	"strconv"

	sqlc "bank/internal/db/sqlc"
	"bank/internal/store"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const maxDeposit = 1_000_000_000

func fail(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"error": message})
}

// accountID reads :id from the path.
func accountID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		fail(c, http.StatusBadRequest, "invalid account id")
		return 0, false
	}
	return id, true
}

func createAccount(q *sqlc.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Currency string `json:"currency" binding:"required,oneof=VND USD"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			fail(c, http.StatusBadRequest, "currency must be VND or USD")
			return
		}
		account, err := q.CreateAccount(c.Request.Context(), sqlc.CreateAccountParams{
			UserID:   c.GetInt64(userIDKey),
			Currency: req.Currency,
		})
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			fail(c, http.StatusConflict, "account already exists")
			return
		}
		if err != nil {
			fail(c, http.StatusInternalServerError, "internal error")
			return
		}
		c.JSON(http.StatusCreated, account)
	}
}

func listAccounts(q *sqlc.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		accounts, err := q.ListAccounts(c.Request.Context(), c.GetInt64(userIDKey))
		if err != nil {
			fail(c, http.StatusInternalServerError, "internal error")
			return
		}
		c.JSON(http.StatusOK, gin.H{"accounts": accounts})
	}
}

func getAccount(q *sqlc.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := accountID(c)
		if !ok {
			return
		}
		account, err := q.GetAccount(c.Request.Context(), sqlc.GetAccountParams{
			ID:     id,
			UserID: c.GetInt64(userIDKey),
		})
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "account not found")
			return
		}
		if err != nil {
			fail(c, http.StatusInternalServerError, "internal error")
			return
		}
		c.JSON(http.StatusOK, account)
	}
}

func deposit(s *store.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := accountID(c)
		if !ok {
			return
		}
		var req struct {
			Amount int64 `json:"amount"`
		}
		if err := c.ShouldBindJSON(&req); err != nil || req.Amount < 1 || req.Amount > maxDeposit {
			fail(c, http.StatusBadRequest, "invalid amount")
			return
		}
		result, err := s.Deposit(c.Request.Context(), c.GetInt64(userIDKey), id, req.Amount)
		if errors.Is(err, store.ErrAccountNotFound) {
			fail(c, http.StatusNotFound, "account not found")
			return
		}
		if err != nil {
			fail(c, http.StatusInternalServerError, "internal error")
			return
		}
		c.JSON(http.StatusOK, result)
	}
}