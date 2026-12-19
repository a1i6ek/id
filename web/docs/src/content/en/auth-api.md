---
title: Auth API
description: Every endpoint of the auth API — the sign-in pages' steps, by the person's session cookie at the issuer.
section: reference
order: 2
icon: ri-login-box-line
---

On the issuer, under `https://auth.example.com/api/v1/auth`: what the sign-in pages call, with the person's session cookie there. JSON in and out; failures are [problem details](/en/conventions#problem-details). A change carrying an `Origin` must come from the sign-in pages' own. No token is taken here: the signed-in person's own account is the [My API](/en/my-api).

## The organisation and the sign-in page

Read by the sign-in pages before anyone is signed in.

| Endpoint                                   | What                                                                                         |
| ------------------------------------------ | -------------------------------------------------------------------------------------------- |
| `GET /api/v1/auth/organization`            | The organisation's name, support contacts, terms and privacy links                           |
| `GET /api/v1/auth/organization/logo`       | Its logo (PNG or JPEG), or `404 organization_logo_not_found`                                 |
| `GET /api/v1/auth/languages`               | The languages the pages are offered in, and the default                                      |
| `GET /api/v1/auth/languages/:code`         | One language's text for the pages                                                            |
| `GET /api/v1/auth/login-options`           | What the sign-in asks for, under the application's flow (`?request=<handle>`) or the default |
| `GET /api/v1/auth/requests/:handle`        | A sign-in under way: its application, `login_hint` and when it expires                       |
| `GET /api/v1/auth/applications/:client_id` | An application's public face: name, logo, links                                              |
| `GET /api/v1/auth/social-providers`        | The social providers offered                                                                 |
| `GET /api/v1/auth/sso`                     | The enterprise sign-in buttons offered                                                       |
| `POST /api/v1/auth/sso/discover`           | `{"email"}`: the identity provider for the address's domain, or `404 no_sso_connection`      |

## Signing in

Each takes the sign-in's handle as `request` (or `handle`), sets the session cookie when done, and answers [what to do next](/en/sessions#what-a-sign-in-answers).

