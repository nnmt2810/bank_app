package store

import (
	"context"
	"errors"
	"fmt"

	sqlc "bank/internal/db/sqlc"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrAccountNotFound = errors.New("account not found")

// Store runs operations that need a transaction.
type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

type DepositResult struct {
	Account sqlc.Account `json:"account"`
	Entry   sqlc.Entry   `json:"entry"`
}

// Deposit adds money to an account owned by userID.
func (s *Store) Deposit(ctx context.Context, userID, accountID, amount int64) (DepositResult, error) {
	var result DepositResult

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return result, fmt.Errorf("begin: %w", err)
	}
	// Does nothing if the transaction was already committed.
	defer tx.Rollback(ctx)

	q := sqlc.New(tx) // queries that run inside this transaction

	// 1. Add the money. This also locks the row until commit.
	account, err := q.AddAccountBalance(ctx, sqlc.AddAccountBalanceParams{
		Amount: amount,
		ID:     accountID,
		UserID: userID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return result, ErrAccountNotFound
	}
	if err != nil {
		return result, fmt.Errorf("add balance: %w", err)
	}

	// 2. Record why the balance changed.
	entry, err := q.CreateEntry(ctx, sqlc.CreateEntryParams{
		AccountID:    account.ID,
		TransferID:   pgtype.Int8{}, // NULL means deposit
		Amount:       amount,
		BalanceAfter: account.Balance,
	})
	if err != nil {
		return result, fmt.Errorf("create entry: %w", err)
	}

	// 3. Make both changes permanent.
	if err := tx.Commit(ctx); err != nil {
		return result, fmt.Errorf("commit: %w", err)
	}
	result.Account, result.Entry = account, entry
	return result, nil
}