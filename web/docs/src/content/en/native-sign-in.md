---
title: Native sign-in
description: How your own mobile or desktop app signs people in from its own screens — password, emailed and phone codes, social providers, two-step verification — and gets tokens, under a login flow managed in the admin panel.
section: auth
order: 5
icon: ri-smartphone-line
---

An application usually sends people to the sign-in page in a browser and gets a code back at its redirect URI ([Tokens](/en/tokens)). **Native sign-in** is for your organisation's own app that draws its own screens instead — sign in, sign up, forgotten password, codes, "Continue with Google" — and only talks to this server. It is the same sign-in underneath:

- The app **starts an authorization request** as `/oauth2/authorize` would take it, with PKCE.
- It **drives the sign-in over JSON**: each call names the sign-in by a handle, with no cookie.
- It **is handed the authorization code** in the answer instead of a redirect, and exchanges it at `POST /oauth2/token` with its verifier, as any other app does. Refresh tokens, `offline_access`, roles and lifetimes are the application's, unchanged.

> [!WARNING]
> Only turn this on for an app your organisation publishes. Whoever draws the screen sees the password typed into it, so a third party's app signs in through the browser, where the person sees your sign-in page.

> [!TIP]
> Building an iOS or Android app? [Mobile apps](/en/mobile-apps) walks through the whole integration, both ways in, with Swift and Kotlin.

## Turning it on

In the admin panel, open the application (a **native** or **desktop** one) → **Settings** → **Advanced**:

1. **Native sign-in** → turn on **Sign in from the app's own screens** (`native_sign_in` on `PATCH /api/v1/admin/applications/:id`).
2. **Sign-in page** → choose its **Login flow**. The flow decides everything the app may offer: which ways in (password, emailed code, phone, social), registration, password reset, two-step verification, agreements and consent. The section under the switch lists what the chosen flow allows.

To change what the app offers, change its flow — or the flow itself on **Login flows**. The app reads the flow each time a sign-in starts, so a change reaches it without a new release. Turning native sign-in off stops sign-ins already under way.

## Starting

```bash
curl -s https://id.example.com/api/v1/native/start \
  -H 'Content-Type: application/json' \
  -d '{
    "client_id": "…",
    "redirect_uri": "com.example.shop:/callback",
    "scope": "openid profile email offline_access",
    "state": "…",
    "nonce": "…",
    "code_challenge": "…",
    "code_challenge_method": "S256"
  }'
```

`POST /api/v1/native/start` checks the request as the authorization endpoint does — a registered redirect URI, PKCE with S256, scopes, `resource` — and answers `201`:

```json
{
	"request": "Qm9hcmRpbmcgcGFzcyBmb3IgdGhlIG5hdGl2ZSBzaWduLWlu",
	"expires_at": "2026-12-13T12:30:00Z",
	"application": { "name": "Shop", "logo_url": "", "allow_registration": true },
	"login": {
		"steps": ["identifier", "email_code", "password", "social"],
		"allow_sign_in": true,
		"allow_registration": true,
		"allow_password_reset": true,
		"phone_channels": [],
		"phone_countries": [],
		"phone_default_country": ""
	},
	"providers": [
		{
			"slug": "google",
			"name": "Google",
			"kind": "google",
			"app_tokens": true,
			"browser_url": "https://id.example.com/oauth2/social/google/start?request=…"
		}
	],
	"app_nonce": "5f1c…"
}
```

Draw the screens from `login`: offer only the steps listed, "Create an account" only when both `login.allow_registration` and `application.allow_registration` are true, "Forgot password?" only with `allow_password_reset`. `request` names this sign-in in every later call; keep it in memory only. It lasts 30 minutes. A problem with the request is an OAuth error, as the token endpoint gives one: `unauthorized_client` for an application without native sign-in, `invalid_request` for a bad redirect URI or missing PKCE, `attestation_failed` when the application requires app attestation and the start did not prove it (below).

## Proving it is your app {#app-attestation}

The client ID of a mobile app is public: anyone can read it out of the app and call this API from a script, for example to try leaked passwords. **App attestation** has Apple or Google vouch for each start: it comes from your app, as you published it, on a real device. The server checks their signatures itself, with no call to Apple or Google.

