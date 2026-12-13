---
title: Вход в приложении
description: Как собственное мобильное или настольное приложение выполняет вход на своих экранах — пароль, коды по почте и телефону, социальные сети, двухэтапная проверка — и получает токены по сценарию входа из панели администратора.
section: auth
order: 5
icon: ri-smartphone-line
---

Обычно приложение отправляет человека на страницу входа в браузере и получает код на свой адрес перенаправления ([Токены](/ru/tokens)). **Вход в приложении** — для собственного приложения вашей организации, которое рисует свои экраны: вход, регистрация, забытый пароль, коды, «Продолжить с Google» — и обращается только к этому серверу. Под ними тот же вход:

- Приложение **начинает запрос авторизации** так, как его принимает `/oauth2/authorize`, с PKCE.
- Оно **проводит вход через JSON**: каждый вызов называет вход дескриптором, без cookie.
- Оно **получает код авторизации** в ответе вместо перенаправления и обменивает его на `POST /oauth2/token` со своим верификатором, как любое приложение. Токены обновления, `offline_access`, роли и сроки — те же, что у приложения.

> [!WARNING]
> Включайте это только для приложения, которое выпускает ваша организация. Кто рисует экран, тот видит введённый пароль, поэтому чужое приложение входит через браузер, где человек видит вашу страницу входа.

> [!TIP]
> Делаете приложение для iOS или Android? [Мобильные приложения](/ru/mobile-apps) проводят через всю интеграцию, обоими способами входа, на Swift и Kotlin.

## Как включить {#turning-it-on}

В панели администратора откройте приложение (**native** или **desktop**) → **Settings** → **Advanced**:

1. **Native sign-in** → включите **Sign in from the app’s own screens** (`native_sign_in` в `PATCH /api/v1/admin/applications/:id`).
2. **Sign-in page** → выберите **Login flow**. Сценарий решает всё, что может предложить приложение: способы входа (пароль, код по почте, телефон, социальные сети), регистрацию, сброс пароля, двухэтапную проверку, соглашения и согласие. Под переключателем перечислено, что разрешает выбранный сценарий.

Чтобы изменить то, что предлагает приложение, измените его сценарий — или сам сценарий на странице **Login flows**. Приложение читает сценарий в начале каждого входа, поэтому изменение доходит до него без нового выпуска. Выключение входа в приложении останавливает и уже начатые входы.

## Начало {#starting}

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

`POST /api/v1/native/start` проверяет запрос так же, как конечная точка авторизации — зарегистрированный адрес перенаправления, PKCE с S256, области, `resource` — и отвечает `201`:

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

Стройте экраны по `login`: предлагайте только перечисленные шаги, «Создать аккаунт» — только когда `login.allow_registration` и `application.allow_registration` оба истинны, «Забыли пароль?» — только при `allow_password_reset`. `request` называет этот вход во всех следующих вызовах; храните его только в памяти. Он действует 30 минут. Ошибка в запросе — ошибка OAuth, как у конечной точки токенов: `unauthorized_client` для приложения без входа в приложении, `invalid_request` для неверного адреса перенаправления или без PKCE, `attestation_failed`, когда приложение требует аттестации, а начало её не доказало (ниже).

## Доказательство, что это ваше приложение {#app-attestation}

Идентификатор клиента мобильного приложения открыт: любой может достать его из приложения и вызывать этот API из скрипта — например, перебирать утёкшие пароли. **Аттестация приложения** — это поручительство Apple или Google за каждое начало входа: оно идёт из вашего приложения, в том виде, в каком вы его опубликовали, на настоящем устройстве. Сервер сам проверяет их подписи, не обращаясь к Apple или Google.

| Платформа | Кто ручается                         | Что проверяется                                                                                                                                                                          |
| --------- | ------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| iOS       | App Attest (`DCAppAttestService`)    | Ключ, созданный в Secure Enclave и заверенный Apple для одного из **iOS app ID** приложения; затем каждое утверждение, подписанное им, с растущим счётчиком                              |
| Android   | Play Integrity (классический запрос) | Токен, расшифрованный и проверенный ключами из Play Console; nonce, время, указанный **пакет**, подписанный указанным **сертификатом**, известный Play, на устройстве с нужным вердиктом |

Настройка — в **Settings** → **Advanced** → **Native sign-in** (приложение типа **native**):

