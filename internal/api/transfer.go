package api

import (
	"errors"
	"net/http"

	"bank/internal/store"

	"github.com/gin-gonic/gin"
)

const maxTransfer = 1_000_000_000

type transferRequest struct {
	FromAccountID int64  `json:"from_account_id" binding:"required,min=1"`
	ToAccountID   int64  `json:"to_account_id" binding:"required,min=1"`
	Amount        int64  `json:"amount" binding:"required,min=1"`
	Currency      string `json:"currency" binding:"required,oneof=VND USD"`
}

func createTransfer(s *store.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req transferRequest
		if err := c.ShouldBindJSON(&req); err != nil || req.Amount > maxTransfer {
			fail(c, http.StatusBadRequest, "invalid request")
			return
		}
		result, err := s.Transfer(c.Request.Context(), store.TransferParams{
			UserID:        c.GetInt64(userIDKey),
			FromAccountID: req.FromAccountID,
			ToAccountID:   req.ToAccountID,
			Amount:        req.Amount,
			Currency:      req.Currency,
		})
		switch {
		case err == nil:
			c.JSON(http.StatusCreated, result)
		case errors.Is(err, store.ErrSameAccount):
			fail(c, http.StatusBadRequest, err.Error())
		case errors.Is(err, store.ErrAccountNotFound):
			fail(c, http.StatusNotFound, err.Error())
		case errors.Is(err, store.ErrCurrencyMismatch), errors.Is(err, store.ErrInsufficientFunds):
			fail(c, http.StatusUnprocessableEntity, err.Error())
		default:
			fail(c, http.StatusInternalServerError, "internal error")
		}
	}
}