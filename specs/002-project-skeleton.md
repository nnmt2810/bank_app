# 002: Project skeleton

Status: Approved

## Problem
We need a runnable base (server, database, migrations) before building features.

## Requirements
- PostgreSQL starts with one command.
- Migrations from spec 001 can be applied and reverted.
- The Go server starts and answers a health check.
- Out of scope: business APIs, Vue app (added with the first UI), Redis, CI.

## Design

Tools to install: Git, Go, Docker Desktop.

Go packages: `github.com/gin-gonic/gin`, `github.com/jackc/pgx/v5`, `github.com/joho/godotenv` (load `.env`).
Migrations run with the `migrate/migrate` Docker image, sqlc with `sqlc/sqlc`.

```
bank/
  cmd/server/main.go     entry point
  internal/config/       load environment variables
  internal/api/          HTTP handlers and routes
  internal/db/migration/ SQL migrations
  specs/
  docker-compose.yaml    PostgreSQL
  .env.example
  .gitignore
  README.md
```

API: `GET /health` returns `200 {"status":"ok"}`, or `503` if the database is unreachable.

## Decisions
| Decision | Alternatives | Why |
|---|---|---|
| `cmd/` and `internal/` layout | Flat layout like the reference repo | Clearer separation |
| Tools run in Docker | Install locally | Fewer setup problems across machines |
| `.env` not committed | Commit `app.env` | Keeps secrets out of Git |

## Acceptance criteria
- [ ] `docker compose up -d` starts PostgreSQL
- [ ] Migration up, down, up succeeds
- [ ] `GET /health` returns 200
- [ ] `GET /health` returns 503 when PostgreSQL is stopped

## Self-check questions
1. Why is `.env` not committed?

## Change log
- 2026-12-26: First draft.
- 2026-12-26: Approved.
- 2026-12-26: Added godotenv, since Go does not load .env files by itself.