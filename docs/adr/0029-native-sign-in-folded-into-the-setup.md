# 0029 Native sign-in folded into the setup

- **Status:** Accepted (2026-12-18)

## Context

0025 left no changelogs. Seven followed, and none shipped: native sign-in
(2) and app attestation (3) for ADR 0027; three steps towards where a
provider's app settings live, the last of them undoing the others (4–6);
phone sign-in by default for what still held its defaults (7); and Expo
Go's redirects taken away with their switch (8). Every database is made
again from empty, so nothing that must be kept runs on any of them.

## Decision

They are folded into the setup as 0022, 0023 and 0025 did: version 1 makes
the schema as the models describe it today, with `native_sign_in` and app
attestation's columns on `applications`, no `allow_development_redirects`,
`native` on `authorization_requests`, `native_client_ids` on
`social_providers`, and the `app_challenges` and `app_attest_keys` tables.
The seeded default flow already offers the phone code
(`model.DefaultLoginFlow`). There are no changelogs until the next change.

0025 stands, with one change: what tells a version 1 from before a fold
apart is `social_providers.native_client_ids`, which no earlier setup has.

## Consequences

- A database that applied any of versions 2–8, or whose version 1 has no
  `social_providers.native_client_ids`, is refused (`ErrSquashedHistory`)
  and rebuilt: in production, dropped and made again; a development one
  with `make db-reset`, which drops its tables first.
- What changelog 7 converted for an existing installation no longer runs:
  a new installation starts with the defaults.
- `make migrate-new` writes version 2 as the next change.
