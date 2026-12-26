# 000: Overview

Status: Approved

## Goal
Build a simulated banking system to learn backend development, based on the ideas of techschool/simplebank with added features. No real money.

## Scope
- **Phase 1 (core):** sign up, log in, open account, simulated deposit, transfer, transaction history.
- **Phase 2 (safety):** idempotency key, daily limit, account locking, email OTP, audit log.
- **Phase 3 (professional):** admin dashboard, role-based access, statements, automated tests, full Dockerization, CI/CD.
- **Out of scope for now:** gRPC, Kubernetes/AWS.

## Decisions
| Decision | Why | Trade-off |
|---|---|---|
| Go + Gin | Static typing, good concurrency, matches the reference repo | New language to learn |
| PostgreSQL | Transactions and row locks | Schema must be designed up front |
| sqlc | SQL written by hand, typed Go code generated | Regenerate after query changes |
| Vue 3 | Matches the reference repo | New framework to learn |
| Redis from phase 2 | Phase 1 needs no queue | Infrastructure added later |
| No gRPC or K8s | Lower difficulty, no cloud cost | Less like a large system |

## Global rules
1. Money is stored as integers (`BIGINT`), never floating point.
2. Every balance change happens inside a transaction and creates an `entries` record.
3. Lock multiple accounts in ascending id order.
4. Balances are never negative.
5. The backend always validates input and permissions itself.
6. Passwords are stored only as hashes.

## Change log
- 2026-12-26: First draft
- 2026-12-26: Approved.