| Platform | What vouches                      | What is checked                                                                                                                                                                                                    |
| -------- | --------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| iOS      | App Attest (`DCAppAttestService`) | A key made in the Secure Enclave, certified by Apple for one of the app's **iOS app IDs**; then each assertion signed with it, its counter rising                                                                  |
| Android  | Play Integrity (classic request)  | The token decrypted and verified with the keys from the Play Console; the nonce, the time, a listed **package** signed with a listed **certificate**, recognised by Play, on a device meeting the verdict required |

Set it under **Settings** → **Advanced** → **Native sign-in** (a **native** application):

- **App attestation** (`app_attestation`): `off`; `monitor`, which checks what comes and counts it in the `native_attestations_total` metric but refuses nothing; or `required`, which refuses a start that does not prove itself. Turn on `monitor` first, release builds that attest, and require it once the counts show they are the ones in use.
- **Accept development builds** (`attestation_allows_development`): App Attest's development environment, and Android builds Play does not know. Off for a released app.
- The **iOS app IDs** and **Android apps** under Redirects (`ios_app_ids`, `android_apps`) are what is checked against.
- From the Play Console, **App integrity** → **Manage response encryption**: the **decryption key** (`play_integrity_decryption_key`, kept encrypted and never shown again) and the **verification key** (`play_integrity_verification_key`). The least **device verdict** (`play_integrity_device_verdict`): `basic`, `device` (the default) or `strong`.

Each start takes a new challenge. Ask for one with the app's client ID:

```bash
curl -s https://id.example.com/api/v1/native/challenge \
  -H 'Content-Type: application/json' \
  -d '{ "client_id": "…" }'
```

`POST /api/v1/native/challenge` answers `201` with a challenge that lasts 5 minutes and is spent by the first start that sends it, whether it passes or not. With attestation off it says so and gives none:

```json
{ "challenge": "a3Bz…", "expires_at": "2026-12-13T12:05:00Z", "attestation": "required" }
```

Then send what Apple or Google gave, in `attestation` on `POST /api/v1/native/start`:

```json
{
	"client_id": "…",
	"redirect_uri": "com.example.shop:/callback",
	"code_challenge": "…",
	"code_challenge_method": "S256",
	"attestation": {
		"challenge": "a3Bz…",
		"apple_key_id": "…",
		"apple_assertion": "…"
	}
}
```

- **iOS, the first time on a device:** make a key (`generateKey`), attest it over the SHA-256 of the challenge (`attestKey`), and send `apple_key_id` with `apple_attestation`, both base64. Keep the key ID; a key is attested once.
- **iOS, every time after:** sign the SHA-256 of a new challenge with the key (`generateAssertion`) and send `apple_key_id` with `apple_assertion`. If the key is refused (the app was reinstalled, or the server forgot it after a year unused), make and attest a new one.
- **Android:** request a token with the challenge as its nonce (`IntegrityManager.requestIntegrityToken`, a classic request) and send it as `play_integrity_token`. Standard requests are not taken: only Google can decrypt their tokens.

Attestation covers the start: every later call names the sign-in by the handle that start gave.

## Where a sign-in stands

Every call that may finish the sign-in answers `200` with a `status`:

| `status`                   | What the app does                                                                                  |
| -------------------------- | -------------------------------------------------------------------------------------------------- |
| `authorized`               | Exchange `code` at `POST /oauth2/token`; check `state` and `iss` first                             |
| `second_factor`            | Ask for a second factor, naming the sign-in by `second_factor` ([below](#two-step-verification))   |
| `agreements`               | Show `agreements.terms_url` and `agreements.privacy_url`, then [answer](#agreements-and-consent)   |
| `consent`                  | Show `consent.scopes`, then [answer](#agreements-and-consent)                                      |
| `refused`                  | Stop: `error` and `error_description` are what a redirect would have carried (`access_denied`)     |
| `password_change_required` | Set a new password with `reset_token` at `POST /api/v1/account/reset-password`, then sign in again |

```json
{ "status": "authorized", "code": "…", "state": "…", "iss": "https://id.example.com" }
```

A refusal before that — a wrong password, a code that expired — is a problem, as on the sign-in page ([Conventions](/en/conventions)): `invalid_credentials`, `code_invalid`, `password_not_offered` for a way in the flow does not offer, and `native_sign_in_off` once the application may no longer sign in natively.

## Ways in

| Way in             | Calls                                                                                                             |
| ------------------ | ----------------------------------------------------------------------------------------------------------------- |
| Password           | `POST /api/v1/native/password` with `request`, `email`, `password`                                                |
| Create an account  | `POST /api/v1/native/register` with `request`, `email`, `password`, `first_name`, `last_name`, `accept_terms`     |
| Forgotten password | `POST /api/v1/native/forgot-password` with `request`, `email`, `language`                                         |
| Emailed code       | `POST /api/v1/native/email` with `request`, `email`; then `POST /api/v1/native/email/code`                        |
|                    | Another code: `POST /api/v1/native/email/resend` with `handle`                                                    |
| Phone code         | `POST /api/v1/native/phone` with `request`, `phone`, `channel`; then `POST /api/v1/native/phone/code`             |
|                    | Another code: `POST /api/v1/native/phone/resend` with `handle`, `channel`                                         |
| Passkey            | `POST /api/v1/native/passkey` with `request`; then `POST /api/v1/native/passkey/finish` with `handle`, `response` |
| A provider's SDK   | `POST /api/v1/native/social/:slug` with `request`, `id_token` ([below](#social-providers))                        |

The code calls take the `handle` their start answered, the `code` typed, and `accept_terms` for an account the code makes. They answer, and are throttled, exactly as the sign-in page's: a code goes to any address or number, whether or not it has an account, and the account is looked up only once the code is proved.

```bash
curl -s https://id.example.com/api/v1/native/password \
  -H 'Content-Type: application/json' \
  -d '{"request": "…", "email": "ada@example.com", "password": "…"}'
```

The forgotten-password call emails a link to the reset page. To finish the reset in the app instead, have the app open that link (a universal link or app link to `/reset-password`) and call `GET /api/v1/account/reset-password` with `token` in the query to check it and `POST /api/v1/account/reset-password` with `token` and `password` to set it; then sign in again.

## Social providers

Two ways, for each provider listed in `providers`:

**In the system browser**, for any provider. Open `browser_url` in `ASWebAuthenticationSession` (iOS) or a Custom Tab (Android). The person signs in at the provider; the browser comes back to the app's redirect URI with `code`, `state` and `iss`, and the app exchanges the code as above. A second factor, agreements or consent are asked in that browser along the way.

**With the provider's own SDK**, where `app_tokens` is true (Google, Apple, Telegram). Pass `app_nonce` to the SDK as its nonce, then hand the ID token it gives over:

```bash
curl -s https://id.example.com/api/v1/native/social/google \
  -H 'Content-Type: application/json' \
  -d '{"request": "…", "id_token": "eyJ…"}'
```

The token is checked against the provider's published keys, its issuer, the nonce, and the client IDs the provider has in the panel: its web client ID and its **App client IDs** — the iOS and Android client IDs at Google, the bundle ID at Apple. Apple gives the name to the app only, the first time; send it as `first_name` and `last_name`, used only when the token has none. Linking and registration follow the provider's settings, as in the browser.

## Two-step verification

A `second_factor` status carries a handle. `POST /api/v1/native/second-factor/options` with `second_factor` says what the person may use (`methods`, and a passkey request when they have one). Answer it with `POST /api/v1/native/second-factor` and `second_factor` with a `code` (from the authenticator, or a recovery code) or a `passkey` response.

When the flow requires a second factor the person does not have, `options` says `enrol`: set an authenticator up with `POST /api/v1/native/second-factor/authenticator` (it answers the secret and its `otpauth://` URI) and `POST /api/v1/native/second-factor/authenticator/confirm` with its first `code`. The answer then carries `recovery_codes`, shown once. `POST /api/v1/native/second-factor/leave` gives up ("Not now"), and answers `refused`.

## Agreements and consent

When the flow has the Agreements or Consent step, the app shows it on its own screen and answers with `POST /api/v1/native/agreements` or `POST /api/v1/native/consent`, with `request` and `yes`. Only a sign-in that got as far as the step can be answered. Saying no answers `refused`; consent given is remembered, as on the consent page.

## Sessions and signing out

Each native sign-in makes a session for the person, without a cookie: it appears under their sessions on the account page and in the panel, and ending it ends the app's tokens. The app keeps its own sign-in with the refresh token; to sign out, revoke it at `POST /oauth2/revoke`.
