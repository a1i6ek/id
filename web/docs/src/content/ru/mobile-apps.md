---
title: Мобильные приложения
description: Как подключить приложение для iOS или Android — регистрация, вход через системный браузер или на экранах самого приложения, App Attest и Play Integrity, вход через Google и Apple, хранение и обновление токенов, выход — с примерами на Swift и Kotlin.
section: auth
order: 6
icon: ri-apps-2-line
---

Это руководство проводит приложение для iOS или Android от нуля до входа, с кодом для обеих платформ. Войти можно двумя способами, остальная интеграция у них общая:

|                                         | Системный браузер                                                              | Экраны самого приложения                                                               |
| --------------------------------------- | ------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------- |
| Для кого                                | Любое приложение, в том числе любое стороннее                                  | Собственное приложение организации                                                     |
| Экраны входа                            | Страница входа в `ASWebAuthenticationSession` или Custom Tab                   | Рисует приложение, общаясь с сервером в JSON ([Вход в приложении](/ru/native-sign-in)) |
| Пароль                                  | Приложение его не видит                                                        | Вводится в приложении                                                                  |
| Сохранённые пароли и ключи доступа      | Браузера                                                                       | Самого приложения (associated domains)                                                 |
| Доказательство, что это ваше приложение | Не нужно: перенаправление приходит только в ваше приложение                    | App Attest и Play Integrity ([ниже](#proving-it-is-your-app))                          |
| Результат                               | Код, привязанный к PKCE-вызову приложения, обменивается в `POST /oauth2/token` | То же                                                                                  |

Начните с системного браузера, если продукту не нужны собственные экраны: ему не нужно ничего, кроме самого приложения в панели.

## Регистрация приложения {#registering-the-app}

В панели администратора: **Applications** → **New application** → **Mobile app** (профиль `native`). Затем в его **Settings**:

- **Redirects** → **Redirect URIs:** собственная схема, перевёрнутый домен, которым вы владеете (`com.example.shop:/callback`), или закреплённый https-адрес (Universal Links, App Links). Сравнивается точно. Разрабатывайте на development-сборке, будь то Expo, Flutter или нативное приложение: у неё собственная схема приложения. `exp://` Expo Go отклоняется: на него отвечает любое приложение, запущенное в Expo Go.
- **Sign-in** → **App builds** → **iOS app IDs:** `TEAMID.bundle.id`, по одному в строке (`ABCDE12345.com.example.shop`).
- **Sign-in** → **App builds** → **Android apps:** пакет, затем SHA-256-отпечаток каждого сертификата, которым он подписан: ключа подписи Play из Play Console и вашего ключа загрузки или отладки — для сборок, которые вы ставите сами.
- **Sign-in** → **Scopes:** приложение начинает с `openid profile phone email`; добавьте `offline_access`, чтобы получить refresh-токен и не выходить из аккаунта.

Приложение — публичный клиент: секрета у него нет, в endpoint токенов оно подтверждает себя только `client_id` и PKCE. iOS app IDs и Android apps публикуются и в `apple-app-site-association` и `assetlinks.json`, поэтому ключи доступа, сохранённые на страницах входа, работают в приложении.

## Настройки самого приложения {#app-configuration}

Приложение хранит свои настройки само, в своём проекте, как большинство приложений с собственными экранами входа; панель для него ничего не выгружает. Всё, что ему нужно от сервера, публично:

| Настройка      | Откуда                                                                                               |
| -------------- | ---------------------------------------------------------------------------------------------------- |
| Issuer         | `https://auth.example.com`, ровно как в токенах; остальное находится через discovery                 |
| Client ID      | **Applications** → приложение                                                                        |
| Redirect URI   | Один из его **Redirect URIs** с собственной схемой приложения, куда возвращается вход в браузере     |
| Scopes         | Разрешённые ему scopes или меньше                                                                    |
| Его API        | **Identifier** API, передаётся как `resource` в `POST /api/v1/native/start`; токен выдаётся для него |
| SDK провайдера | Собственные client ID приложения у провайдера и App Link Telegram из @BotFather → **Login Widget**   |

Что предлагает вход, в приложении не настраивается: `POST /api/v1/native/start` на каждом входе отвечает шагами сценария и его провайдерами, так что изменение в панели доходит до приложения без релиза.

Чтобы SDK провайдера входил прямо из приложения (окно аккаунтов Google, Sign in with Apple), перечислите собственные client ID приложения у провайдера в самом провайдере: **Social** → провайдер → **App client IDs** — iOS- и Android-клиенты OAuth Google или bundle ID Apple. Сервер принимает ID-токен только для веб-клиента провайдера или одного из них.

## Пара PKCE {#making-a-pkce-pair}

Каждый вход, любым способом, начинается с нового верификатора: 32 случайных байта в base64url, а его SHA-256 — вызов. Держите верификатор в памяти, пока не вернётся код.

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

## Вход через системный браузер {#system-browser}

Откройте endpoint авторизации ([Токены](/ru/tokens#authorization-code-with-pkce)) в системной сессии аутентификации и прочитайте код из перенаправления. На iOS:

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

На Android то же делает [AppAuth for Android](https://github.com/openid/AppAuth-Android) через Custom Tab: укажите в его конфигурации `https://auth.example.com/.well-known/openid-configuration` и зарегистрируйте схему перенаправления плейсхолдером манифеста `appAuthRedirectScheme`. Перед обменом кода проверьте `state` и `iss`, как выше.

## Вход на экранах приложения {#own-screens}

Включите для приложения **Sign in from the app’s own screens** ([Вход в приложении](/ru/native-sign-in#turning-it-on)). Каждый вход — короткий диалог: начните его, отправьте то, что ввёл человек, и следуйте `status`, пока он не станет `authorized`.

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

Ответы и остальные способы входа — коды по почте и телефону, регистрация, сброс пароля, соглашения и согласие — описаны во [Входе в приложении](/ru/native-sign-in#where-a-sign-in-stands). Неверный пароль — ответ с проблемой (`401`, `"code": "invalid_credentials"`): покажите его `detail`, он на языке человека.

> [!TIP]
> Рисуйте только то, что перечислено в `login` ответа на начало. Панель меняет сценарий, и приложение следует ему при следующем входе, без нового релиза.

## Доказательство, что это ваше приложение {#proving-it-is-your-app}

На экранах приложения установите **App attestation** в `monitor`, затем в `required` ([Доказательство, что это ваше приложение](/ru/native-sign-in#app-attestation)). Перед каждым началом запросите вызов и попросите платформу за него поручиться.

На iOS — App Attest (iOS 14 и новее, на устройстве: в симуляторе его нет). Аттестуйте ключ один раз на установку, храните его ID в Keychain, а дальше подписывайте им утверждения:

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

Если начало с утверждением отклонено с `attestation_failed`, забудьте ID ключа и один раз аттестуйте новый: приложение могли переустановить, или ключ не использовался год.

На Android — классический запрос Play Integrity, с вызовом в качестве nonce:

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

В Play Console, в разделе **App integrity**, включите **Manage response encryption** и скопируйте оба ключа в настройки приложения. Приложение, установленное не из Play, также вызывает `setCloudProjectNumber` у запроса.

## Вход через Google или Apple {#google-and-apple}

На экранах приложения SDK самого провайдера выполняет вход и отдаёт ID-токен, который приложение отправляет в `POST /api/v1/native/social/:slug`. `app_nonce` из ответа на начало передаётся в SDK как nonce без изменений, поэтому токен годится только для этого входа.

На Android — Credential Manager. Аудитория токена — **веб**-клиент, а его `azp` — Android-клиент:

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

На iOS — Sign in with Apple; токен из SDK Google принимается так же:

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

В панели перечислите клиентские ID провайдера в **App client IDs**: iOS- и Android-клиенты в Google, bundle ID приложения для Apple. Apple отдаёт имя только в первый раз и только приложению, поэтому приложение передаёт его дальше.

## Обмен кода {#exchanging-the-code}

Оба способа заканчиваются одинаково: `POST /oauth2/token` с кодом и верификатором, формой, без секрета.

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

В ответе — access-токен (по умолчанию на 10 минут), ID-токен и, с `offline_access`, refresh-токен. Если приложение читает ID-токен, проверьте подпись, издателя, аудиторию и `nonce` ([Проверка токенов](/ru/validating-tokens)); для вызова вашего API отправляйте access-токен как `Authorization: Bearer`.

## Хранение и обновление токенов {#keeping-tokens}

- **Где:** refresh-токен — в Keychain (`kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly`) или, на Android, зашифрованным ключом из Android Keystore. Access-токен — в памяти. Никогда в открытых настройках, файлах или логах.
- **Когда:** обновляйте, когда access-токен истёк или API ответил `401`, с `grant_type=refresh_token` ([Обновление токена](/ru/tokens#refreshing-a-token)). Каждое обновление возвращает **новый** refresh-токен: сохраните его до того, как использовать новый access-токен.
- **По одному:** отправляйте одно обновление на всё приложение, остальные вызовы пусть его ждут. Refresh-токен, использованный дважды, завершает все токены этого входа, кроме случая в пределах 30 секунд, когда второе использование получает тот же ответ: повтор после оборванного соединения безопасен.
- **Когда всё закончилось:** `invalid_grant` значит, что вход завершён — выход на странице аккаунта, блокировка или истёкший refresh-токен. Удалите токены и покажите экран входа.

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

## Выход {#signing-out}

Отзовите refresh-токен ([Отзыв токена](/ru/tokens#revoking-a-token)) и удалите то, что хранит приложение. Отзыв завершает весь вход, и сессия исчезает со страницы аккаунта человека.

```bash
curl -s https://auth.example.com/oauth2/revoke \
  -d token=REFRESH_TOKEN \
  -d token_type_hint=refresh_token \
  -d client_id=CLIENT_ID
```

## Перед релизом {#before-you-release}

- Redirect URI — ваша собственная схема или закреплённый https-адрес, и больше ничего не зарегистрировано.
- **Accept development builds** выключен.
- На экранах приложения: **App attestation** проработала в `monitor` достаточно, чтобы `native_attestations_total` показала, что настоящие сборки проходят, затем `required`; отпечаток ключа подписи Play указан.
- Токены — в Keychain или Keystore, обновления отправляются по одному.
- Выход отзывает refresh-токен.
- Все запросы идут на `https://auth.example.com` по TLS; не отключайте проверку сертификатов ни в одной выпускаемой сборке.
