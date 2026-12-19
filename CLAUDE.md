# CLAUDE.md

An OAuth 2.0 authorization server and OpenID Connect provider in Go, with
three SvelteKit apps people use. `README.md` is the overview for people: keep
it true.

| App         | `make dev`            | `docker-compose.yml` | API it passes on             | What                             |
| ----------- | --------------------- | -------------------- | ---------------------------- | -------------------------------- |
| `web/auth`  | http://localhost:5173 | 127.0.0.1:3000       | auth, `ID_AUTH_ADDR` :8080   | Sign-in pages, at the issuer     |
| `web/my`    | http://localhost:5174 | 127.0.0.1:3002       | my, `ID_MY_ADDR` :8081       | Each person's account (ADR 0031) |
| `web/admin` | http://localhost:5175 | 127.0.0.1:3001       | admin, `ID_ADMIN_ADDR` :8082 | The admin panel                  |

One Go binary serves three listeners, one per API (ADR 0030): the provider,
`/webhooks`, `/api/v1/auth` and `/api/v1/native` on the auth one; `/api/v1/my`
on the my one; `/api/v1/admin` on the admin one. Never publish them. Each app
is a SvelteKit Node server that renders its pages and passes its `API_PATHS`
(`src/lib/server/api.ts`) on to its `API_URL`, so each app is one origin and
the browser never reaches the API. `web/my` is the issuer's client `my`: it
signs in with a code and PKCE, keeps the tokens in a sealed `__Host-` cookie
(`MY_SESSION_KEY`) and adds the access token to what it passes on. Postgres holds everything; Redis is an optional
cache. In production both, and nginx, are the server's own; the containers
share a network of their own, the apps published on loopback and the API
nowhere (`DEPLOY.md`).

## Commands

| What                | Command                                                                       |
| ------------------- | ----------------------------------------------------------------------------- |
| Run, this machine   | `make dev` (hot reload, `.env.local`, logs in `.logs/`)                       |
| Lint and unit tests | `make check` (`lint` + `test`, each also `-go` / `-web`)                      |
| Format              | `make fmt` (`lint` only reports)                                              |
| Live tests          | `make test-integration` (every `TestLive…`, throwaway databases)              |
| Everything, locally | `make ci` (`check`, `test-integration`, `docker-config`, `vuln`, `audit`)     |
| The images, as run  | `make stack-test` (builds and runs the stack on a throwaway database; CI too) |
| Migrations          | `make migrate-new name=x`, `migrate-up`, `migrate-down`, `db-reset`           |
| Production          | `make docker-up` (`docker-compose.yml`, `.env.prod`): `DEPLOY.md`             |

Project commands: `/check`, `/preview` (the apps on spare ports), `/endpoint`,
`/migration`.

## Layout

```
cmd/id/               serve, migrate, admin create, keys reseal; calls internal/app
internal/             layered, each importing only what is left of it
                      (layers_test.go; a new folder goes in its layerOf):
  model/                one file per table, every model in model.All()
  store/                every query; beside it, in the same layer: database/
                        (connection, migrations/), cache/ (Redis), mail/,
                        passkey/ (WebAuthn), phone/ (sends sign-in codes:
                        Telegram Gateway, WhatsApp Cloud API)
  signing/              the token-signing keys
  outbound/             the guarded HTTP client for supplied URLs
  authreq/              the authorization request every part shares (ADR 0003)
  signin/               the sign-in use cases
  oauth/                the token protocol; oidc/ and federation/ on top,
                        neither importing the other; admin/ is the panel's
  metrics/              Prometheus: every counter, served on ID_METRICS_ADDR
  crypto/               jose, totp, recovery: primitives that know nothing of
                        the server; brand/ and config/ sit beside them
  http/                 server.go (New, the three sites); auth.go, my.go,
                        admin.go (each site's handlers and route table);
                        one package per subject under the site that serves
                        it — auth/ (sign-in, the provider), my/ (profile
                        and settings), admin/ (managing everything) — with
                        handler.go, request.go, response.go, validation.go
                        and New(deps Deps); what more than one site uses
                        (session, signedin, csrf, ratelimit, respond, …)
                        sits in http/ itself, and no site's package imports
                        another site's
  app/                  builds everything and runs it; apptest for tests
tests/integration/    the whole server over HTTP (TestLive…)
i18n/                 the text that ships: id/ (sign-in, en/ru/ky), admin/ (problems, en)
web/<app>/            an independent SvelteKit app each; nothing shared
docs/                 clients.md, threat-model.md, adr/ (never rewritten)
```

