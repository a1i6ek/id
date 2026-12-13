---
title: 'Admin API: applications and APIs'
description: Endpoints for applications, their secrets and the APIs they may call, and for APIs, their scopes, introspectors and token-exchange rules.
section: reference
order: 5
icon: ri-apps-line
---

On `https://admin.example.com/api/v1/admin`, with a session cookie or an Admin API token.

## Applications

The application routes need `applications.read` **for some application**; each then checks the one asked for, so an administrator holding it for one application sees and changes that one only.

| Endpoint                                                | Permission                         | What                                                                                                    |
| ------------------------------------------------------- | ---------------------------------- | ------------------------------------------------------------------------------------------------------- |
| `GET /api/v1/admin/applications`                        | `applications.read`                | The applications the caller may see: `search`, `profile`, `enabled`, `limit` (≤ 500), `offset`          |
| `POST /api/v1/admin/applications`                       | `applications.write` (whole panel) | `{"profile", "name", "redirect_uris"}` and anything else to set; `201 {"application", "client_secret"}` |
| `GET /api/v1/admin/applications/:id`                    | `applications.read`                | One application, with all its settings                                                                  |
| `PATCH /api/v1/admin/applications/:id`                  | `applications.write`               | Changes what the body names; the rest is kept                                                           |
| `DELETE /api/v1/admin/applications/:id`                 | `applications.write` (whole panel) | Deletes it and everything it issued                                                                     |
| `POST /api/v1/admin/applications/:id/secret`            | `applications.write`               | A new client secret, shown once; `{"overlap_seconds"}` lets the old one keep working up to a week       |
| `DELETE /api/v1/admin/applications/:id/secret/previous` | `applications.write`               | Stops the old secret now                                                                                |
| `GET /api/v1/admin/applications/:id/apis`               | `applications.read`                | The APIs it may call, and with which scopes                                                             |
| `PUT /api/v1/admin/applications/:id/apis/:api`          | `applications.write`               | `{"scopes": [<scope ids>]}`: allows it an API (a system API: super admin only)                          |
| `DELETE /api/v1/admin/applications/:id/apis/:api`       | `applications.write`               | Takes the API away                                                                                      |
| `POST /api/v1/admin/applications/:id/token-preview`     | `applications.read`                | `{"user_id", "audience", "scope"}`: what a token would carry, and why                                   |
| `GET /api/v1/admin/applications/:id/logs`               | `applications.read`                | Its activity: sign-ins, tokens, changes                                                                 |
| `GET /api/v1/admin/applications/:id/logout-deliveries`  | `applications.read`                | The back-channel logout notices sent to it, and how each went                                           |
| `GET /api/v1/admin/applications/:id/mobile-config`      | `applications.read`                | A mobile app's `config.json` ([below](#mobile-config))                                                  |

### Settings

What `POST` and `PATCH` take, named after RFC 7591. Every field may be left out: a new application takes its profile's defaults, and an update keeps what it has. A setting the profile does not allow is refused.

