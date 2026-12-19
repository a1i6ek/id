---
title: Overview
description: What the server offers, where each API answers, and which one to use for what.
section: start
order: 1
icon: ri-compass-3-line
---

The server is an OAuth 2.0 authorization server and OpenID Connect provider. It signs people in on its own pages, issues tokens to applications, keeps each person's own account, and is managed through an admin panel. Everything it does is reachable over four HTTP APIs.

| API           | Base path                 | Who calls it                                             | Authenticated by                                                       |
| ------------- | ------------------------- | -------------------------------------------------------- | ---------------------------------------------------------------------- |
| The provider  | `/oauth2`, `/.well-known` | Your applications, APIs and services                     | Client credentials, PKCE, bearer tokens (OAuth 2.0)                    |
| The auth API  | `/api/v1/auth`            | The sign-in pages                                        | The person's session cookie at the issuer                              |
| The My API    | `/api/v1/my`              | The account app, or an app acting for a signed-in person | A bearer token for the My API                                          |
| The admin API | `/api/v1/admin`           | The admin panel, or a program managing the server        | An administrator's session cookie, or a bearer token for the Admin API |

## Where each API answers

The Go server listens on three ports, one per API, none of them published: the auth API and the provider on `ID_AUTH_ADDR` (8080), the My API on `ID_MY_ADDR` (8081), the admin API on `ID_ADMIN_ADDR` (8082). A web app stands in front of each, and passes on only its own paths. So every API is called **on an app's address**, never on the server's ports:

| Origin                                                                    | In development          | Serves                                                              |
| ------------------------------------------------------------------------- | ----------------------- | ------------------------------------------------------------------- |
| The sign-in pages (`ID_ISSUER`), for example `https://auth.example.com`   | `http://localhost:5173` | The provider (`/oauth2`, `/.well-known`), the auth API, `/webhooks` |
| The account app (`ID_MY_URL`), for example `https://my.example.com`       | `http://localhost:5176` | The My API (`/api/v1/my`), with the session's token                 |
| The admin panel (`ID_ADMIN_URL`), for example `https://admin.example.com` | `http://localhost:5174` | The admin API (`/api/v1/admin`)                                     |

The sign-in pages' address is the **issuer**: the `iss` of every token, the base of discovery, and the one address an integration needs. Through these pages, `https://auth.example.com` stands for the issuer, `https://my.example.com` for the account app and `https://admin.example.com` for the admin panel.

> [!WARNING]
> Each API answers only on its own port and through its own app: the admin API is not reachable through the sign-in pages, nor the provider through the admin panel. A request to the wrong one answers `404`.

## Start from discovery

Every endpoint of the provider, and what it supports, is listed in the discovery document. Read it rather than hard-coding paths:

```bash
curl -s https://auth.example.com/.well-known/openid-configuration | jq
```

```json
{
	"issuer": "https://auth.example.com",
	"authorization_endpoint": "https://auth.example.com/oauth2/authorize",
	"token_endpoint": "https://auth.example.com/oauth2/token",
	"userinfo_endpoint": "https://auth.example.com/oauth2/userinfo",
	"jwks_uri": "https://auth.example.com/.well-known/jwks.json",
	"code_challenge_methods_supported": ["S256"]
}
```

## Which API for what

| You want to…                                                  | Use                                                                                      |
| ------------------------------------------------------------- | ---------------------------------------------------------------------------------------- |
| Sign people in to your application                            | The provider: the authorization code flow with PKCE ([Tokens](/en/tokens))               |
| Let a backend service call an API as itself                   | The provider: `client_credentials` ([Tokens](/en/tokens))                                |
| Know who is signed in, and how                                | The ID token, or `/oauth2/userinfo`                                                      |
| Check a token at your own API                                 | The JWKS, or introspection ([Checking tokens](/en/validating-tokens))                    |
| Show or change the signed-in person's own account in your app | The My API with a token for it ([My API](/en/my-api#with-a-token))                       |
| Manage users, roles, applications or settings from a program  | The admin API with a token for the Admin API ([Admin API from a program](/en/admin-api)) |
| Create accounts                                               | [Registration](/en/registration)                                                         |
| Give people roles and read them from tokens                   | [Roles and permissions](/en/roles)                                                       |

## Concepts

- **Application (client).** Anything that asks for tokens. Each has a _profile_ — `web`, `spa`, `native`, `desktop` or `machine` — that decides what it may use: its grants, how it proves itself, and its token lifetimes.
- **API (resource server).** Something that accepts tokens, registered with an _identifier_ such as `https://orders.example.com`. A token for it is asked for with `resource=<identifier>`, and its `aud` is exactly that.
- **Scope.** What a token allows. OpenID Connect's (`openid`, `profile`, `email`, `phone`, `offline_access`, `roles`) and each API's own (`orders:read`).
- **Session.** A person signed in on the sign-in pages, kept in a cookie, shared by every application they sign in to (single sign-on). Administrators have their own sessions, apart from people's.
- **Login flow.** What a sign-in asks for: a code to the phone number or address typed in one field, a password, passkeys, social and enterprise providers, a second factor. Each application uses one; the default flow is used where none is set.
- **Role.** A name given to users, global or belonging to one application, carried in tokens when asked for. Administrators have roles of their own, which grant **permissions** in the admin panel.

## Two system APIs

Two APIs are made by the server itself and cannot be deleted:

| API           | Identifier (`resource`) | Scopes                                                                                                   |
| ------------- | ----------------------- | -------------------------------------------------------------------------------------------------------- |
| The Admin API | `urn:id:admin-api`      | One per administrator permission, such as `users.read` ([the list](/en/roles#administrator-permissions)) |
| The My API    | `urn:id:my-api`         | `my.read`, `my.write`                                                                                    |

An application allowed one of them can ask for a token for it and call that API with `Authorization: Bearer`.
