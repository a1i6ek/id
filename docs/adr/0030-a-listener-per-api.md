# 0030 A listener for each API

- **Status:** Accepted (2026-12-19). Supersedes 0016.

## Context

0016 put every API on one port and split them by path. Integrations were to
see one issuer, `https://auth.example.com`; each person's own account was to
move to a site of its own, `https://my.example.com`; and the admin panel to
an internal host. One port that answers all three by path makes the routing
of one site depend on the paths of the others, and lets anything that reaches
the port reach every API: a proxy sent straight to it had to refuse
`/api/v1/admin` itself.

## Decision

The server listens three times, from one binary:

| Listener        | Default          | Serves                                                                                                  | Its app     |
| --------------- | ---------------- | ------------------------------------------------------------------------------------------------------- | ----------- |
| `ID_AUTH_ADDR`  | `127.0.0.1:8080` | The provider (`/oauth2`, `/.well-known`, social and SSO), `/webhooks`, `/api/v1/auth`, `/api/v1/native` | `web/auth`  |
| `ID_MY_ADDR`    | `127.0.0.1:8081` | `/api/v1/my`                                                                                            | `web/my`    |
| `ID_ADMIN_ADDR` | `127.0.0.1:8082` | `/api/v1/admin`                                                                                         | `web/admin` |

`http.New` returns the three handlers. Each has its own gin engine, CSRF
origin, cookies, HSTS and rate-limit bucket, and serves `/healthz` and
`/readyz`; a path is served by one listener only, and the others answer it
`404`. Metrics stay on `ID_METRICS_ADDR` (0020). The listeners start
together and stop together: one failing stops the rest.

`ID_ADDR` and `ID_ACCOUNT_URL` do nothing; a server that still has them
starts, and warns. Two listeners on one address, or one with none, are
refused at start.

The sign-in pages move from `web/id` to `web/auth`, and stay the issuer's
origin: the session cookie that single sign-on reads is that origin's.
The account pages move to `web/my`, a client of the issuer (0031).

## Alternatives rejected

- **One port, split by path (0016).** Kept every site's routing on one
  table, and every API behind one port.
- **A binary per API.** Three deployments of one codebase sharing one
  database, its migrations and its signing keys, for no isolation a port
  does not already give inside the compose network.
- **The account pages on the issuer's origin.** The user wanted
  `my.example.com`, and the issuer's origin is what integrations name.

## Consequences

- The compose stack runs `auth-app` (3000), `admin-app` (3001) and `my-app`
  (3002); the server's three ports are reached only on the compose network,
  each by its own app (`my-app` also reaches the token endpoint at 8080).
- `make dev` runs the APIs on 8080–8082 and the apps on 5173 (auth), 5174
  (admin), 5175 (docs) and 5176 (my).
- A deployment that published 8080 for the admin API breaks: the admin API
  is on 8082, behind the admin app.
