# 0033 Handlers grouped by the site that serves them

- **Status:** Accepted (2026-12-19)

## Context

0030 gave each API a listener: auth signs people in, my is each person's
profile and settings, admin manages users, applications and settings. The
handler packages still sat side by side under `internal/http`, forty-five
of them, and one `server.go` held every route table, so nothing in the
tree said which site a package served.

## Decision

- `internal/http/auth/` holds the provider and sign-in handlers (`oauth`,
  `login`, `steps`, `native`, `phonehook`); `internal/http/my/` the
  profile and settings (`profile`, `twostep`); `internal/http/admin/` the
  rest of the admin API.
- What more than one site uses stays in `internal/http` itself: `session`,
  `signedin`, `csrf`, `cors`, `ratelimit`, `respond`, `middleware`,
  `services`, `audit`, `query`, `validate`, `apitypes`.
- `server.go` builds the three sites; `auth.go`, `my.go` and `admin.go`
  hold each one's handlers and route table.
- No site's package imports another site's (`TestNoSiteImportsAnothersHandlers`).

## Consequences

- An endpoint is added under its site's folder and mounted in that site's
  file; where it goes says which listener serves it.
- Package names are unchanged; only import paths moved.
