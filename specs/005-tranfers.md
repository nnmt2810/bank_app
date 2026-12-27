# 005: Transfers

Status: Done

## Problem
Users need to send money to another account without ever losing or creating money.

## Requirements
- Transfer from an own account to another account with the same currency.
- Out of scope: idempotency keys, daily limit, OTP, fees, history screen.

## Design

| Method and path | Request | Success | Errors |
|---|---|---|---|
| `POST /transfers` | from_account_id, to_account_id, amount, currency | 201 | 400, 401, 404, 422 |

- 400: invalid input, same account, or amount outside 1 to 1,000,000,000.
- 404: source missing or not owned by the caller, or destination missing.
- 422: currency mismatch or insufficient balance.

Response: the transfer, the source account and the source entry. Nothing about the recipient's balance.

Flow, in one transaction:
1. Lock both accounts with `SELECT ... FOR NO KEY UPDATE`, lower id first.
2. Check ownership, currency of both accounts, then balance.
3. Insert the `transfers` row.
4. Subtract from the source, add to the destination.
5. Insert two `entries` rows.
6. Commit.

## Decisions
| Decision | Alternatives | Why |
|---|---|---|
| Lock first, then check | Check, then update | The balance cannot change between check and update |
| Ascending id lock order | Source first | Prevents deadlock between opposite transfers |
| `FOR NO KEY UPDATE` | `FOR UPDATE` | Ids never change, so inserts referencing the account are not blocked |
| Client sends currency | Infer from source | Catches a client that means a different currency |

Known limit: a repeated request transfers twice until idempotency keys (phase 2).

## Acceptance criteria
- [x] Transfer moves money and creates one transfer and two entries
- [x] Insufficient balance returns 422 and changes nothing
- [x] Currency mismatch returns 422
- [x] Same account returns 400
- [x] Source owned by another user returns 404
- [x] Concurrent transfers never make a balance negative
- [x] Concurrent A to B and B to A transfers finish without deadlock

## Self-check questions
1. Why lock before checking the balance?
2. Why must the lock order not depend on who sends?

## Change log
- 2026-12-27: First draft.
- 2026-12-27: Approved.
- 2026-12-27: Done. All acceptance tests pass.