- **App attestation** (`app_attestation`): `off`; `monitor` — проверяет присланное и считает это в метрике `native_attestations_total`, но ничего не отклоняет; или `required` — отклоняет начало, которое себя не доказало. Сначала включите `monitor`, выпустите сборки с аттестацией и требуйте её, когда счётчики покажут, что пользуются именно ими.
- **Accept development builds** (`attestation_allows_development`): окружение разработки App Attest и сборки Android, которых Play не знает. Для выпущенного приложения выключено.
- С чем сверяются — **iOS app IDs** и **Android apps** в разделе Redirects (`ios_app_ids`, `android_apps`).
- Из Play Console, **App integrity** → **Manage response encryption**: **ключ расшифровки** (`play_integrity_decryption_key`; хранится зашифрованным и больше не показывается) и **ключ проверки** (`play_integrity_verification_key`). Наименьший **вердикт устройства** (`play_integrity_device_verdict`): `basic`, `device` (по умолчанию) или `strong`.

Каждое начало входа берёт новый вызов (challenge). Запросите его по идентификатору клиента приложения:

```bash
curl -s https://id.example.com/api/v1/native/challenge \
  -H 'Content-Type: application/json' \
  -d '{ "client_id": "…" }'
```

`POST /api/v1/native/challenge` отвечает `201` с вызовом, который действует 5 минут и тратится первым началом входа, которое его пришлёт, прошло оно проверку или нет. Если аттестация выключена, ответ говорит об этом и вызова не даёт:

```json
{ "challenge": "a3Bz…", "expires_at": "2026-12-13T12:05:00Z", "attestation": "required" }
```

Затем пришлите то, что дали Apple или Google, в `attestation` запроса `POST /api/v1/native/start`:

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

- **iOS, первый раз на устройстве:** создайте ключ (`generateKey`), аттестуйте его над SHA-256 вызова (`attestKey`) и пришлите `apple_key_id` с `apple_attestation`, оба в base64. Сохраните идентификатор ключа: ключ аттестуется один раз.
- **iOS, каждый следующий раз:** подпишите ключом SHA-256 нового вызова (`generateAssertion`) и пришлите `apple_key_id` с `apple_assertion`. Если ключ отклонён (приложение переустановили, или сервер забыл его после года без использования), создайте и аттестуйте новый.
- **Android:** запросите токен с вызовом в качестве nonce (`IntegrityManager.requestIntegrityToken`, классический запрос) и пришлите его как `play_integrity_token`. Стандартные запросы не принимаются: их токены может расшифровать только Google.

Аттестация защищает начало входа: все следующие вызовы называют вход дескриптором, который выдало это начало.

## Где сейчас вход {#where-a-sign-in-stands}

Каждый вызов, который может завершить вход, отвечает `200` с полем `status`:

| `status`                   | Что делает приложение                                                                                   |
| -------------------------- | ------------------------------------------------------------------------------------------------------- |
| `authorized`               | Обменивает `code` на `POST /oauth2/token`; сначала проверяет `state` и `iss`                            |
| `second_factor`            | Просит второй фактор, называя вход значением `second_factor` ([ниже](#two-step-verification))           |
| `agreements`               | Показывает `agreements.terms_url` и `agreements.privacy_url`, затем [отвечает](#agreements-and-consent) |
| `consent`                  | Показывает `consent.scopes`, затем [отвечает](#agreements-and-consent)                                  |
| `refused`                  | Останавливается: `error` и `error_description` — то, что принесло бы перенаправление (`access_denied`)  |
| `password_change_required` | Задаёт новый пароль с `reset_token` в `POST /api/v1/account/reset-password` и входит снова              |

```json
{ "status": "authorized", "code": "…", "state": "…", "iss": "https://id.example.com" }
```

Отказ раньше этого — неверный пароль, истёкший код — это проблема, как на странице входа ([Соглашения](/ru/conventions)): `invalid_credentials`, `code_invalid`, `password_not_offered` для способа, которого нет в сценарии, и `native_sign_in_off`, когда приложению больше нельзя входить на своих экранах.

## Способы входа {#ways-in}

| Способ          | Вызовы                                                                                                       |
| --------------- | ------------------------------------------------------------------------------------------------------------ |
| Пароль          | `POST /api/v1/native/password` с `request`, `email`, `password`                                              |
| Создать аккаунт | `POST /api/v1/native/register` с `request`, `email`, `password`, `first_name`, `last_name`, `accept_terms`   |
| Забытый пароль  | `POST /api/v1/native/forgot-password` с `request`, `email`, `language`                                       |
| Код по почте    | `POST /api/v1/native/email` с `request`, `email`; затем `POST /api/v1/native/email/code`                     |
|                 | Ещё один код: `POST /api/v1/native/email/resend` с `handle`                                                  |
| Код по телефону | `POST /api/v1/native/phone` с `request`, `phone`, `channel`; затем `POST /api/v1/native/phone/code`          |
|                 | Ещё один код: `POST /api/v1/native/phone/resend` с `handle`, `channel`                                       |
| Ключ доступа    | `POST /api/v1/native/passkey` с `request`; затем `POST /api/v1/native/passkey/finish` с `handle`, `response` |
| SDK провайдера  | `POST /api/v1/native/social/:slug` с `request`, `id_token` ([ниже](#social-providers))                       |

Вызовы с кодом принимают `handle`, который вернуло начало, введённый `code` и `accept_terms` для аккаунта, который создаёт код. Они отвечают и ограничиваются так же, как на странице входа: код уходит на любой адрес или номер, есть у него аккаунт или нет, а аккаунт ищется только после проверки кода.

```bash
curl -s https://id.example.com/api/v1/native/password \
  -H 'Content-Type: application/json' \
  -d '{"request": "…", "email": "ada@example.com", "password": "…"}'
```

Вызов забытого пароля отправляет по почте ссылку на страницу сброса. Чтобы завершить сброс в приложении, пусть приложение открывает эту ссылку (universal link или app link на `/reset-password`) и вызывает `GET /api/v1/account/reset-password` с `token` в запросе для проверки и `POST /api/v1/account/reset-password` с `token` и `password`, чтобы задать пароль; затем входит снова.

## Социальные сети {#social-providers}

Два способа для каждого провайдера из `providers`:

**В системном браузере**, для любого провайдера. Откройте `browser_url` в `ASWebAuthenticationSession` (iOS) или Custom Tab (Android). Человек входит у провайдера; браузер возвращается на адрес перенаправления приложения с `code`, `state` и `iss`, и приложение обменивает код, как выше. Второй фактор, соглашения или согласие спрашиваются в этом браузере по пути.

**Через SDK самого провайдера**, где `app_tokens` истинно (Google, Apple, Telegram). Передайте `app_nonce` в SDK как nonce, затем отдайте полученный ID-токен:

```bash
curl -s https://id.example.com/api/v1/native/social/google \
  -H 'Content-Type: application/json' \
  -d '{"request": "…", "id_token": "eyJ…"}'
```

Токен проверяется по опубликованным ключам провайдера, его издателю, nonce и идентификаторам клиентов провайдера в панели: веб-клиенту и **App client IDs** — идентификаторам клиентов iOS и Android у Google, bundle ID у Apple. Apple отдаёт имя только приложению и только в первый раз; передайте его как `first_name` и `last_name` — они используются, только если в токене имени нет. Привязка и регистрация следуют настройкам провайдера, как в браузере.

## Двухэтапная проверка {#two-step-verification}

Статус `second_factor` несёт дескриптор. `POST /api/v1/native/second-factor/options` с `second_factor` говорит, что может использовать человек (`methods` и запрос ключа доступа, если он есть). Ответьте через `POST /api/v1/native/second-factor` с `second_factor` и `code` (из приложения-аутентификатора или код восстановления) или ответом `passkey`.

Если сценарий требует второй фактор, которого у человека нет, `options` говорит `enrol`: настройте аутентификатор через `POST /api/v1/native/second-factor/authenticator` (он отвечает секретом и его адресом `otpauth://`) и `POST /api/v1/native/second-factor/authenticator/confirm` с первым `code`. Тогда ответ несёт `recovery_codes`, которые показываются один раз. `POST /api/v1/native/second-factor/leave` отказывается («Не сейчас») и отвечает `refused`.

## Соглашения и согласие {#agreements-and-consent}

Если в сценарии есть шаг Agreements или Consent, приложение показывает его на своём экране и отвечает через `POST /api/v1/native/agreements` или `POST /api/v1/native/consent` с `request` и `yes`. Ответить можно только на вход, который дошёл до этого шага. Отказ отвечает `refused`; данное согласие запоминается, как на странице согласия.

## Сессии и выход {#sessions-and-signing-out}

Каждый вход в приложении создаёт сессию человека без cookie: она видна среди его сессий на странице аккаунта и в панели, и её завершение завершает токены приложения. Приложение хранит свой вход в токене обновления; чтобы выйти, отзовите его через `POST /oauth2/revoke`.