A handler reads a request, asks a service or the store, and answers. Only
`store` writes queries; only `http` answers requests; rules live in
`validation.go` and the model. No repository interfaces: a service calls the
store it is given.

## Security invariants

An identity server: these are not style. Keep each one, and add a test for
every new case.

- **Secrets at rest.** Codes, refresh tokens, sessions and links are 256
  random bits stored as SHA-256 (`model.NewSecret`). Provider secrets, SMTP
  passwords, TOTP seeds and keys are sealed with `jose.Sealer`, bound to
  table, column and row (`SealFor(model.X.YWhere(), …)`; a new sealed column
  gets its `…Where` in `model/sealed.go` and joins `store.SealedColumns`).
  `ID_OLD_SECRET_KEYS` open what older keys sealed until `keys reseal`
  (ADR 0007). Short codes and throttle keys are keyed hashes (`Sealer.Tag`).
  Nothing keeps a token it hands out, except a just-replaced refresh token's
  successor for the reuse grace.
- **Single use is one conditional UPDATE** (`… WHERE used_at IS NULL`, checked
  by `RowsAffected`): codes (emailed and phone), refresh tokens, PAR handles, device approvals,
  passkey ceremonies, client assertion `jti`s, app attestation challenges;
  an App Attest key's counter only rises (`AdvanceAppAttestKey`). A replayed code
  revokes what it issued; a replayed refresh token revokes its family, unless
  within `model.RefreshReuseGrace` (30 s), when it gets the same successor.
- **Session cookies** are read only through `session.Token`, `UserToken` or
  `SignInState` (a duplicated cookie is none), written `__Host-` over https.
  Sessions are read from Postgres on every request, never cached.
- **Outbound calls to supplied URLs** go through
  `outbound.NewFederationClient` (no private, link-local, reserved or
  metadata addresses, nor a NAT64 or 6to4 one carrying them). A provider's or client's keys are refetched at most once a
  minute per key set. Keys from outside are 2048–4096-bit RSA, measured.
- **Redirects** are exact-matched URIs (`Application.AllowsRedirect`; a
  desktop app's `127.0.0.1`/`[::1]` on any port, never `localhost`) or paths
  checked by `safePath` / `safeNext`. A `request` object or `registration`
  parameter is refused, never ignored. Expo Go's `exp://` is refused for
  every application: a development build has the app's own scheme.
- **Every client uses PKCE (S256)**, confidential ones too.
- **Client profiles** (web, spa, native, desktop, machine; ADR 0005, 0012, 0013)
  decide what an application may use, applied on every save (`Normalize`,
  `Validate`). Machines: `client_credentials` only, tokens of at most 15
  minutes for one `resource`, no refresh token; their own key by default
  (`private_key_jwt`), or a client secret. `admin-cli` signs with its key.
  What a profile starts with is `model.NewApplication`; an update keeps what
  it leaves out, and a method the profile does not allow is refused.
- **Allowed origins** (ADR 0012): a request carrying `Origin` is held to the
  client's (`AllowsOrigin`, checked in `authenticate` once the client has
  proved itself). Web and SPA: those listed, else their redirect URIs'
  origins; native and desktop: those listed, else any; a machine: none.
- **Client assertions** (`private_key_jwt`) are verified fully, then their
  `jti` taken once, last. One authentication method per request.
- **Bearer tokens only** (ADR 0014): no DPoP. Only the `Bearer` scheme is a
  token, to the session and CSRF alike: a request carrying one has no
  session or sign-in cookie (`session.sessionCookie`). A token naming a key (`cnf`) is
  refused in `verifyAccessToken`; registering for bound tokens is refused.
- **Development mode** (`MODE=dev` in `.env.local`, `config.Development`) makes
  every emailed and phone sign-in code zeros (`model.DevelopmentOTP`), sends
  none (`phone.Development`, offering only the channels the panel turned on;
  `mailCode` logs it) and drops the resend wait
  (`signin.otpSettings`); the codes stay single use, counted and throttled.
  `config.Load` refuses it unless the issuer, account and admin URLs are all
  loopback, and the server warns at every start. `MODE=prod` is the default;
  `docker-compose.yml` passes on `.env.prod`'s. Nothing else may depend on the
  mode: a new relaxation is a security change, with its test.
