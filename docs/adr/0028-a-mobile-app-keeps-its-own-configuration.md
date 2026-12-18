# 0028 A mobile app keeps its own configuration

- **Status:** Accepted (2026-12-18)

## Context

The panel exported a native application's `config.json`
(`GET /api/v1/admin/applications/:id/mobile-config`): its builds, redirect,
scopes and the providers its flow offered, with each provider's client ID.
A provider's own app settings (Telegram's App Link, Google's iOS client)
were the app's to add. So a mobile app's settings lived in two places, and
the panel, otherwise about the server and the web, grew a mobile tab and a
download that had to be repeated with every change.

Apps that sign people in on screens of their own, Google's and Telegram's
among them, keep their client settings in their own project: the issuer,
the client ID, the redirect and the providers' SDK settings are public,
change rarely, and ship with the build.

## Decision

**A mobile app keeps its own configuration.** The export, its route and
its problems go. The panel shows a mobile app what the server itself must
know, beside the rest of its sign-in: the native sign-in switch, app
attestation and its keys (sealed, never in an app), and the builds
(**Sign-in** → **App builds**), which `assetlinks.json` and
`apple-app-site-association` publish for passkeys and app attestation
checks. There is no separate mobile tab.

**What a sign-in offers stays the server's.** `POST /api/v1/native/start`
answers the flow's steps and its providers at each sign-in, and every
step, session and token goes through the server's endpoints, so the panel
still decides and a change needs no release.

**The server keeps only what it checks a provider's token against**: the
provider's web client and its app client IDs (`native_client_ids`, on the
provider: Google's iOS and Android clients, Apple's bundle IDs), as other
identity services keep them.

## Consequences

- An app's issuer, client ID, redirect, scopes and provider SDK settings
  are set in its project (the Flutter example's `config/auth.json`).
- A provider's SDK signs in from the app only once its client IDs are on
  the provider; until then that provider signs in through the browser.
