# 007: Refresh token in an HttpOnly cookie

Status: Done

## Problem
A browser app must keep the refresh token where JavaScript cannot read it.

## Requirements
- Login sets a cookie; refresh and logout use it.
- Out of scope: refresh token rotation, the Vue app (008).

## Design

This changes the API of spec 003.

| Method and path | Request | Success | Errors |
|---|---|---|---|
| `POST /auth/login` | email, password | 200 access_token, user, sets cookie | 400, 401 |
| `POST /auth/refresh` | cookie, CSRF header | 200 access_token | 401, 403 |
| `POST /auth/logout` | cookie, CSRF header | 204, clears cookie | 403 |

Cookie `refresh_token`: `HttpOnly`, `SameSite=Strict`, `Path=/auth`, max age 7 days, `Secure` unless `COOKIE_SECURE=false` (local http only).

CSRF: refresh and logout require the header `X-CSRF-Protection: 1`, else 403. Another origin cannot send a custom header without a CORS preflight, and the server allows no CORS.

The Vue dev proxy (008) must rewrite the cookie path from `/auth` to `/api/auth`.

## Decisions
| Decision | Alternatives | Why |
|---|---|---|
| HttpOnly cookie | localStorage | Scripts cannot read the token |
| Access token stays in the body, kept in memory | Also a cookie | Other routes then need no CSRF defense |
| SameSite=Strict plus custom header | SameSite only | Other ports and subdomains count as same site |

Known limit: an XSS script can still call the API while the page is open.

## Acceptance criteria
- [x] Login sets the cookie with these attributes and returns no refresh token in the body
- [x] Refresh works with cookie and header
- [x] Missing header returns 403
- [x] Missing cookie on refresh returns 401
- [x] After logout, the old cookie returns 401

## Self-check questions
1. What does HttpOnly protect against, and what does it not?
2. Why does a cookie need CSRF protection when a Bearer header does not?

## Change log
- 2026-12-29: First draft.
- 2026-12-29: Approved.
- 2026-12-29: Done. All acceptance tests pass.