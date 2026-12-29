# 006: Transaction history

Status: Done

## Problem
A user needs to see why an account has its current balance.

## Requirements
- List the entries of an own account, newest first, page by page.
- Out of scope: date filters, export, statements (phase 3).

## Design

| Method and path | Query | Success | Errors |
|---|---|---|---|
| `GET /accounts/:id/entries` | limit, before_id | 200 | 400, 401, 404 |

- `limit`: 1 to 100, default 20. `before_id`: optional, positive.
- 404 if the account is missing or not owned by the caller.

Response: `{"entries": [...], "next_before_id": 123}`. Each entry has id, amount, balance_after, created_at, transfer_id and counterparty_account_id (both null for a deposit). `next_before_id` is null on the last page.

Flow:
1. Check ownership with `GetAccount`.
2. Select entries joined (LEFT JOIN) with transfers, `id < before_id`, ordered by id descending, `limit + 1` rows.
3. The extra row only tells whether another page exists; do not return it.

Data: migration `000002` adds an index on `entries (account_id, id)`.

## Decisions
| Decision | Alternatives | Why |
|---|---|---|
| Cursor pagination (`before_id`) | Page number with OFFSET | New entries do not shift pages; no skipped rows are read |
| Order by id | Order by created_at | Unique, and follows balance order because the account row is locked first |
| New migration | Edit `000001` | Applied migrations are never changed |

## Acceptance criteria
- [x] Deposit and transfer appear with the correct sign and counterparty
- [x] Pages have no duplicates and no gaps
- [x] Another user's account returns 404
- [x] Invalid limit returns 400
- [x] An account with no entries returns an empty list

## Self-check questions
1. Why not use page numbers?
2. Why add a new migration instead of editing the first one?

## Change log
- 2026-12-27: First draft.
- 2026-12-27: Approved.
- 2026-12-27: Done. All acceptance tests pass.