| Endpoint                                 | Body                                                                      | What                                                                                |
| ---------------------------------------- | ------------------------------------------------------------------------- | ----------------------------------------------------------------------------------- |
| `POST /api/v1/auth/login/start`          | `identifier`, `channel`, `request`                                        | Sends a code to the number or address typed in one field ([below](#one-field))      |
| `POST /api/v1/auth/login/code`           | `handle`, `code`, `accept_terms`                                          | Proves it: signs in, or makes the account                                           |
| `POST /api/v1/auth/login/code/resend`    | `handle`                                                                  | Another code, after the resend wait                                                 |
| `POST /api/v1/auth/login`                | `email`, `password`, `request`                                            | Signs in with a password                                                            |
| `POST /api/v1/auth/login/phone/code`     | `handle`, `code`, `accept_terms`                                          | Proves the number                                                                   |
| `POST /api/v1/auth/login/phone/resend`   | `handle`, `channel`                                                       | Another code, by the same channel or the other                                      |
| `POST /api/v1/auth/login/passkey`        | `request`                                                                 | WebAuthn options for a passkey sign-in, and a handle                                |
| `POST /api/v1/auth/login/passkey/finish` | `handle`, `response`                                                      | The browser's answer                                                                |
| `POST /api/v1/auth/register`             | `email`, `password`, `first_name`, `last_name`, `accept_terms`, `request` | Makes an account with a password ([Registration](/en/registration#with-a-password)) |

### One field {#one-field}

`POST /api/v1/auth/login/start` takes what the person typed in one field, a phone number or an email address, and reads it: anything with an `@` is an address, anything else a number in international form (spaces, dashes and brackets allowed). An address is sent a code by email; a number by `channel` (`telegram` or `whatsapp`, of those set up; the first set up when it is left out). Only numbers from the countries the panel allows are sent a code.

```bash
curl -s https://auth.example.com/api/v1/auth/login/start \
  -H 'Content-Type: application/json' -c cookies.txt \
  -d '{"identifier": "+996 555 123 456", "channel": "telegram", "request": "'"$HANDLE"'"}'
```

```json
{
	"kind": "phone",
	"phone": {
		"handle": "c0de…",
		"phone": "+996 *** *** 456",
		"channel": "telegram",
		"channels": ["telegram", "whatsapp"],
		"attempts_left": 5,
		"expires_at": "2026-12-10T10:15:00Z",
		"resend_after": 60
	}
}
```

An address answers `{"kind": "email", "code": {…}}` instead. The answer is the same whether or not there is an account; one that cannot be read either way is `400 identifier_invalid`. The code is then proved with `…/login/code` (an address) or `…/login/phone/code` (a number).

### The second factor

For a sign-in answered `{"second_factor": true}`; the short-lived cookie set with it names the sign-in.

| Endpoint                                                      | What                                                                   |
| ------------------------------------------------------------- | ---------------------------------------------------------------------- |
| `GET /api/v1/auth/login/second-factor`                        | What may be used (`methods`), and whether one must be set up (`enrol`) |
| `POST /api/v1/auth/login/second-factor`                       | `{"code"}` (authenticator or recovery code) or `{"passkey"}`           |
| `POST /api/v1/auth/login/second-factor/authenticator`         | Begins setting up an authenticator app: its secret and QR URI          |
| `POST /api/v1/auth/login/second-factor/authenticator/confirm` | `{"code"}` from the app: set up, and signed in                         |
| `POST /api/v1/auth/login/second-factor/passkeys`              | Begins making a passkey                                                |
| `POST /api/v1/auth/login/second-factor/passkeys/finish`       | `{"label", "response"}`: made, and signed in                           |
| `POST /api/v1/auth/login/second-factor/leave`                 | Goes on without one, where the flow makes it optional                  |

### Passwords and addresses

| Endpoint                            | Body                                                                         | What                                              |
| ----------------------------------- | ---------------------------------------------------------------------------- | ------------------------------------------------- |
| `POST /api/v1/auth/forgot-password` | `email`, `request`, `language`                                               | Mails a reset link; answers alike for any address |
| `GET /api/v1/auth/reset-password`   | `?token=`                                                                    | Whether a reset link is still good                |
| `POST /api/v1/auth/reset-password`  | `token`, `password`                                                          | Sets the password; ends every session and token   |
| `POST /api/v1/auth/verify-email`    | `token`, `password` when the link asks                                       | Proves an address from its emailed link           |
| `POST /api/v1/auth/logout`          | `client_id`, `post_logout_redirect_uri`, `state`, `ui_locales`, all optional | Signs the browser out; answers where to go        |

## Signed in here

Need the session cookie.

| Endpoint              | What                                                                                     |
| --------------------- | ---------------------------------------------------------------------------------------- |
| `GET /api/v1/auth/me` | Who the pages greet: `id`, `username`, names, `email`, `phone`; else `401 not_signed_in` |

### Steps of a sign-in

Pages the provider sends the browser to while it signs someone in to an application.

| Endpoint                       | What                                                                         |
| ------------------------------ | ---------------------------------------------------------------------------- |
| `GET /api/v1/auth/consent`     | What the application asks for (`?request=`), for the consent page            |
| `POST /api/v1/auth/consent`    | `{"request", "yes"}`: the person allows (`true`) or denies                   |
| `POST /api/v1/auth/agreements` | `{"accept_terms": true}`: the person accepts the organisation's terms        |
| `GET /api/v1/auth/device`      | A device sign-in, by the `user_code` the person typed                        |
| `POST /api/v1/auth/device`     | `{"user_code", "yes"}`: the person allows or denies the device               |
| `POST /api/v1/auth/step-up`    | `{"user_code"}`: the device asks for a stronger sign-in than the session has |