| Field                                                                                                 | What                                                                                                                                                      |
| ----------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `profile`                                                                                             | `web`, `spa`, `native`, `desktop` or `machine`; on create only                                                                                            |
| `name`, `description`, `logo_url`, `website_url`, `privacy_url`, `terms_url`                          | How people see it on the sign-in pages                                                                                                                    |
| `redirect_uris`, `post_logout_redirect_uris`                                                          | Exact URIs, up to 20 each                                                                                                                                 |
| `allowed_origins`                                                                                     | Origins its browser code may call the provider from                                                                                                       |
| `token_auth_method`                                                                                   | `client_secret_basic`, `client_secret_post`, `private_key_jwt` or `none`, as the profile allows                                                           |
| `jwks`, `jwks_uri`                                                                                    | Its public keys for `private_key_jwt`; giving one clears the other                                                                                        |
| `grant_types`, `scopes`                                                                               | What it may use and ask for                                                                                                                               |
| `access_token_lifetime`, `id_token_lifetime`, `refresh_token_lifetime`, `refresh_token_idle_lifetime` | Seconds; `0` is the default                                                                                                                               |
| `assert_roles`, `require_role_assignment`                                                             | Roles in its tokens; refuse users with none of its roles ([Roles](/en/roles#roles-that-decide-access))                                                    |
| `allow_registration`, `is_enabled`, `login_flow_id`                                                   | Sign-up, on/off, and its login flow (`""` for the default)                                                                                                |
| `backchannel_logout_uri`                                                                              | Where to post logout tokens                                                                                                                               |
| `require_pushed_authorization_requests`                                                               | Refuse a sign-in not pushed through `/oauth2/par`                                                                                                         |
| `native_sign_in`                                                                                      | A native or desktop app signs people in from its own screens ([Native sign-in](/en/native-sign-in))                                                       |
| `app_attestation`                                                                                     | `off`, `monitor` or `required`: whether a native sign-in proves a genuine app on a genuine device ([App attestation](/en/native-sign-in#app-attestation)) |
| `attestation_allows_development`                                                                      | Accept development builds in app attestation                                                                                                              |
| `play_integrity_decryption_key`                                                                       | Written only: the Play Console's decryption key, 32 bytes in base64; `""` removes it. Answers say `has_play_integrity_decryption_key`                     |
| `play_integrity_verification_key`                                                                     | The Play Console's verification key: a P-256 public key, DER in base64                                                                                    |
| `play_integrity_device_verdict`                                                                       | The least Play Integrity device verdict: `basic`, `device` (default) or `strong`                                                                          |
| `ios_app_ids`, `android_apps`                                                                         | A mobile app's builds, for its passkeys and app attestation                                                                                               |
| `id_token_signed_response_alg`                                                                        | `RS256`, `PS256` or `ES256`                                                                                                                               |

### A mobile app's config.json {#mobile-config}

`GET /api/v1/admin/applications/:id/mobile-config` answers the file a mobile app ships to sign in with (format `id-mobile-config`, version 1), as an attachment named `config.json`, never cached. Every value in it is public: it holds no client secret, provider secret, Play Integrity key or mail setting.

```json
{
	"format": "id-mobile-config",
	"version": 1,
	"issuer": "https://id.example.com",
	"application": {
		"client_id": "0b588543bd425ce62930f3b3005e4c38",
		"name": "Shop",
		"redirect_uri": "com.example.shop:/oauth2redirect",
		"scopes": ["openid", "profile", "email", "phone", "offline_access"],
		"native_sign_in": true
	},
	"android": { "package": "com.example.shop", "play_cloud_project_number": "" },
	"ios": { "bundle_id": "com.example.shop", "team_id": "ABCDE12345" },
	"social": [
		{
			"slug": "telegram",
			"kind": "telegram",
			"name": "Telegram",
			"app_client_id": "7491884325"
		}
	]
}
```

- `android_package` and `ios_app_id` in the query pick the build, one of the application's `android_apps` and `ios_app_ids`; left out, the first of each. `ios` is empty when it lists none.
- `application.redirect_uri` is its first redirect URI with a private-use scheme; `scopes` are its allowed scopes.
- `social` is the enabled providers its sign-in offers, the same list `POST /api/v1/native/start` gives, in its order, each with the provider's `client_id` as `app_client_id`. Where a provider's own app sends a build back to (Telegram's App Link, say) is the app's to keep.

| Problem                                   | When                                                  |
| ----------------------------------------- | ----------------------------------------------------- |
| `409 application_not_mobile`              | It is not a mobile app (`native`)                     |
| `409 application_no_private_use_redirect` | No redirect URI uses the app's own scheme             |
| `400 application_build_unknown`           | `android_package` or `ios_app_id` is not one it lists |

## APIs

| Endpoint                                    | Permission                          | What                                                                                                                                 |
| ------------------------------------------- | ----------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| `GET /api/v1/admin/apis`                    | `apis.read` or `applications.write` | The APIs and their scopes                                                                                                            |
| `POST /api/v1/admin/apis`                   | `apis.write`                        | Registers an API (below)                                                                                                             |
| `GET /api/v1/admin/apis/:id`                | `apis.read` or `applications.write` | One API                                                                                                                              |
| `PATCH /api/v1/admin/apis/:id`              | `apis.write`                        | Changes it; `scopes` replaces its scopes                                                                                             |
| `DELETE /api/v1/admin/apis/:id`             | `apis.write`                        | Removes it. The system APIs cannot be removed                                                                                        |
| `GET /api/v1/admin/apis/:id/applications`   | `apis.read` or `applications.write` | The applications allowed it, and their scopes                                                                                        |
| `GET /api/v1/admin/apis/:id/introspectors`  | `apis.read` or `applications.write` | The clients that may introspect its tokens                                                                                           |
| `PUT /api/v1/admin/apis/:id/introspectors`  | `apis.write`                        | `{"application_ids": […]}`: replaces them                                                                                            |
| `GET /api/v1/admin/apis/:id/exchange-rules` | `apis.read` or `applications.write` | Its token-exchange rules                                                                                                             |
| `PUT /api/v1/admin/apis/:id/exchange-rules` | `apis.write`                        | `{"rules": [{"application_id", "subject_application_id", "scopes"}]}`: who may exchange whose tokens for this API, with which scopes |
| `GET /api/v1/admin/apis/:id/logs`           | `apis.read`                         | Tokens issued for it                                                                                                                 |

```bash
curl -s https://admin.example.com/api/v1/admin/apis \
  -H "Authorization: Bearer $ADMIN_TOKEN" -H 'Content-Type: application/json' \
  -d '{
    "name": "Orders",
    "identifier": "https://orders.example.com",
    "signing_algorithm": "RS256",
    "token_lifetime": 3600,
    "allow_offline_access": true,
    "enforce_roles": false,
    "scopes": [
      { "name": "orders:read", "description": "Read orders", "is_default": true },
      { "name": "orders:write", "description": "Place and change orders", "is_default": false }
    ]
  }'
```

| Field                  | What                                                                            |
| ---------------------- | ------------------------------------------------------------------------------- |
| `identifier`           | Its `resource` and every token's `aud`: a URL or URN, unique, not changed later |
| `signing_algorithm`    | `RS256`, `PS256` or `ES256`: asymmetric, so the API never holds a signing key   |
| `token_lifetime`       | Seconds, 60 up to the server's maximum                                          |
| `allow_offline_access` | Whether tokens for it may come with a refresh token                             |
| `enforce_roles`        | Users get its scopes only through roles granting them                           |
| `scopes`               | `name`, `description`, `is_default` (in every token for it, unasked)            |
