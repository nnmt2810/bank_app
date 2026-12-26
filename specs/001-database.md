# 001: Database

Status: Approved

## Problem
Store users, accounts and money movements so that balances are always correct and every change can be traced.

## Requirements
- A user owns accounts, at most one per currency (VND, USD).
- Deposits and transfers are recorded and cannot be silently lost.
- Out of scope: phase 2 tables (idempotency keys, limits, OTP, audit log).

## Design

```sql
CREATE TABLE users (
  id            BIGSERIAL PRIMARY KEY,
  email         TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  full_name     TEXT NOT NULL,
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE accounts (
  id         BIGSERIAL PRIMARY KEY,
  user_id    BIGINT NOT NULL REFERENCES users(id),
  currency   TEXT NOT NULL CHECK (currency IN ('VND', 'USD')),
  balance    BIGINT NOT NULL DEFAULT 0 CHECK (balance >= 0),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (user_id, currency)
);

CREATE TABLE transfers (
  id              BIGSERIAL PRIMARY KEY,
  from_account_id BIGINT NOT NULL REFERENCES accounts(id),
  to_account_id   BIGINT NOT NULL REFERENCES accounts(id),
  amount          BIGINT NOT NULL CHECK (amount > 0),
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  CHECK (from_account_id <> to_account_id)
);

CREATE TABLE entries (
  id            BIGSERIAL PRIMARY KEY,
  account_id    BIGINT NOT NULL REFERENCES accounts(id),
  transfer_id   BIGINT REFERENCES transfers(id), -- NULL means deposit
  amount        BIGINT NOT NULL CHECK (amount <> 0),
  balance_after BIGINT NOT NULL CHECK (balance_after >= 0),
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE sessions (
  id                 UUID PRIMARY KEY,
  user_id            BIGINT NOT NULL REFERENCES users(id),
  refresh_token_hash TEXT NOT NULL,
  expires_at         TIMESTAMPTZ NOT NULL,
  revoked_at         TIMESTAMPTZ,
  created_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX ON entries (account_id, created_at);
CREATE INDEX ON transfers (from_account_id);
CREATE INDEX ON transfers (to_account_id);
CREATE INDEX ON sessions (user_id);
```

Amounts use the smallest unit of the currency: dong for VND, cents for USD.

## Decisions
| Decision | Alternatives | Why |
|---|---|---|
| Store `balance` and also `entries` | Sum entries on every read | Fast reads, lockable row, history kept for reconciliation |
| `balance_after` in entries | Compute when reading | Simple history screen |
| One account per currency | Many accounts per currency | Simpler for phase 1 |
| Same-currency check in Go | Database trigger | Easier to read and test |
| Hash refresh tokens | Store raw token | A database leak does not expose usable tokens |

## Acceptance criteria
- [ ] Migration up and down both run cleanly
- [ ] Negative balance is rejected
- [ ] Transfer to the same account is rejected
- [ ] Second account with the same currency is rejected

## Self-check questions
1. Why keep both `balance` and `entries`?
2. Which constraint still protects us if the Go code forgets to check the balance?

## Change log
- 2026-12-26: First draft.
- 2026-12-26: Approved.