- **Sign-in is throttled, never locked**, counted before it is checked
  (`ReserveSignIn`) against the network and a keyed hash of the address typed;
  a known browser (`model.KnownBrowser`) has its own budget. Administrators
  likewise, by username. Unknown accounts cost a dummy hash
  (`CompareDummyPassword`); failures and taken addresses answer alike.
- **Emailed-code sign-in** (`signin/logincode.go`, step `email_code`) is a
  way in of its own, not a check after the password; the default flow
  offers it and the phone code first (both on by default; a phone code
  shows once a channel is set up), the password instead. The sign-in page
  has one field for a number or an address (`POST /login/start`,
  `model.ParseIdentifier`: an `@` is an address, anything else a number;
  ADR 0032), the server's reading deciding. Applications that sign people in start with the `phone` scope
  before `email`. It follows the phone sign-in's
  rules: a code to any address, throttled per address and network, one per
  address per resend wait (`store.CreateLoginCode`); the account is looked
  up only once the code is proved, a new address makes one
  (`codeRegistration`), and the code proves the address (`ProveEmail`).
  It needs mail sending on: with it off, no code arrives.
- **Phone sign-in** (`signin/phone.go`) is a code by the WhatsApp Cloud
  API or Telegram Gateway (`model.PhoneSettings`, tokens sealed), with no
  password. The server chooses: WhatsApp first, Telegram where WhatsApp is
  not set up or could not send (`model.PhoneDeliveryOrder`), one code
  waiting at a time; the page asks for none, and a caller may still name
  one. A code goes to
  any number from the countries the panel allows (`PhoneSettings.AllowsNumber`,
  checked before anything is sent), throttled per number and network, and one
  per number per resend wait across every sign-in; the account is looked up
  only once the code is proved, and a new number makes one under the flow's
  and the application's registration rules, checked before the code is
  spent. Numbers are E.164 (`model.NormalizePhone`), shown masked. A code
  goes in the page's language: WhatsApp's template in the language set for
  it (`WhatsAppLanguageFor`); Telegram writes its own, in its app's.
  WhatsApp's webhook (`phonehook`, `/webhooks/whatsapp`) takes a post only
  signed with the app secret (sealed), answers Meta's check only with the
  verify token (`phone.WebhookVerifyToken`), and keeps no number.
- **Email is optional:** an account has an address, a number, or both;
  or neither, when a social provider made it without proving either
  (`SignsInOnlyThroughProviders`), and then its connections are its only
  ways in: the last one is never removed (`store.ErrOnlyWayIn`). Name it
  with `Identifier()`, ask `ContactProved()` for a proved way in, and send
  mail only where `Email != ""`. A password goes only with an address.
