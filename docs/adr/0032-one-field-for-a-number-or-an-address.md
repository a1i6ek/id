# 0032 One field for a number or an address

- **Status:** Accepted (2026-12-19)

## Context

The sign-in page asked for a phone number on one tab and an address on
another, and each had its own start (`/login/phone`, `/login/email`, and
their native twins). People sign in with either, and should not have to
choose a tab before typing.

## Decision

One field takes either. `POST /api/v1/auth/login/start` and
`POST /api/v1/native/login/start` take `{request, identifier, channel}`;
`model.ParseIdentifier` reads anything with an `@` as an address (a bare
`mail.ParseAddress`) and anything else as a number (`NormalizePhone`, E.164).
An address is sent an emailed code; a number a code by the channel given,
or the first set up. The answer says which (`kind`) with that sign-in's
challenge. Everything after — the codes, resends, throttles, the
one-per-resend-wait rule, registration by code — is the existing emailed and
phone sign-ins', unchanged. The old starts are removed.

The page recognises the kind as it is typed — a country chip and grouping
for a number, an address left as typed — and offers the channel tiles only
for a number; the server's reading decides. A password, SSO and passkeys
still follow an address.

## Consequences

- A mobile app calling `/api/v1/native/email` or `/api/v1/native/phone`
  moves to `/api/v1/native/login/start`.
- Something unreadable either way answers `400 identifier_invalid`.
