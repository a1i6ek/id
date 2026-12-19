# ID

An OAuth 2.0 authorization server and OpenID Connect provider in Go, with
hosted sign-in pages and an admin panel.

| Part        | What it is                                                                   |
| ----------- | ---------------------------------------------------------------------------- |
| API (Go)    | The provider and auth API (:8080), the My API (:8081), the admin API (:8082) |
| `web/auth`  | The sign-in pages, at the issuer (`auth.example.com`)                        |
| `web/my`    | Each person's own account (`my.example.com`), a client of the issuer         |
| `web/admin` | The admin panel                                                              |
| `web/docs`  | The API documentation, in English and Russian                                |

## Features

- **OAuth 2.0:** authorization code with PKCE (always), PAR, device grant,
  client credentials, refresh rotation with reuse detection, token exchange
  (RFC 8693), dynamic registration, introspection (RFC 9701) and revocation.
- **OpenID Connect:** ID tokens (RS256, PS256, ES256), userinfo, discovery,
  RP-initiated and back-channel logout.
- **Client profiles:** web, SPA, mobile, desktop and server, each limited to
  what it may use (`docs/clients.md`). An application is made from its
  kind, a name and a callback URL; the server decides the rest. A server
  signs with a key the admin panel makes for it, or uses a client secret;
  browser apps are held to their allowed origins.
- **Ready-made setup:** each application's Connect tab gives its endpoints,
  client ID, redirects, scopes and what its client must do, as values to
  copy; each API's overview gives its audience, issuer and keys, and what to
  check on every token.
- **Signing in:** login flows of on/off switches; an emailed code and a
  phone code, both on by default (a new address or number signs up by its
  code; the phone code by Telegram or WhatsApp, the person's pick, from the
  countries the panel allows; accounts may have a number and no address),
  passwords instead, a username made from the address (shown, never signed in
  with), passkeys, social providers (Google, Apple, Yandex, VK, Telegram,
  any OIDC; an account keeps the address and number its provider proved,
  or signs in through the provider alone with neither) and enterprise SSO
  (OIDC, SAML 2.0).
- **Native sign-in:** the organisation's own mobile or desktop app may sign
  people in from its own screens, under its login flow, and is handed a
  PKCE-bound code (ADR 0027); social providers through the system browser
  or the ID token of Google's, Apple's or Telegram's own SDK; App Attest
  and Play Integrity prove the start comes from the genuine app on a real
  device, monitored or required. A mobile app keeps its own settings in
  its project (ADR 0028); the server decides what each sign-in offers.
- **Two-step verification:** authenticator apps and passkeys, optional or
  required per flow.
- **Administration:** applications, APIs and scopes, users and roles, an
  activity log, languages, and roles for administrators.
- **Hardened:** sealed secrets, throttled (never locked) sign-in, strict
  redirect matching, guarded outbound calls, CSP and security headers.

## How it fits together

```mermaid
flowchart LR
    browser([Browser])
    app([Your application])

    subgraph ID
        auth["web/auth<br/>sign-in pages"]
        my["web/my<br/>account"]
        admin["web/admin<br/>admin panel"]
        api["API (Go)<br/>:8080 auth · :8081 my · :8082 admin"]
    end

    db[(PostgreSQL)]
    redis[(Redis, optional)]
    idp([Social & SSO providers])

    browser --> auth
    browser --> my
    browser --> admin
    app -- "/oauth2/token, /oauth2/userinfo" --> auth
    auth -- "/oauth2, /.well-known, /api/v1/auth, /api/v1/native, /webhooks (:8080)" --> api
    my -- "/api/v1/my with the session's token (:8081)" --> api
    admin -- "/api/v1/admin (:8082)" --> api
    api --> db
    api --> redis
    api -- "guarded client" --> idp
```

Each app is a SvelteKit server that renders its pages and passes the API's
paths on to it, so every origin is an app's and the API is never exposed.
Postgres holds everything; Redis is a cache and can be left out.

## How a sign-in works

The authorization code flow with PKCE, which every client uses:

```mermaid
sequenceDiagram
    autonumber
    participant U as Person
    participant A as Application
    participant V as ID
    U->>A: Open the application
    A->>V: /oauth2/authorize (client_id, redirect_uri, scope, state, code_challenge)
    V->>U: Sign-in page (address, password or passkey, two-step, consent)
    U->>V: Signs in
    V->>A: Redirect to redirect_uri with code and state
    A->>V: /oauth2/token (code, code_verifier, client authentication)
    V->>A: access_token, id_token, refresh_token
    A->>V: /oauth2/userinfo (access_token)
    V->>A: The person's claims
    Note over A,V: Later: /oauth2/token with the refresh_token rotates it.
```

- The **access token** is a signed JWT for an API (its `aud`), carrying the
  granted scopes and, where asked for, the person's roles.
- The **ID token** says who signed in and how (`amr`, `auth_time`).
- A **refresh token** is single-use: each refresh returns a new one, and a
  reused one revokes its family.
- Machines use `client_credentials` with `private_key_jwt`; TVs and command
  lines use the device grant.

## Quick start

Needs Go 1.27.5+, PostgreSQL 14+, [Bun](https://bun.sh), Node.js 24+ and,
optionally, Redis 6.2+.

```sh
make setup   # .env.local with MODE=dev and a secret key; the database; dependencies
make dev     # the API and the apps, with hot reload; sign-in codes are 000000
```

| Open                  | What                                    |
| --------------------- | --------------------------------------- |
| http://localhost:5174 | The admin panel: create the first admin |
| http://localhost:5173 | The sign-in pages (the issuer)          |
| http://localhost:5176 | Each person's own account               |
| http://localhost:5175 | The API documentation                   |

On a server, `docker-compose.yml` runs the API and the three apps on a network
of their own, with `.env.prod`, beside your own Postgres, Redis and nginx (`DEPLOY.md`). `make` lists every target.

## Docs and endpoints

| Where                               | What                                                                                |
| ----------------------------------- | ----------------------------------------------------------------------------------- |
| `/.well-known/openid-configuration` | Discovery: every endpoint and what it supports                                      |
| `/.well-known/jwks.json`            | The public signing keys                                                             |
| `web/docs` (`make dev`, :5175)      | Tokens, sessions, registration, roles, mobile apps and every endpoint, in en and ru |
| `docs/clients.md`                   | Integrating each kind of application                                                |
| `docs/threat-model.md`              | What is protected, and how                                                          |
| `docs/adr/`                         | Why things are the way they are                                                     |
| `DEPLOY.md`                         | A server, from DNS to backups                                                       |

The provider's endpoints, on the id origin:

| Endpoint                       | Does                                       |
| ------------------------------ | ------------------------------------------ |
| `/oauth2/authorize`            | Starts a sign-in                           |
| `/oauth2/par`                  | Pushes an authorization request (RFC 9126) |
| `/oauth2/token`                | Issues and refreshes tokens                |
| `/oauth2/device_authorization` | Starts a device sign-in (RFC 8628)         |
| `/oauth2/userinfo`             | The signed-in person's claims              |
| `/oauth2/introspect`           | Whether a token is active (RFC 7662)       |
| `/oauth2/revoke`               | Revokes a token (RFC 7009)                 |
| `/oauth2/register`             | Registers a client (RFC 7591)              |
| `/oauth2/logout`               | Signs out (RP-initiated logout)            |

Errors from the account and admin APIs are problem details (RFC 9457); the
OAuth endpoints answer with RFC 6749's `error`.

## Configuration

Settings are environment variables, read from `.env.local` on this machine
(`make dev`, the scripts) and from `.env.prod` in Docker and on the server;
`.env.example` lists each one with its default. `MODE` is the mode: `MODE=dev` on this
machine (`make setup` writes it), where every emailed and phone sign-in
code is `000000` and none is sent (a phone code still only by a channel
switched on under Phone); `MODE=prod` on the server, the default
when unset, in Docker too. `dev` is refused unless every address is on
this machine. The essentials:

| Variable             | Purpose                                                          |
| -------------------- | ---------------------------------------------------------------- |
| `ID_SECRET_KEY`      | Seals keys and secrets at rest. **Back it up.**                  |
| `ID_DB_DSN`          | PostgreSQL                                                       |
| `ID_ISSUER`          | The id app's public URL, the issuer                              |
| `ID_ADMIN_URL`       | The admin panel's public URL                                     |
| `ID_REDIS_HOST`      | Redis; empty runs without (`ID_REDIS_TLS` for managed ones)      |
| `ID_METRICS_ADDR`    | Prometheus's `/metrics`, on a listener of its own; empty is off  |
| `ID_TRUSTED_PROXIES` | The apps' servers, the only callers trusted to say who calls     |
| `ID_PASSKEY_RP_ID`   | The domain passkeys belong to; set it once, before the first one |
| `ID_ORGANIZATION_*`  | Your company: name, support contacts, terms, privacy, time zone  |
| `ID_SMTP_*`          | The mail server, and the sender address                          |
| `ID_TELEGRAM_*`      | Telegram Gateway, for sign-in codes sent to phones               |
| `ID_WHATSAPP_*`      | The WhatsApp Cloud API, likewise                                 |

Your company's details, mail server and phone channels are applied at every
start until an administrator saves them in the admin panel (Settings, Mail,
Phone); from then on the admin panel's values stand. People only ever see your
company's name: the project has none of its own to show.

## Development

| Command                 | Does                                               |
| ----------------------- | -------------------------------------------------- |
| `make dev`              | Everything, with hot reload; logs in `.logs/`      |
| `make check`            | Lint, type-check and unit tests, Go and the apps   |
| `make test-integration` | The live tests against Postgres (and Redis if set) |
| `make fmt`              | Formats everything                                 |
| `make migrate-new`      | A new migration (`name=add_x`)                     |
| `make db-reset`         | A fresh local database (asks first)                |

```
cmd/id/            the binary: serve, migrate, admin create, keys reseal
internal/
  model/           the concepts and their rules
  store/           every query; database, cache, mail, signing, outbound
  authreq/         the authorization request every part shares
  signin/          the sign-in use cases
  oauth/           the token protocol
  oidc/            OpenID Connect on top of it
  federation/      social and enterprise sign-in
  admin/           the panel's use cases
  crypto/          jose, totp, recovery; brand and config sit beside them
  http/            the three sites' route tables (auth.go, my.go, admin.go) and
                   their handlers: auth/ sign-in, my/ profile and settings,
                   admin/ management
  app/             builds and runs it all
i18n/              the text that ships: sign-in pages in en, ru, ky; the admin API in en
web/auth, web/my, web/admin  the apps
web/docs           the API documentation, prerendered (en, ru)
tests/integration/   the whole server over HTTP
```

## Third-party assets

- **Fonts:** every app uses Google Sans for text (Regular, Medium, SemiBold
  and Regular italic, in Latin and Cyrillic, Kyrgyz included) and Google
  Sans Code for code (Regular and SemiBold, Latin), from @fontsource 5.3
  under the SIL Open Font License 1.1 (`OFL.txt` beside them). Type is set
  by roles (`--font-heading-xl` 24/32 to `--font-heading-xs` 12/16,
  semibold; `--font-body` 14/20 and `--font-body-sm` 12/16, regular), a
  step larger on the sign-in pages (15/22 text, 30/36 titles).
- **Design system (admin):** the Atlassian Design System's tokens from
  `@atlaskit/tokens` 20.15.0 and its components' specs, Apache License 2.0
  (`ads.css` and `ADS-LICENSE` in `web/admin/src/lib/styles`; `web/docs`
  uses the same tokens). Tokens and specs only: no Atlassian logos,
  fonts or code.
- **Design system (sign-in pages):** AVTOTET's own, in `web/auth/src/lib/styles` (and `web/my`'s copy)
  (`palette.css`, `themes.css`, `components.css`).
- **Icons:** [Remix Icon](https://remixicon.com) 4.8.0, Apache License 2.0;
  provider marks remain their owners' trademarks.
- **Logo:** the Avtotet wordmark (`app-logo.svg`) in each app's
  `src/lib/assets`, drawn by its `BrandLogo` component in the text colour.
  The browser's icon (`favicon.svg`) is SvelteKit's default, the same
  in each app. The API's and the panel's default organisation logo is a
  placeholder "V".
