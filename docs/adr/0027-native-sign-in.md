# 0027 Native sign-in: an organisation's own app signs in from its own screens

- **Status:** Accepted (2026-12-13)
- **Date:** 2026-12-13

## Context

An organisation's mobile app wants its own screens for signing in, signing
up, a forgotten password, emailed and phone codes, and "Continue with Google"
or Telegram, and to use this server as its only identity system. Until now an
app could only open the sign-in page in a browser (RFC 8252), where
the organisation's login flow, managed in the panel, decides what is offered.

The usual shortcuts are wrong for this server: the password grant (refused
by RFC 9700 and by `Validate`) skips every step a flow has, and a separate
"mobile login" API would be a second sign-in to keep secure beside the first.

The sign-in itself (`signin`) already takes a sign-in's handle and answers
with a result; only the account handlers turn that into a cookie and a
redirect. The authorization request is a row named by a 256-bit handle.

## Decision

**A first-party native or desktop app may drive the same sign-in over JSON**,
under `/api/v1/native`, when the panel turns on `native_sign_in` for it.
It follows the IETF draft _OAuth 2.0 for First-Party Applications_ in spirit:
the app never gets more than a code bound to its PKCE challenge.

- **Start:** `POST /api/v1/native/start` checks an authorization request
  exactly as `/oauth2/authorize` does (redirect URI, PKCE S256, scopes,
  resource), and refuses an application without `native_sign_in`, which
  only the native and desktop profiles may have. The request is stored with
  `native = true`, and the answer carries the handle and the application's
  flow's public options, so the app draws only what the flow allows.
- **Steps:** password, registration, password reset, emailed and phone
  codes, passkeys and second factors call the same `signin` use cases as the
  sign-in page, with the same throttles and the same answers for accounts
  that exist and ones that do not. Handles travel in the body; no cookie is
  read or written.
- **Finish:** `oauth.finish` is split into `conclude`, which issues the code
  or names the Agreements or Consent step, and the redirect the browser gets.
  A native sign-in is answered `authorized` with the code, `state` and `iss`,
  and the app exchanges the code at the token endpoint with its verifier. A
  session is made for each native sign-in, with no cookie: the person sees and
  ends it on the account page, which ends the app's refresh tokens.
- **Only native requests are answered natively.** A request a browser
  started (its handle is in an address) is refused with `native_sign_in_off`,
  and so is every request once the panel turns native sign-in off. Agreements
  and Consent are answered natively only for a request bound to the session
  that got that far.
- **Social providers:** through the system browser for any provider (the
  existing `/oauth2/social/:slug/start` with the native request's handle,
  ending at the app's redirect URI), or by handing over the ID token of the
  provider's own SDK (`POST /api/v1/native/social/:slug`) for kinds that
  publish their keys and issuer: Google, Apple, Telegram. Such a token is
  checked against those keys, the issuer, a nonce this server derived from
  the handle, and the provider's client IDs, its new `native_client_ids`
  included.

## Alternatives

- **The password grant, or a token endpoint for passwords:** skips codes,
  second factors, agreements and the flow; refused by RFC 9700.
- **Embedded web views of the sign-in page:** no different for phishing,
  and worse for the person.
- **A new API with its own sessions and tokens:** a second sign-in to keep
  as safe as the first; reusing `signin` and the code keeps one.

## Consequences

- **The app sees the password.** Native sign-in is for the organisation's
  own apps: the panel says so, and a third party's app keeps the browser.
  A phishing app can call the same API with a public `client_id`, as it
  could imitate the sign-in page; it gets a code only for the registered
  redirect URI and PKCE challenge it started with, and the same throttles.
- **The invariant "only the person, in their browser" answers Agreements
  and Consent** gains an exception: in a native sign-in the app's own screen
  shows them. It is an exception for an app the organisation trusts with the
  password already.
- **Migration 2** adds `applications.native_sign_in`,
  `authorization_requests.native` and `social_providers.native_client_ids`.
- **App attestation** tells the real app from an imitation or a script
  (below). **Owed:** passkey enrolment while signing in natively.

## App attestation

- **Per start, over a challenge.** `POST /api/v1/native/challenge` gives a
  random challenge (5 minutes, kept hashed); the start sends it with Apple's
  or Google's word on it, and it is taken once, by one conditional UPDATE,
  before anything is checked, so a failed attempt spends it too. The later
  calls are covered by the handle the attested start gave.
- **iOS: App Attest.** A key is attested once: its certificate chains to
  Apple's App Attestation root (shipped with the server), certifies the
  nonce over the challenge, is the key named, for one of `ios_app_ids`,
  counter 0, in the production environment unless development builds are
  accepted. The public key and counter are kept (`app_attest_keys`, a year
  after last use); each later start sends an assertion, whose counter must
  pass the kept one in a conditional UPDATE.
- **Android: Play Integrity, classic requests.** The token is decrypted and
  verified here with the Play Console's response encryption keys (the AES
  key sealed), not by Google's decode API: no service account, no call out,
  and nothing waits on Google. It must carry the challenge as its nonce, be
  recent, name a package of `android_apps` signed with a listed
  certificate, be `PLAY_RECOGNIZED` (or an unknown build, when development
  builds are accepted), and meet `play_integrity_device_verdict`. Standard
  requests are not taken: only Google can decrypt their tokens.
- **Modes.** `off`; `monitor` checks and counts
  (`native_attestations_total` by platform and outcome) but refuses
  nothing, for while builds without attestation are in use; `required`
  answers `attestation_failed`. Desktop apps have no attestation.
- **Not done:** Apple's fraud-metric receipt, and attestation of refresh:
  a refresh token, once issued, is held to its own rules.
- **Migration 3** adds the application's settings, `app_challenges` and
  `app_attest_keys`.
