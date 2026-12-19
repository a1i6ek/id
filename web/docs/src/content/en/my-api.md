---
title: My API
description: The signed-in person's own account — profile, sessions, connected applications and two-step verification — by a bearer token, on its own listener.
section: reference
order: 3
icon: ri-account-circle-line
---

Under `/api/v1/my`, on a listener of its own (`ID_MY_ADDR`), which only an app's server reaches: the account app at `https://my.example.com` passes it on. It takes **only a bearer token** for the My API (`urn:id:my-api`); no cookie is read. JSON in and out; failures are [problem details](/en/conventions#problem-details).

## The account app

The account app (`web/my`) is the built-in application `my`: it signs in at the issuer like any web application, with a code and PKCE, and keeps the tokens on its own server, in a sealed cookie the browser cannot read. Its tokens act as the person in their browser, so they are held to the session that signed in: once that session ends — signed out, blocked, a password changed — they stop working at once, and the app signs in again, which comes straight back while the issuer's session lives. The application is made, given its redirect URI (`ID_MY_URL` + `/auth/callback`) and its secret (`ID_MY_CLIENT_SECRET`), and allowed the My API at every start; it cannot be deleted.

## With a token

Another app can show and change the signed-in person's own account too:

1. Allow the application the **My API** (`urn:id:my-api`) with `my.read`, and `my.write` if it changes things.
2. Ask for `resource=urn:id:my-api` and those scopes when signing in.
3. Call the endpoints below with `Authorization: Bearer <token>`, through your server.

```bash
curl -s http://127.0.0.1:8081/api/v1/my/me -H "Authorization: Bearer $MY_TOKEN"
```

A `GET` needs `my.read` or `my.write`; anything else needs `my.write`, or answers `403 my_scope_missing`. A token that is missing, expired, revoked or for another API answers `401 my_token_refused`. Access is checked again on every call, so taking the scope away applies at once. Endpoints marked _browser_ are the account app's only: another application's token gets `403 browser_session_required`.

## Endpoints

| Endpoint                                              | Scope   | What                                                                                                      |
| ----------------------------------------------------- | ------- | --------------------------------------------------------------------------------------------------------- |
| `GET /api/v1/my/me`                                   | read    | The profile: `id`, `email`, `username`, `phone`, names, verification, dates                               |
| `PATCH /api/v1/my/me`                                 | write   | `{"first_name", "last_name"}`                                                                             |
| `DELETE /api/v1/my/me`                                | write   | Deletes the account, given `{"current_password"}`                                                         |
| `POST /api/v1/my/password`                            | write   | `{"current_password", "new_password"}`; ends every session and token, this one too                        |
| `POST /api/v1/my/email`                               | browser | `{"email", "current_password"}`: begins moving the account to another address, with a link to the new one |
| `GET /api/v1/my/sessions`                             | read    | Where the person is signed in                                                                             |
| `DELETE /api/v1/my/sessions/:id`                      | write   | Ends one                                                                                                  |
| `GET /api/v1/my/connected-applications`               | read    | Applications holding a refresh token for the person                                                       |
| `DELETE /api/v1/my/connected-applications/:client_id` | write   | Disconnects one: its tokens are revoked                                                                   |

### Two-step verification

All _browser_: only the account app changes how its person signs in.

| Endpoint                                         | What                                                         |
| ------------------------------------------------ | ------------------------------------------------------------ |
| `GET /api/v1/my/two-step`                        | The person's factors and how many recovery codes are left    |
| `POST /api/v1/my/two-step/authenticator`         | Begins adding an authenticator app                           |
| `POST /api/v1/my/two-step/authenticator/confirm` | `{"code"}`: added; recovery codes come with the first factor |
| `POST /api/v1/my/two-step/passkeys`              | Begins adding a passkey                                      |
| `POST /api/v1/my/two-step/passkeys/finish`       | `{"label", "response"}`: added                               |
| `DELETE /api/v1/my/two-step/factors/:id`         | Removes a factor                                             |
| `POST /api/v1/my/two-step/recovery-codes`        | New recovery codes; the old ones stop working                |

Every new factor is mailed to the account.
