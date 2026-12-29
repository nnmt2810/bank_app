# Banking System Specs

Specs are the source of truth: **write and approve the spec before writing code.** Everything in the codebase is written in English.

## Workflow for each feature
1. Copy `_template.md` to `NNN-feature-name.md`, status `Draft`.
2. Discuss, settle, set status to `Approved`.
3. Create branch `feature/NNN-feature-name`, write code and tests against the acceptance criteria.
4. Review, merge, set status to `Done`.
5. To change the design, update the spec first and record it in "Change log".

## Spec index
| Spec | Content | Status |
|---|---|---|
| 000-overview | Scope, tech stack, global rules | Approved |
| 001-database | Table design | Approved |
| 002-project-skeleton | Folder structure, Docker | Done |
| 003-auth | Sign up, log in, tokens | Done |
| 004-accounts-deposit | Open account, simulated deposit | Done |
| 005-transfers | Transactions, locking | Done |
| 006-history | Transaction history | Done |
| 007-cookie-auth | Refresh token in HttpOnly cookie | Approved |
| 008-web-ui | Vue 3 app | Not written |