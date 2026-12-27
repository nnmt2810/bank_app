# 004: Accounts and deposit

Status: Done

## Problem
A logged-in user needs accounts with money before transfers can exist.

## Requirements
- Open an account (VND or USD), list own accounts, view one, deposit simulated money.
- Out of scope: closing accounts, withdrawal, transfers, history screen.

## Design

Data: `accounts` and `entries` from spec 001. All routes require an access token.

| Method and path | Request | Success | Errors |
|---|---|---|---|
| `POST /accounts` | currency | 201 account | 400, 401, 409 already exists |
| `GET /accounts` | | 200 `{"accounts": [...]}` | 401 |
| `GET /accounts/:id` | | 200 account | 400, 401, 404 |
| `POST /accounts/:id/deposit` | amount | 200 account and entry | 400, 401, 404 |

Rules:
- The owner always comes from the token, never from the request body.
- Another user's account returns 404, the same as a missing one.
- `amount` is an integer from 1 to 1,000,000,000 in the smallest unit.

Deposit flow, in one transaction:
1. `UPDATE accounts SET balance = balance + amount WHERE id = ? AND user_id = ? RETURNING *` (locks the row).
2. No row: roll back, return 404.
3. Insert an `entries` row with `transfer_id` NULL and `balance_after` from step 1.
4. Commit.

## Decisions
| Decision | Alternatives | Why |
|---|---|---|
| Add in SQL (`balance + amount`) | Read, compute in Go, write | No lost updates |
| 404 for others' accounts | 403 | Does not reveal which ids exist |
| Transaction logic in `internal/store` | Inside the HTTP handler | Reused and tested separately |

Known limit: a repeated deposit request adds money twice until idempotency keys (phase 2).

## Acceptance criteria
- [x] Open, list and view an account
- [x] Second account with the same currency returns 409
- [x] Deposit updates the balance and creates one entry
- [x] Invalid amount returns 400
- [x] Another user's account returns 404 and is unchanged
- [x] 10 concurrent deposits give the exact total

## Self-check questions
1. Why must the balance update and the entry share a transaction?
2. Why does the request body not contain a user id?

## Change log
- 2026-12-27: First draft.
- 2026-12-27: Approved.
- 2026-12-27: Done. All acceptance tests pass.