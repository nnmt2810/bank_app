package store

import (
	"context"
	"errors"
	"fmt"

	sqlc "bank/internal/db/sqlc"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

var (
	ErrSameAccount       = errors.New("source and destination are the same")
	ErrCurrencyMismatch  = errors.New("currency mismatch")
	ErrInsufficientFunds = errors.New("insufficient balance")
)

type TransferParams struct {
	UserID        int64 // the caller, taken from the token
	FromAccountID int64
	ToAccountID   int64
	Amount        int64 // must be positive, validated by the caller
	Currency      string
}

type TransferResult struct {
	Transfer sqlc.Transfer `json:"transfer"`
	Account  sqlc.Account  `json:"account"` // source account only
	Entry    sqlc.Entry    `json:"entry"`
}

func (s *Store) Transfer(ctx context.Context, p TransferParams) (TransferResult, error) {
	var result TransferResult
	if p.FromAccountID == p.ToAccountID {
		return result, ErrSameAccount
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return result, fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback(ctx)
	q := sqlc.New(tx)

	// 1. Lock both accounts, lower id first, to avoid deadlock.
	locked := make(map[int64]sqlc.Account)
	for _, id := range []int64{min(p.FromAccountID, p.ToAccountID), max(p.FromAccountID, p.ToAccountID)} {
		account, err := q.GetAccountForUpdate(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return result, ErrAccountNotFound
		}
		if err != nil {
			return result, fmt.Errorf("lock account: %w", err)
		}
		locked[id] = account
	}
	from, to := locked[p.FromAccountID], locked[p.ToAccountID]

	// 2. Check ownership first, then currency, then balance.
	if from.UserID != p.UserID {
		return result, ErrAccountNotFound
	}
	if from.Currency != p.Currency || to.Currency != p.Currency {
		return result, ErrCurrencyMismatch
	}
	if from.Balance < p.Amount {
		return result, ErrInsufficientFunds
	}

	// 3. Record the transfer.
	result.Transfer, err = q.CreateTransfer(ctx, sqlc.CreateTransferParams{
		FromAccountID: from.ID,
		ToAccountID:   to.ID,
		Amount:        p.Amount,
	})
	if err != nil {
		return TransferResult{}, fmt.Errorf("create transfer: %w", err)
	}

	// 4 and 5. Change one balance and record its entry.
	move := func(account sqlc.Account, amount int64) (sqlc.Account, sqlc.Entry, error) {
		updated, err := q.AddAccountBalance(ctx, sqlc.AddAccountBalanceParams{
			Amount: amount,
			ID:     account.ID,
			UserID: account.UserID,
		})
		if err != nil {
			return sqlc.Account{}, sqlc.Entry{}, fmt.Errorf("add balance: %w", err)
		}
		entry, err := q.CreateEntry(ctx, sqlc.CreateEntryParams{
			AccountID:    updated.ID,
			TransferID:   pgtype.Int8{Int64: result.Transfer.ID, Valid: true},
			Amount:       amount,
			BalanceAfter: updated.Balance,
		})
		if err != nil {
			return sqlc.Account{}, sqlc.Entry{}, fmt.Errorf("create entry: %w", err)
		}
		return updated, entry, nil
	}

	result.Account, result.Entry, err = move(from, -p.Amount)
	if err != nil {
		return TransferResult{}, err
	}
	if _, _, err = move(to, p.Amount); err != nil {
		return TransferResult{}, err
	}

	// 6. Commit.
	if err := tx.Commit(ctx); err != nil {
		return TransferResult{}, fmt.Errorf("commit: %w", err)
	}
	return result, nil
}