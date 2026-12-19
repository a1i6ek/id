# 0031 The account app is a client of the issuer

- **Status:** Accepted (2026-12-19)

## Context

The account pages were on the issuer's origin and read the person's session
cookie, and the account API took that cookie or a token for the Account API.
On its own origin (0030) the account app cannot read the issuer's cookie,
and should not: a cookie for two hosts is a cookie for every host between.

## Decision

- **The `my` application.** The server makes a built-in confidential `web`
  application, `my`, at every start: redirect `ID_MY_URL/auth/callback`,
  post-logout `ID_MY_URL/`, `client_secret_basic` with `ID_MY_CLIENT_SECRET`,
  allowed every scope of the My API, never asked for consent, and never
  deleted (`Application.IsBuiltIn`, as admin-cli).
- **The My API.** The Account API becomes the My API: `urn:<slug>:my-api`,
  system `my`, scopes `my.read` and `my.write` (changelog 2 renames the
  rows). It is served under `/api/v1/my` on its own listener, and takes only
  a bearer token: no cookie is read there.
- **The my client's tokens act as the browser.** `oauth.Service.MyCaller`
  holds a token from `my` to the live session its `sid` names; ended,
  someone else's or missing, the token is refused (`my_token_refused`).
  Such a token is the person in their browser (`Session.InBrowser`), so it
  may change two-step settings and the address. Another application's token
  for the My API is the person through that application only, and those
  answer it `browser_session_required`.
- **A server-side client.** `web/my` signs in with the authorization code and
  PKCE, redeems the code on its server, and keeps the access, refresh and ID
  tokens in a `__Host-` cookie sealed with AES-256-GCM (`MY_SESSION_KEY`),
  bound to the cookie's name. Its server renews the access token before it
  ends, retries once with a renewed token when the API refuses one, and
  signs in again when the grant is over; while the issuer's session lives
  that comes straight back. It passes `/api/v1/my` on with the token, holds
  every change to its own origin and to JSON, and reads only the sign-in
  pages' public settings at the auth API, with nothing of the session.
  Signing out revokes the refresh token and ends the issuer's session at
  `/oauth2/logout` with the ID token.

## Alternatives rejected

- **A cookie for the parent domain.** Readable by every sibling host, and
  `__Host-` forbids it.
- **Tokens in the browser.** An injected script could read them; the cookie
  is HttpOnly and the token never leaves the app's server.
- **The my API taking the issuer's cookie through a proxy.** The account app
  would hold the issuer's session itself, and the issuer's CSRF origin would
  have to trust a second site.

## Consequences

- Ending a session, blocking someone or changing a password ends the account
  app's access at once: the session is read on every call, never cached.
- An application that used the Account API asks for `urn:<slug>:my-api` and
  `my.*`, and calls `/api/v1/my` through its own server.
- Deployments set `ID_MY_URL` (unless the issuer is loopback),
  `ID_MY_CLIENT_SECRET` and `MY_SESSION_KEY`.
