# 003: Authentication

Status: Done

## Problem
The system must know who is calling before anyone can touch an account.

## Requirements
- A user can sign up, log in, refresh an access token and log out.
- Out of scope: email verification, forgot password, roles, rate limiting.

## Design

Data: `users` and `sessions` from spec 001.

| Method and path | Request | Success | Errors |
|---|---|---|---|
| `POST /users` | email, password, full_name | 201 user | 400 invalid, 409 email taken |
| `POST /auth/login` | email, password | 200 access_token, refresh_token, user | 400, 401 |
| `POST /auth/refresh` | refresh_token | 200 access_token | 400, 401 |
| `POST /auth/logout` | refresh_token | 204 | 400 |
| `GET /users/me` | header `Authorization: Bearer <token>` | 200 user | 401 |

Rules:
- Email is trimmed and lowercased.
- Password is 8 to 72 bytes (bcrypt limit).
- Responses never contain `password_hash`.
- Access token: JWT, HS256, 15 minutes, claims `sub` (user id), `iat`, `exp`.
- Refresh token: `<session_id>.<random 32 bytes>`, 7 days. Only its SHA-256 hash is stored.
- Refresh fails if the session is missing, expired, revoked or the hash differs.
- Logout sets `revoked_at`.
- Login failure returns the same message for unknown email and wrong password.
- New env variable `JWT_SECRET`, at least 32 bytes; the server refuses to start otherwise.

Packages: `github.com/golang-jwt/jwt/v5`, `golang.org/x/crypto/bcrypt`, sqlc for queries.

## Decisions
| Decision | Alternatives | Why |
|---|---|---|
| JWT for access tokens | PASETO | Widely used, well documented |
| Accept only HS256 when verifying | Trust the token header | Prevents algorithm substitution |
| Random refresh token | JWT refresh token | It is checked in the database anyway, so claims add nothing |
| SHA-256 for refresh tokens | bcrypt | The token is long and random; bcrypt is for weak secrets |

Known limit: after logout, an access token stays valid until it expires (at most 15 minutes).

Known limit: login with an unknown email answers faster than with a wrong password, which hints whether an email exists (sign-up 409 already reveals this). Revisit with rate limiting.

Testing: API tests use a real PostgreSQL database from `TEST_DATABASE_URL`, whose name must end in `_test`; it is wiped before each test.

## Acceptance criteria
- [x] Sign up then log in succeeds
- [x] Duplicate email returns 409
- [x] Wrong password returns 401
- [x] Missing, expired or altered access token returns 401
- [x] Refresh after logout returns 401

## Self-check questions
1. Why can an access token still work after logout?
2. Why use the same login error for both cases?

## Change log
- 2026-12-27: First draft.
- 2026-12-27: Approved.
- 2026-12-27: Done. All acceptance tests pass.