package api

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	sqlc "bank/internal/db/sqlc"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type entryResponse struct {
	ID                    int64     `json:"id"`
	Amount                int64     `json:"amount"`
	BalanceAfter          int64     `json:"balance_after"`
	CreatedAt             time.Time `json:"created_at"`
	TransferID            *int64    `json:"transfer_id"` // nil becomes null
	CounterpartyAccountID *int64    `json:"counterparty_account_id"`
}

func listEntries(q *sqlc.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := accountID(c)
		if !ok {
			return
		}
		limit, err := strconv.Atoi(c.DefaultQuery("limit", "20"))
		if err != nil || limit < 1 || limit > 100 {
			fail(c, http.StatusBadRequest, "limit must be 1 to 100")
			return
		}
		var beforeID pgtype.Int8 // empty means NULL
		if raw, present := c.GetQuery("before_id"); present {
			n, err := strconv.ParseInt(raw, 10, 64)
			if err != nil || n < 1 {
				fail(c, http.StatusBadRequest, "invalid before_id")
				return
			}
			beforeID = pgtype.Int8{Int64: n, Valid: true}
		}

		ctx := c.Request.Context()
		// 1. Ownership check.
		_, err = q.GetAccount(ctx, sqlc.GetAccountParams{ID: id, UserID: c.GetInt64(userIDKey)})
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "account not found")
			return
		}
		if err != nil {
			fail(c, http.StatusInternalServerError, "internal error")
			return
		}

		// 2. Ask for one extra row to know if there is a next page.
		rows, err := q.ListEntries(ctx, sqlc.ListEntriesParams{
			AccountID: id,
			BeforeID:  beforeID,
			PageLimit: int32(limit) + 1,
		})
		if err != nil {
			fail(c, http.StatusInternalServerError, "internal error")
			return
		}
		var next *int64
		if len(rows) > limit {
			rows = rows[:limit]
			next = &rows[limit-1].ID
		}

		entries := make([]entryResponse, 0, len(rows))
		for _, row := range rows {
			item := entryResponse{
				ID: row.ID, Amount: row.Amount,
				BalanceAfter: row.BalanceAfter, CreatedAt: row.CreatedAt,
			}
			if row.TransferID.Valid {
				item.TransferID = &row.TransferID.Int64
				other := row.FromAccountID.Int64
				if other == id {
					other = row.ToAccountID.Int64
				}
				item.CounterpartyAccountID = &other
			}
			entries = append(entries, item)
		}
		c.JSON(http.StatusOK, gin.H{"entries": entries, "next_before_id": next})
	}
}