- **Social sign-in** keeps on a new account only the address and number
  the provider proved (`email_verified`, `phone_number_verified`, or the
  kind's `PhoneProved`); one it did not prove is never stored and never
  links. An existing account is linked only where the provider allows
  it (`link_verified_emails`, `link_verified_phones`) and the account
  proved the same address or number; a match that cannot be linked is
  refused, never made a second account.
- **Usernames** are shown, never signed in with. Every account has one
  (`chk_users_username`): `store.CreateUser` makes it from the address
  (`model.UsernameBase`), with random digits where taken; sent as
  `preferred_username`.
- **Second factors.** A flow requiring one is met only by the account's own
  (`model.MethodSecondFactor`), checked in `sessionMeets` and again in
  `finish`; a step-up rotates the session's token in one UPDATE. `amr` says
  `mfa` only then; a passkey's `amr` is what its flags say. Setting up a
  first factor while signing in needs a proved address. Every new factor
  mails the account.
- **Only the person, in their browser,** answers Consent, Agreements and
  device prompts or changes two-step settings and the address: these refuse
  other applications' tokens, and a pending page answers only the session
  `finish` recorded. The exceptions are native sign-in (ADR 0027) and the
  account app's tokens, which are the browser's session.
- **The My API** (`/api/v1/my`, `signedin.RequireToken`) takes only a bearer
  token for `brand.MyAPIIdentifier` (`my.read` for a `GET`, else
  `my.write`), never a cookie. A token from the `my` client holds to the
  live session its `sid` names (`oauth.Service.MyCaller`), read on every
  call; another application's is the person through that application only.
  `my` is built in (`model.NewMyApplication`, `IsBuiltIn`): made, given
  `ID_MY_URL` and `ID_MY_CLIENT_SECRET`, and allowed every My API scope at
  each start, asked for no consent, never deleted. `web/my` holds its own
  pages to their origin and to JSON before it adds the token, and reads only
  the public settings (`PUBLIC_AUTH_PATHS`) at the auth API.
- **Native sign-in** (`/api/v1/native`, `http/native`, `oauth/native.go`):
  only a native or desktop application whose `native_sign_in` the panel
  turned on, through the same `signin` use cases, throttles and flow as the
  sign-in page, with no cookie. Its requests are stored `native`; only those
  are answered there (`NativePending`), and only that API hands the code back
  in JSON, still bound to the app's PKCE challenge. Its Agreements and
  Consent are answered on the app's screen for the session bound to the
  request. A provider SDK's id_token is taken only for kinds with published
  keys and an issuer (`SocialSpec.NativeTokens`), held to the provider's
  client IDs (`native_client_ids`) and a nonce derived from the handle.
  **App attestation** (`app_attestation`: off, monitor, required;
  `oauth/attestation.go`, `crypto/attest`) holds the start to App Attest or
  Play Integrity over a challenge taken once, before anything is checked;
  both are verified here, against Apple's root (shipped) and the Play
  Console's keys (the decryption key sealed), never by calling out. Monitor
  counts (`native_attestations_total`) and refuses nothing.
  **A mobile app keeps its own configuration** (ADR 0028): the panel
  exports nothing for it, and holds only what the server checks (the
  builds, attestation, the providers' `native_client_ids`). A provider's
  own app redirects (Telegram's App Link) are the app's to keep: the server
  stores none, and `assetlinks.json` and `apple-app-site-association`
  publish only the applications' builds, for passkeys.
- **Introspection** answers a token's own confidential client, or one listed
  for the token's API (`api_introspectors`). **Token exchange** only as a
  `token_exchange_rules` row allows, never widening scopes or lifetime.
- **Registration** of clients needs an admin token with `applications.write`.
  People register within an application's sign-in under its flow, or on the
  account page under the default flow.
- **Passwords** are Argon2id; lengths in `model` mirror the apps'
  `constants.ts`.
- **A listener per API** (ADR 0030). `http.New` returns the auth, my and
  admin handlers; each keeps its own cookies, CSRF origin, HSTS and rate
  limits, and a path is served by one only. `ID_AUTH_ADDR`, `ID_MY_ADDR` and
  `ID_ADMIN_ADDR` are loopback by default; one address for two is refused.
- **No other site calls cookie APIs.** CORS opens only the provider
  endpoints, without credentials. CSRF takes state changes only as JSON from
  the app's own origin. `web/auth` turns SvelteKit's origin check off for the
  provider's form posts, so it never has form actions.
- **Logout without `id_token_hint`** asks first (`/logout`). A `logout_hint`
  naming someone else signs nobody out.
- **SAML** holds the cross-site POST and checks it on the browser's GET;
  HTTP-POST binding only, no SHA-1, signed assertions, each ID once.
- **SSO** signs in only its domains; takes over an existing account only at
  a DNS-proved domain; trusts `email_verified` only as a real `true`.
- **The first proof of an address** ends everything before it
  (`clearBeforeProofIn`).
- **A blocked user is frozen** (`is_blocked`, written only by
  `store.SetUserBlocked`; `SaveUser` omits it). Every check is
  `CanSignIn()`, never `IsActive` alone. Blocking and unblocking each end
  sessions, tokens, devices, emailed links and codes, and waiting sign-ins
  in one transaction, so nothing begun around a block survives it.
  `account_blocked` is said only after a proof (`authreq.CannotSignIn`);
  a wrong password still answers `invalid_credentials`.
- **Ending a session, family, grant or user** writes `token_revocations` in
  the same transaction; `verifyAccessToken` checks it, never a cache.
  Back-channel notices are queued in that transaction too (ADR 0008).
- **Administrators** get a new session after their second factor; idle ones
  expire. The first administrator is made once, under an advisory lock.
- **Nothing internal reaches a browser:** every error is a defined problem
  or `respond.Failure` (logged, 500). Logs never hold query strings.
- **Uploads** are what their bytes are: PNG or JPEG logos and avatars
  only. A person's picture (`model.UserAvatar`) is kept in Postgres and
  served by the My API (`/api/v1/my/avatar`, private), never stored as an
  address; a social provider's (`SocialClaims.Picture`, https only) is
  fetched once, through the guarded client, onto a new account, and its
  address is never logged.
- **Headers and CSP:** security headers on every response, HSTS over https,
  `no-store` pages; CSP `script-src 'self'` plus a nonce — never
  `unsafe-inline`, `unsafe-eval` or a new outside origin unasked.

## Adding things

- **An endpoint:** a method in its package under its site
  (`internal/http/<auth|my|admin>/`), mounted in that site's route table
  (`auth.go`, `my.go`, `admin.go`), on the admin site behind
  `session.Require` and its permission. What an app reads or sends has a type
  in that app's `src/lib/api/types.ts`, written by hand (ADR 0018), and each
  answer struct an `apitypes.Match` in `types_test.go`, which holds the two
  to the same fields. `/endpoint` walks through it.
- **An error:** `respond.Define(status, "code", respond.Admin|Public|Both)`
  beside the handler (or `respond/shared.go`), its sentence as
  `error.<code>` in `i18n/<app>/server.en.json` (for `id`, in `.ru` and `.ky`
  too).
  Problem details (RFC 9457); OAuth endpoints keep RFC 6749's `error`.
- **A model:** its own file, embedding `Base`, in `model.All()` (bump
  `TestAllListsEveryModel`). Strings `not null;default:''`; enums carry a
  `check:chk_<table>_<column>` listing the Go constants; foreign keys have
  a deliberate `OnDelete` and an index; anything with `ExpiresAt` is swept.
- **A migration:** the setup (`migrations/setup`, version 1, `schema.go`
  and `seed.go`) is never edited once released; a change is a changelog
  (`make migrate-new`), written out, with a `down`. An index on a growing
  table is `CONCURRENTLY` via `addOutsideTransaction`. The drift test
  (`TestLiveTheMigrationsMakeWhatTheModelsDescribe`) holds models and
  migrations together. Unreleased changes were folded into the setup
  (ADRs 0021–0023, 0025, 0029) and goose records versions in
  `schema_migrations`: a database with `goose_db_version`, a version not
  here, or a version 1 without `social_providers.native_client_ids` is
  refused (`ErrSquashedHistory`);
  `make db-reset` rebuilds one. `/migration` walks through it.
- **A metric:** a package-level vector in `internal/metrics`, labelled only
  with bounded values (a route's pattern, an action, a grant type known
  here), never an address, an id or what a caller typed. Served on
  `ID_METRICS_ADDR`, apart from the API (ADR 0020).
- **A permission:** `model/admin_permission.go`, `session.Can`, and
  `AdminPermissionName` in the admin panel's `types.ts`.
- **An activity entry:** `audit.Record`, then its sentence and icon in the
  admin panel's `activity/actions.ts`; who may see its target in `maySeeName`.
- **A cached read:** only in the store, `cached(...)` for what every request
  reads and almost nothing changes; every write `forget`s its group. Text
  resolved from the shipped catalogue is keyed by `i18n.Fingerprint()`,
  so a release never serves the last one's. Never
  users, sessions, codes or tokens. `cache.Overview` alone ages out (30 s).
  Everything works with no Redis.
- **A setting people sign in under:** a singleton row seeded from
  configuration, owned by the panel after. The organisation
  (`ID_ORGANIZATION_*`) and the mail server (`ID_SMTP_*`) follow the
  configuration at every start until the panel first saves them
  (`store.seedSettings`, `Base.Saved`).
- **A language:** the sign-in pages and emails ship in English, Russian and
  Kyrgyz (`i18n/id/*.{en,ru,ky}.json`, `i18n.Shipped`, ADR 0019): a new key
  goes in all three (`TestEveryShippedLanguageTranslatesEverything`). The
  panel and the admin API are English only. Other languages are added in the
  panel; what it saves for a shipped one is stored only where it differs.
  A sign-in page is in the reader's pick, else an application's
  `ui_locales`, else the panel's default; never the browser's languages,
  which would hide the default. The server resolves the same way
  (`pageLanguage`) for what it sends.
- **A panel page:** a folder in `src/routes/(panel)/` with `+page.ts`
  (`requirePermission`, the typed client in `lib/api/admin.ts`), query
  options in `lib/query/`, components in `lib/components/<feature>/`, and an
  entry in the sidebar's `sections.ts`. List filters live in the address.
- **A panel form:** posts to an action in `src/routes/actions/<subject>/`
  with `use:enhance` and `submit()`, or calls the typed client for one-click
  changes.

## Conventions

- **Text:** sign-in pages never hold a literal (`useTranslator()`, keys in
  `i18n/id/*.json`); the panel is English in the markup, showing the API's
  sentence for errors. Sentences have no plural forms: write them to read
  right with any number (`Осталось попыток: {count}`). A page's title is its short
  name and the organisation's, nothing more (`PageTitle`: «Вход · Avtotet»).
- **Names:** people see the organisation's name, set in the admin panel
  (Settings), never a product name. The one exception is the company's
  logo: each app's `BrandLogo`, the full wordmark from `app-logo.svg`, heads
  the headers of the sign-in pages (`AppHeader`) and the account pages,
  and `GateShell`; the admin header is the menu button and the logo
  alone, and never changes with the sidebar (the menu button folds it, or
  opens it as a panel on a narrow screen). It is drawn inline in
  `currentcolor`, so it follows the theme; never an `<img>` of the asset.
  Before the wordmark stands the app mark: the browser icon
  (`favicon.svg`, Svelte's shape in the brand blue `#2475d6`, the same
  in each app), drawn in `--logo-mark` (a step lighter on a dark page). The sign-in
  pages' cards keep each application's own mark. Identifiers (cookies, the Redis prefix,
  URNs, `ID_` settings, every one but `MODE`) are built from the slug in the brands
  (`internal/brand`, each app's `brand.ts`), which `brand_test.go` holds to
  the same value.
- **Styles:** plain CSS in each app's `src/lib/styles`; colours, spacing,
  radii, type and shadows only from tokens (Stylelint). Each app has its
  own design system. The admin panel's is the Atlassian Design System's:
  `ads.css` holds its `--ds-*` tokens (generated, never edited),
  `themes.css` maps the panel's names onto them (page #fff light, #0f0f0f
  dark), and buttons (`.control`), fields, checkboxes, toggles, tabs,
  tables, tags and lozenges follow its components' specs. The sign-in
  pages' (`web/auth`, copied in `web/my`, the two kept identical) follows
  VKUI (vkui.io): `palette.css` holds its vkBase colours as `--vk-*` (light
  and dark; its blue and greys a step deeper where text sits on them, for
  4.5:1), `themes.css` its type (vkBase's tokens exactly: 16/20 text, 24/28
  titles, 15/20 text at compact density), radii (8 a
  field or button, 12 a card) and sizes, with VKUI's density media query:
  fields 44 and buttons 30/36/44 by touch, 36 and 28/32/36 with a mouse
  from 768 wide; fields follow VKUI's FormItem and Input to the pixel,
  with three looks (`FieldBox`'s `look`: the label over the box, none,
  or floating inside it; the sign-in steps use none). A modal is
  `ui/ModalPage`, VKUI's: its backdrop (`--vk-modal-backdrop`, VKUI's
  overlay in light, deeper in dark), focus on the page, a centred page, a bottom sheet
  on a phone, its round close button in its header. The sign-in
  pages follow VK ID's, under a fixed header as the account's
  (`AppHeader`: the logo, a link to `/`, then the language and the
  theme, held to 64rem in the middle as the account's), and no footer: the application's
  mark at the top of the step's box where it has one, the box a centred white card on the grey page from 768
  wide and the plain white screen on a phone; tabs for a number or an address
  where both are offered (`ui/SegmentedControl`, still one field the
  server reads); a back arrow on every later step; under the first
  step's button, what pressing it accepts, naming that button
  (`legal.consent`); under the box a
  Help button opening the support contacts (`SupportHelp`). Selects are `ui/Select`,
  VKUI's CustomSelect (a listbox, never a native `<select>`). The
  built-in account app is named in the reader's language
  (`nameOf`, `account` on the public application). The account has a fixed header, its content held to 64rem in the
  middle (the logo at the left, the settings search centred, then the language, the theme and the
  account menu, signing out asked again in a `ui/ModalPage`, the language and the account each a `ui/Menu`, VKUI's ActionSheet as a menu, the
  theme a light/dark toggle); its pages are reached from the menu and the
  search, with no navigation in the page. A theme change spreads from its
  button, as vkui.io's (`switchTheme`, a view transition). The account has the organisation's
  footer (`SiteFooter`); neither has a progress bar; a whole code is sent once its last
  digit is in (`code_length`). Every icon is Remix Icon, the spinner too.
  The admin panel ships Google Sans and Google Sans Code (`fonts.css`,
  checked by `fonts.spec.ts`); the sign-in pages and the account ship Inter
  (400/500/600, Latin and Cyrillic, `fonts.css`, its Regular preloaded,
  the system's faces behind it; held by their `fonts.spec.ts`). Code is
  set with `font-family: var(--font-family-mono)`, never a `font:`
  shorthand after it. Type is set by role: `font: var(--font-heading-xl…xs)`
  (24/32 to 12/16 in the panel; VKUI's titles, 24/28 to 14/18, on the
  sign-in pages) and `--font-body-lg`, `--font-body`,
  `--font-body-sm` (regular), built from the `--font-size-*`,
  `--font-weight-*` and `--line-height-*` tokens; Stylelint refuses a raw
  size or weight. Icons are Remix Icon 4.8.0 classes (`icons.spec.ts`).
- **SvelteKit 3:** `#lib/...` imports naming the file, no `svelte.config.js`,
  `resolve()` route ids written inline in `href` (the lint rule cannot see
  through a helper), `refreshAll()`, data fetched in `load`, no browser
  globals while rendering. Param matchers live in one `src/params.ts`
  (`defineParams`); `entries` goes in a page or `+server.ts`, never a
  layout.
- **Comments** are few and short, and say why.
- **Names** are spelled out; identifiers in American spelling.
- **Tests** are table-driven and named for what they prove. Live tests are
  `TestLive…`, start with `t.Parallel()`, and skip without
  `ID_TEST_DB_DSN`. New components join the app's `a11y.spec.ts`.
- **Formatting** is enforced: gofmt and each app's Prettier (a hook runs
  them on every write).

## Gotchas

- **Never read `.env.local` or `.env.prod`.** `.env.example` lists them,
  briefly. `.env.local` is this machine's (`make dev`, the scripts);
  `.env.prod` is Docker's and the server's: `docker-compose.yml` includes
  `docker-compose.stack.yml` with it, for the containers and every `${…}`.
  Where both exist the server and the scripts read `.env.local`
  (`config.envFile`, `env_file`). A plain `.env` is read by nothing.
- **Do not restart a running stack** (8080–8082, 5173–5175): `/preview`
  runs one on spare ports.
- **Never edit a migration that has run anywhere.**
- **The browser opens the apps' ports only**; a path reaches the API only if
  it is in that app's `API_PATHS` (`TestEveryRouteIsReachableThroughItsApp`).
- **The API trusts only the apps' servers** to name the caller
  (`ID_TRUSTED_PROXIES`).
- **Scripts and the server read the settings file alike** (`load_env`, viper):
  change both or neither (`TestTheScriptsReadDotEnvLikeTheServer`,
  `TestDotEnvLocalIsReadBeforeDotEnvProd`).
- **Postgres ends** statements past 15 s and idle transactions past 60 s; the
  runtime role has no DDL.
- **Each app's address is built in** (`ORIGIN` at build time).
- **The shell is zsh:** quote globs.
- **TypeScript stays on 6** until SvelteKit supports 7.

## Done means

1. `make check` passes.
2. `make docker-config` and `make stack-test` pass if compose or a Dockerfile changed.
3. `make test-integration` passes if a migration, the store, SQL or a route
   changed.
4. New problem codes, translation keys and permissions are everywhere they
   belong.
5. New behaviour has a test; a security case always does.
6. A visible change was looked at in a browser (`/preview`).
7. `README.md` and this file are still true.

The summary says which checks ran and how they ended.

## Git

- Never commit, push, branch, tag or open a pull request unless asked.
- When committing: never `--amend`, `--force` or `--no-verify`; branch off
  `main` first.
- `.claude/settings.local.json` is personal and never committed.
