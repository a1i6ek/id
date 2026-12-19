# 0034 No API documentation app

- **Status:** Accepted (2026-12-19). Supersedes 0024.

## Context

0024 added `web/docs`, a hand-written manual of every endpoint in English
and Russian, held to the routes by `TestEveryRouteIsDocumented`. Every
change to the API had to be written twice more, and the project is no
longer published for outside readers who need it.

## Decision

- `web/docs`, its port (5176) and `TestEveryRouteIsDocumented` are removed.
- What integrators need stays: discovery
  (`/.well-known/openid-configuration`), `docs/clients.md`,
  `docs/threat-model.md` and the ADRs.

## Consequences

- An endpoint is added without an article; the apps' `types.ts` and
  `apitypes.Match` still hold each answer to what the apps read.
- `make dev` runs three apps: auth 5173, my 5174, admin 5175.
