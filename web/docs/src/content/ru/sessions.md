---
title: Сессии
description: Как люди и администраторы получают сессию, что за cookies, как вход проходит шаг за шагом и как выйти.
section: auth
order: 2
icon: ri-user-follow-line
---

**Сессия** — это браузер, в котором выполнен вход. Их два вида, намеренно разделённых: вход в приложение никогда не даёт входа в панель администратора.

| Сессия         | Создаётся                      | Cookie (по https)        | Cookie (http, разработка) | Используется             |
| -------------- | ------------------------------ | ------------------------ | ------------------------- | ------------------------ |
| Человека       | Страницами входа               | `__Host-id_user_session` | `id_user_session`         | Auth API, single sign-on |
| Администратора | Входом в панель администратора | `__Host-id_session`      | `id_session`              | API администрирования    |

Обе cookie — `HttpOnly`, `SameSite=Lax`, а по https — `Secure` с префиксом `__Host-`, поэтому ни скрипт, ни соседний поддомен не могут их прочитать или подменить. Сессии хранятся как хеши и читаются из базы данных при каждом запросе: завершение сессии действует сразу.

> [!NOTE]
> **Ваше приложение эти cookies не использует.** Оно получает _токены_ через провайдер ([Получение токена](/ru/tokens)) и ведёт собственную сессию. Ниже описано, чем пользуются страницы входа и панель администратора, — для скриптов, тестов и тех, кто делает собственные страницы.

## Сессия человека

### Как вход попадает на страницы {#how-a-sign-in-reaches-the-pages}

