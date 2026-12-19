---
title: Mobile apps
description: Integrating an iOS or Android app — registering it, signing in through the system browser or on the app's own screens, App Attest and Play Integrity, Google and Apple sign-in, keeping and refreshing tokens, and signing out — with Swift and Kotlin.
section: auth
order: 6
icon: ri-apps-2-line
---

This guide takes an iOS or Android app from nothing to signed in, with code for both. There are two ways to sign people in, and the rest of the integration is the same for both:

|                              | System browser                                                              | The app's own screens                                                     |
| ---------------------------- | --------------------------------------------------------------------------- | ------------------------------------------------------------------------- |
| Who it is for                | Any app, and every third-party app                                          | Your organisation's own app                                               |
| The sign-in screens          | The sign-in page, in `ASWebAuthenticationSession` or a Custom Tab           | Drawn by the app, driven over JSON ([Native sign-in](/en/native-sign-in)) |
| The password                 | Never seen by the app                                                       | Typed into the app                                                        |
| Saved passwords and passkeys | The browser's                                                               | The app's own (associated domains)                                        |
| Proving it is your app       | Not needed: the redirect only reaches your app                              | App Attest and Play Integrity ([below](#proving-it-is-your-app))          |
| Ends in                      | A code bound to the app's PKCE challenge, exchanged at `POST /oauth2/token` | The same                                                                  |

Start with the system browser unless the product needs its own screens: it needs no setting beyond the application itself.

## Registering the app {#registering-the-app}

In the admin panel, **Applications** → **New application** → **Mobile app** (the `native` profile). Then, under its **Settings**:

- **Redirects** → **Redirect URIs:** a private-use scheme of your own, reversed from a domain you own (`com.example.shop:/callback`), or a claimed https address (Universal Links, App Links). Matched exactly. Develop with a development build, whether Expo, Flutter or native: it has the app's own scheme. Expo Go's `exp://` is refused, since every app Expo Go runs answers it.
- **Sign-in** → **App builds** → **iOS app IDs:** `TEAMID.bundle.id`, one per line (`ABCDE12345.com.example.shop`).
- **Sign-in** → **App builds** → **Android apps:** the package, then the SHA-256 fingerprint of each certificate it is signed with — the Play app signing key's from the Play Console, and your upload or debug key's for builds you install yourself.
- **Sign-in** → **Scopes:** it starts with `openid profile phone email`; add `offline_access` for a refresh token, so people stay signed in.

The app is a public client: it has no secret, and authenticates at the token endpoint with its `client_id` and PKCE alone. The iOS app IDs and Android apps are also published in `apple-app-site-association` and `assetlinks.json`, so passkeys saved on the sign-in pages work in the app.

## The app's own configuration {#app-configuration}

The app keeps its own settings, in its own project, as most apps with sign-in screens of their own do; the panel exports nothing for it. What it needs from the server is public:

| Setting          | Where it comes from                                                                                  |
| ---------------- | ---------------------------------------------------------------------------------------------------- |
| The issuer       | `https://auth.example.com`, exactly as tokens name it; everything else is found from its discovery   |
| The client ID    | **Applications** → the app                                                                           |
| The redirect URI | One of its **Redirect URIs** with the app's own scheme, for a sign-in in the browser to come back to |
| The scopes       | Its allowed scopes, or fewer                                                                         |
| Its API          | The API's **Identifier**, sent as `resource` on `POST /api/v1/native/start`; the token is for it     |
| A provider's SDK | Its own client IDs at the provider, and Telegram's App Link from @BotFather → **Login Widget**       |

What a sign-in offers is never configured in the app: `POST /api/v1/native/start` answers the flow's steps and its providers at each sign-in, so a change in the panel reaches the app without a release.

For a provider's SDK to sign people in from the app (Google's account sheet, Sign in with Apple), list the app's own client IDs at the provider on the provider, under **Social** → the provider → **App client IDs**: Google's iOS and Android OAuth clients, or Apple's bundle IDs. The server takes an ID token only for the provider's web client or one of these.

## Making a PKCE pair {#making-a-pkce-pair}

Every sign-in, either way, starts with a new verifier: 32 random bytes in base64url, and its SHA-256 as the challenge. Keep the verifier in memory until the code comes back.

```swift
import CryptoKit
import Foundation

extension Data {
    var base64URL: String {
        base64EncodedString()
            .replacingOccurrences(of: "+", with: "-")
            .replacingOccurrences(of: "/", with: "_")
            .replacingOccurrences(of: "=", with: "")
    }
}

struct PKCE {
    let verifier: String
    let challenge: String

    init() {
        var bytes = [UInt8](repeating: 0, count: 32)
        precondition(SecRandomCopyBytes(kSecRandomDefault, bytes.count, &bytes) == errSecSuccess)
        verifier = Data(bytes).base64URL
        challenge = Data(SHA256.hash(data: Data(verifier.utf8))).base64URL
    }
}
```

```kotlin
import android.util.Base64
import java.security.MessageDigest
import java.security.SecureRandom

class Pkce {
    private val flags = Base64.URL_SAFE or Base64.NO_WRAP or Base64.NO_PADDING
    val verifier: String = ByteArray(32).also { SecureRandom().nextBytes(it) }.let { Base64.encodeToString(it, flags) }
    val challenge: String = MessageDigest.getInstance("SHA-256")
        .digest(verifier.toByteArray(Charsets.US_ASCII))
        .let { Base64.encodeToString(it, flags) }
}
```

## Signing in through the system browser {#system-browser}

Open the authorization endpoint ([Tokens](/en/tokens#authorization-code-with-pkce)) in the system's authentication session, and read the code from the redirect. On iOS:

```swift
import AuthenticationServices

func signIn(presenting context: ASWebAuthenticationPresentationContextProviding) async throws -> Tokens {
    let pkce = PKCE()
    let state = UUID().uuidString
    var url = URLComponents(string: "https://auth.example.com/oauth2/authorize")!
    url.queryItems = [
        .init(name: "client_id", value: clientID),
        .init(name: "redirect_uri", value: "com.example.shop:/callback"),
        .init(name: "response_type", value: "code"),
        .init(name: "scope", value: "openid profile email offline_access"),
        .init(name: "state", value: state),
        .init(name: "code_challenge", value: pkce.challenge),
        .init(name: "code_challenge_method", value: "S256"),
    ]

    let callback: URL = try await withCheckedThrowingContinuation { done in
        let session = ASWebAuthenticationSession(url: url.url!, callbackURLScheme: "com.example.shop") { url, error in
            if let url { done.resume(returning: url) } else { done.resume(throwing: error!) }
        }
        session.presentationContextProvider = context
        session.start()
    }

    let items = URLComponents(url: callback, resolvingAgainstBaseURL: false)?.queryItems ?? []
    guard items.first(where: { $0.name == "state" })?.value == state,
          items.first(where: { $0.name == "iss" })?.value == "https://auth.example.com",
          let code = items.first(where: { $0.name == "code" })?.value
    else { throw SignInError.refused(items.first(where: { $0.name == "error" })?.value) }

    return try await exchange(code: code, verifier: pkce.verifier)
}
```

On Android, [AppAuth for Android](https://github.com/openid/AppAuth-Android) does the same with a Custom Tab: point its service configuration at `https://auth.example.com/.well-known/openid-configuration`, and register the redirect scheme with its `appAuthRedirectScheme` manifest placeholder. Check `state` and `iss` as above before exchanging the code.

## Signing in on the app's own screens {#own-screens}

Turn on **Sign in from the app's own screens** for the application ([Native sign-in](/en/native-sign-in#turning-it-on)). Each sign-in is a short conversation: start it, send what the person typed, follow the `status` until it is `authorized`.

```kotlin
@Serializable
data class Step(
    val status: String,
    val code: String? = null,
    val state: String? = null,
    val iss: String? = null,
    @SerialName("second_factor") val secondFactor: String? = null,
    val error: String? = null,
)

suspend fun signInWithPassword(email: String, password: String): Tokens {
    val pkce = Pkce()
    val state = UUID.randomUUID().toString()
    val start = api.post<Start>("/api/v1/native/start", buildJsonObject {
        put("client_id", CLIENT_ID)
        put("redirect_uri", "com.example.shop:/callback")
        put("scope", "openid profile email offline_access")
        put("state", state)
        put("code_challenge", pkce.challenge)
        put("code_challenge_method", "S256")
        put("attestation", attest())          // see "Proving it is your app"
    })

    var step = api.post<Step>("/api/v1/native/password", buildJsonObject {
        put("request", start.request)
        put("email", email)
        put("password", password)
    })

    if (step.status == "second_factor") {
        val code = ui.askForAuthenticatorCode()
        step = api.post("/api/v1/native/second-factor", buildJsonObject {
            put("second_factor", step.secondFactor)
            put("code", code)
        })
    }

    check(step.status == "authorized" && step.iss == ISSUER && step.state == state) { step.error ?: step.status }
    return exchange(step.code!!, pkce.verifier)
}
```

The answers and every other way in — emailed and phone codes, registration, password reset, agreements and consent — are in [Native sign-in](/en/native-sign-in#where-a-sign-in-stands). A wrong password is a problem answer (`401`, `"code": "invalid_credentials"`): show its `detail`, which is in the person's language.

> [!TIP]
> Draw only what the start's `login` lists. The panel changes the flow, and the app follows it at its next sign-in, without a release.

## Proving it is your app {#proving-it-is-your-app}

On the app's own screens, set **App attestation** to `monitor`, then `required` ([App attestation](/en/native-sign-in#app-attestation)). Before each start, ask for a challenge and have the platform vouch for it.

On iOS, with App Attest (iOS 14 or later, on a device: the simulator has none). Attest a key once per install, keep its ID in the Keychain, and assert with it after:

```swift
import CryptoKit
import DeviceCheck

func attest() async throws -> [String: String] {
    let challenge = try await api.challenge(clientID: clientID)   // POST /api/v1/native/challenge
    guard challenge.attestation != "off" else { return [:] }

    let service = DCAppAttestService.shared
    let hash = Data(SHA256.hash(data: Data(challenge.challenge.utf8)))

    if let keyID = keychain.appAttestKeyID {
        let assertion = try await service.generateAssertion(keyID, clientDataHash: hash)
        return ["challenge": challenge.challenge, "apple_key_id": keyID,
                "apple_assertion": assertion.base64EncodedString()]
    }

    let keyID = try await service.generateKey()
    let attestation = try await service.attestKey(keyID, clientDataHash: hash)
    keychain.appAttestKeyID = keyID
    return ["challenge": challenge.challenge, "apple_key_id": keyID,
            "apple_attestation": attestation.base64EncodedString()]
}
```

If a start with an assertion is refused with `attestation_failed`, forget the key ID and attest a new key once: the app may have been reinstalled, or the key unused for a year.

On Android, with Play Integrity's classic request, the challenge as its nonce:

```kotlin
import com.google.android.play.core.integrity.IntegrityManagerFactory
import com.google.android.play.core.integrity.IntegrityTokenRequest
import kotlinx.coroutines.tasks.await

suspend fun attest(): JsonObject {
    val challenge = api.challenge(CLIENT_ID)                        // POST /api/v1/native/challenge
    if (challenge.attestation == "off") return JsonObject(emptyMap())

    val token = IntegrityManagerFactory.create(context)
        .requestIntegrityToken(IntegrityTokenRequest.builder().setNonce(challenge.challenge).build())
        .await()
        .token()
    return buildJsonObject {
        put("challenge", challenge.challenge)
        put("play_integrity_token", token)
    }
}
```

In the Play Console, under **App integrity**, turn on **Manage response encryption** and copy both keys into the application's settings. An app not installed from Play also calls `setCloudProjectNumber` on the request.

## Continue with Google or Apple {#google-and-apple}

On the app's own screens, a provider's own SDK signs the person in and hands over an ID token, which the app sends to `POST /api/v1/native/social/:slug`. The start's `app_nonce` goes to the SDK as the nonce, unchanged, so the token works only for this sign-in.

On Android, with Credential Manager. The token's audience is the **web** client ID, and its `azp` the Android one:

```kotlin
val option = GetGoogleIdOption.Builder()
    .setServerClientId(GOOGLE_WEB_CLIENT_ID)    // the provider's Client ID in the panel
    .setNonce(start.appNonce)
    .setFilterByAuthorizedAccounts(false)
    .build()
val result = CredentialManager.create(context)
    .getCredential(context, GetCredentialRequest.Builder().addCredentialOption(option).build())
val idToken = GoogleIdTokenCredential.createFrom(result.credential.data).idToken

val step = api.post<Step>("/api/v1/native/social/google", buildJsonObject {
    put("request", start.request)
    put("id_token", idToken)
})
```

On iOS, with Sign in with Apple; a Google SDK token works the same way:

```swift
let request = ASAuthorizationAppleIDProvider().createRequest()
request.requestedScopes = [.fullName, .email]
request.nonce = start.appNonce

// In the delegate, once authorised:
let credential = authorization.credential as! ASAuthorizationAppleIDCredential
let step = try await api.post("/api/v1/native/social/apple", [
    "request": start.request,
    "id_token": String(decoding: credential.identityToken!, as: UTF8.self),
    "first_name": credential.fullName?.givenName ?? "",
    "last_name": credential.fullName?.familyName ?? "",
])
```

In the panel, list the provider's app client IDs under **App client IDs**: the iOS and Android client IDs at Google, the app's bundle ID for Apple. Apple sends the name only the first time, and only to the app, which is why the app passes it on.

## Exchanging the code {#exchanging-the-code}

Both ways end the same: `POST /oauth2/token` with the code and the verifier, as a form, with no secret.

```swift
func exchange(code: String, verifier: String) async throws -> Tokens {
    try await api.form("/oauth2/token", [
        "grant_type": "authorization_code",
        "code": code,
        "redirect_uri": "com.example.shop:/callback",
        "client_id": clientID,
        "code_verifier": verifier,
    ])
}
```

The answer has an access token (10 minutes by default), an ID token, and with `offline_access` a refresh token. Check the ID token's signature, issuer, audience and `nonce` if the app reads it ([Validating tokens](/en/validating-tokens)); to call your API, send the access token as `Authorization: Bearer`.

## Keeping and refreshing tokens {#keeping-tokens}

- **Where:** the refresh token in the Keychain (`kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly`) or, on Android, encrypted with a key in the Android Keystore. The access token in memory. Never in plain preferences, files or logs.
- **When:** refresh when the access token expires or an API answers `401`, with `grant_type=refresh_token` ([Refreshing a token](/en/tokens#refreshing-a-token)). Each refresh returns a **new** refresh token: save it before using the new access token.
- **One at a time:** send one refresh for the whole app and let other calls wait for it. A refresh token used twice ends every token of that sign-in, except within 30 seconds, when the second use gets the same answer: a retry after a dropped connection is safe.
- **When it ends:** `invalid_grant` means the sign-in is over — signed out on the account page, the account blocked, or the refresh token expired. Delete the tokens and show the sign-in screen.

```kotlin
private val refreshing = Mutex()

suspend fun freshAccessToken(): String = refreshing.withLock {
    tokens.access?.takeIf { !it.expired } ?: run {
        val answer = api.form<Tokens>("/oauth2/token", mapOf(
            "grant_type" to "refresh_token",
            "refresh_token" to store.refreshToken(),
            "client_id" to CLIENT_ID,
        ))
        store.saveRefreshToken(answer.refreshToken)   // the old one is spent
        tokens = answer
        answer.accessToken
    }
}
```

## Signing out {#signing-out}

Revoke the refresh token ([Revoking a token](/en/tokens#revoking-a-token)), then delete what the app keeps. Revoking it ends its whole sign-in, and the session disappears from the person's account page.

```bash
curl -s https://auth.example.com/oauth2/revoke \
  -d token=REFRESH_TOKEN \
  -d token_type_hint=refresh_token \
  -d client_id=CLIENT_ID
```

## Before you release {#before-you-release}

- The redirect URI is your own scheme or a claimed https address, and nothing else is registered.
- **Accept development builds** is off.
- On the app's own screens: **App attestation** has run on `monitor` long enough for `native_attestations_total` to show real builds passing, then `required`; the Play app signing key's fingerprint is listed.
- Tokens are in the Keychain or Keystore, and refreshes are sent one at a time.
- Sign-out revokes the refresh token.
- Every request goes to `https://auth.example.com` over TLS; don't disable certificate checks in any build that ships.