1. Ваше приложение отправляет браузер на `/oauth2/authorize`.
2. Если сессии нет, провайдер проверяет запрос, сохраняет его под **handle** и отправляет браузер на страницу входа. Запрос, переданный в URL, показывается там в проверенном виде: сначала стандартные параметры, handle последним; `state`, `nonce` и PKCE challenge не показываются:

   ```text
   https://auth.example.com/login?response_type=code&client_id=<id>&redirect_uri=<uri>&scope=<scopes>&resource=<api>&request=<handle>
   ```

   Отправленный заранее запрос ([PAR](/ru/provider-endpoints#postoauth2par)) показывает только handle: `https://auth.example.com/login?request=<handle>`. Страницы читают только `request`: остальное показано для читающего, и его правка ничего не меняет.

3. Страница узнаёт, что спрашивать (`GET /api/v1/auth/login-options`), и имя приложения (`GET /api/v1/auth/requests/:handle`).
4. Человек входит через auth API (ниже). Каждый шаг отвечает, куда идти дальше.
5. После входа `redirect_to` из ответа ведёт обратно на `/oauth2/authorize`, который теперь находит сессию и перенаправляет в приложение с кодом.

Каждый endpoint входа принимает handle как `request`. Без него человек входит только на страницу своего аккаунта.

### Кодом на номер или адрес (по умолчанию)

На странице входа для них одно поле; сервер сам определяет, что введено ([Одно поле](/ru/auth-api#one-field)).

```bash
# 1. Отправить код. Ответ одинаков, есть у адреса аккаунт или нет.
curl -s https://auth.example.com/api/v1/auth/login/start \
  -H 'Content-Type: application/json' -c cookies.txt \
  -d '{"identifier": "ada@example.com", "request": "'"$HANDLE"'"}'
```

```json
{
	"kind": "email",
	"code": {
		"handle": "c0de…",
		"email": "ada@example.com",
		"expires_at": "2026-12-10T10:15:00Z",
		"resend_after": 60
	}
}
```

```bash
# 2. Подтвердить. Новый адрес здесь же создаёт аккаунт (accept_terms, если сценарий требует).
curl -s https://auth.example.com/api/v1/auth/login/code \
  -H 'Content-Type: application/json' -b cookies.txt -c cookies.txt \
  -d '{"handle": "c0de…", "code": "482913", "accept_terms": true}'
```

`POST /api/v1/auth/login/code/resend` с `{"handle"}` отправляет новый код, не раньше чем через `resend_after` секунд.

> [!TIP]
> На машине разработчика (`make dev`, с `MODE=dev` в `.env`) каждый код по почте и телефону — `000000`, ничего не отправляется (код на телефон — только через включённый канал), а `resend_after` равен `0`. Неверный код по-прежнему отклоняется, и каждый код действует один раз. Сервер не запускается в этом режиме по адресу, который не принадлежит самой машине, поэтому в production коды всегда настоящие.

### Паролем

```bash
curl -s https://auth.example.com/api/v1/auth/login \
  -H 'Content-Type: application/json' -c cookies.txt \
  -d '{"email": "ada@example.com", "password": "correct horse battery staple", "request": "'"$HANDLE"'"}'
```

Неверный адрес и неверный пароль отвечают одинаково (`invalid_credentials`), а проверка неизвестного адреса занимает столько же времени, сколько известного.

Номер — так же, с каналом, которым отправить код:

```bash
curl -s https://auth.example.com/api/v1/auth/login/start \
  -H 'Content-Type: application/json' -c cookies.txt \
  -d '{"identifier": "+996 555 123 456", "channel": "telegram", "request": "'"$HANDLE"'"}'
```

`channel` — `telegram` или `whatsapp`, из тех, что настроены. Затем `POST /api/v1/auth/login/phone/code` с `{"handle", "code"}`, как для кода по почте; `POST /api/v1/auth/login/phone/resend` принимает `{"handle", "channel"}`. Код отправляется только на номера из стран, разрешённых в панели.

### Passkey

`POST /api/v1/auth/login/passkey` возвращает параметры WebAuthn и handle; передайте параметры в `navigator.credentials.get()` и отправьте его ответ на `POST /api/v1/auth/login/passkey/finish` как `{"handle", "response"}`.

### Что отвечает вход {#what-a-sign-in-answers}

Каждый способ входа отвечает в одной форме и ставит cookie сессии, когда вход завершён:

| Ответ                                                    | Значит                                                                                          |
| -------------------------------------------------------- | ----------------------------------------------------------------------------------------------- |
| `{"redirect_to": "…"}`                                   | Вход выполнен. Отправьте браузер туда (обратно на `/oauth2/authorize` или на страницу аккаунта) |
| `{}`                                                     | Вход выполнен, идти некуда (нет `request`)                                                      |
| `{"second_factor": true}`                                | Сценарий требует второй фактор; короткоживущая cookie указывает на этот вход                    |
| `{"password_change_required": true, "reset_token": "…"}` | Временный пароль: задайте новый через `POST /api/v1/auth/reset-password`                        |
| `{"recovery_codes": […]}`                                | Приходят один раз, если второй фактор настроен во время входа. Покажите их человеку             |

### Второй фактор

Если ответ — `{"second_factor": true}`:

```bash
curl -s https://auth.example.com/api/v1/auth/login/second-factor -b cookies.txt
# {"second_factor": {"methods": ["totp", "passkey"], "expires_at": "…", "enrol": false, …}}

curl -s https://auth.example.com/api/v1/auth/login/second-factor \
  -H 'Content-Type: application/json' -b cookies.txt -c cookies.txt \
  -d '{"code": "123456"}'
```

`code` — код из приложения-аутентификатора или код восстановления; passkey отправляется как `{"passkey": <ответ браузера>}`. Если сценарий требует второй фактор, а у человека его нет, он настраивается здесь же: `POST /api/v1/auth/login/second-factor/authenticator`, затем `…/authenticator/confirm` с `{"code"}`, или `…/passkeys`, затем `…/passkeys/finish`. Если сценарий делает его необязательным, `POST /api/v1/auth/login/second-factor/leave` продолжает без него.

### Использование сессии

Cookie — это сессия у issuer: она впускает человека в каждое приложение без повторного входа, а страницы входа читают, кто это:

```bash
curl -s https://auth.example.com/api/v1/auth/me -b cookies.txt
```

```json
{
	"user": {
		"id": "4b2f8f0e-6d5c-4a8e-9a57-1d2f5f0b9c11",
		"username": "ada",
		"first_name": "Ada",
		"last_name": "Lovelace",
		"email": "ada@example.com",
		"phone": ""
	}
}
```

Без сессии ответ `401 not_signed_in`; для заблокированного человека — один раз `account_blocked`, и cookie удаляется.

> [!TIP]
> Собственный аккаунт человека — профиль, где выполнен вход, двухэтапная проверка — это [My API](/ru/my-api), который принимает токен и никогда не эту cookie. Приложение аккаунта на `https://my.example.com` входит здесь, как любое приложение, и вызывает его.

### Выход {#signing-out}

Из приложения отправьте браузер на endpoint выхода:

```http
GET https://auth.example.com/oauth2/logout
  ?id_token_hint=eyJ…
  &post_logout_redirect_uri=https%3A%2F%2Fshop.example.com%2F
  &state=…
```

- С `id_token_hint` человек выходит сразу и попадает на `post_logout_redirect_uri` (он должен быть зарегистрирован).
- Без него страницы входа сначала спрашивают. `logout_hint`, указывающий на другого человека, никого не выводит.
- Каждое приложение, в которое был выполнен вход этой сессией и у которого есть `backchannel_logout_uri`, получает уведомление от сервера к серверу ([Проверка токенов](/ru/validating-tokens#being-told-of-a-logout)).

Сами страницы входа выполняют выход через `POST /api/v1/auth/logout`. Приложение аккаунта выходит, отзывая свой refresh token и отправляя браузер на `/oauth2/logout` со своим ID token.

## Сессия администратора {#an-administrators-session}

Панель администратора выполняет вход через API администрирования по своему адресу.

### 1. Вход

```bash
curl -s https://admin.example.com/api/v1/admin/auth/login \
  -H 'Content-Type: application/json' -c admin.txt \
  -d '{"username": "admin@example.com", "password": "…"}'
```

| Ответ                | Далее                                                                                                                           |
| -------------------- | ------------------------------------------------------------------------------------------------------------------------------- |
| `{"admin": {…}}`     | Вход выполнен                                                                                                                   |
| `{"next": "mfa"}`    | Отправьте второй фактор (шаг 2)                                                                                                 |
| `{"next": "enroll"}` | Второй фактор обязателен, а у администратора его нет: сначала настройте (`POST /api/v1/admin/mfa/totp`, затем `…/totp/confirm`) |

Неверное имя пользователя или пароль отвечают одинаково: `401 admin_wrong_credentials`.

### 2. Второй фактор

```bash
curl -s https://admin.example.com/api/v1/admin/auth/mfa \
  -H 'Content-Type: application/json' -b admin.txt -c admin.txt \
  -d '{"code": "123456"}'
```

После второго фактора токен сессии заменяется: сохраните новую cookie. `POST /api/v1/admin/auth/mfa/passkey` начинает вход по passkey.

### 3. Использование и проверка

```bash
curl -s https://admin.example.com/api/v1/admin/auth/session -b admin.txt
# {"state": "signed_in", "mfa_required": true}

curl -s https://admin.example.com/api/v1/admin/me -b admin.txt
```

`state` — `none`, `mfa`, `enroll` или `signed_in`. `GET /api/v1/admin/me` возвращает администратора с его ролями и правами ([Роли](/ru/roles#administrator-roles)). Администратор, долго бездействующий, выходит из системы.

### 4. Выход

`POST /api/v1/admin/auth/logout` завершает эту сессию. `GET /api/v1/admin/sessions` показывает сессии администратора, `DELETE /api/v1/admin/sessions/:id` завершает одну, `DELETE /api/v1/admin/sessions` — все остальные.

> [!WARNING]
> Программа, управляющая сервером, не должна входить как человек. Дайте ей приложение `machine` и токен для Admin API: [Admin API из программы](/ru/admin-api).
