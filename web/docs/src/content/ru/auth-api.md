---
title: Auth API
description: Все endpoints auth API — шаги страниц входа, по cookie сессии человека у issuer.
section: reference
order: 2
icon: ri-login-box-line
---

По адресу issuer, под `https://auth.example.com/api/v1/auth`: то, что вызывают страницы входа, с cookie сессии человека там. JSON на входе и выходе; ошибки — [problem details](/ru/conventions#problem-details). Изменение с заголовком `Origin` должно приходить с origin самих страниц входа. Токены здесь не принимаются: собственный аккаунт вошедшего человека — это [My API](/ru/my-api).

## Организация и страница входа

Их читают страницы входа ещё до входа.

| Endpoint                                   | Что                                                                                       |
| ------------------------------------------ | ----------------------------------------------------------------------------------------- |
| `GET /api/v1/auth/organization`            | Название организации, контакты поддержки, ссылки на условия и политику конфиденциальности |
| `GET /api/v1/auth/organization/logo`       | Её логотип (PNG или JPEG) или `404 organization_logo_not_found`                           |
| `GET /api/v1/auth/languages`               | Языки, на которых доступны страницы, и язык по умолчанию                                  |
| `GET /api/v1/auth/languages/:code`         | Тексты страниц на одном языке                                                             |
| `GET /api/v1/auth/login-options`           | Что спрашивает вход — по сценарию приложения (`?request=<handle>`) или по умолчанию       |
| `GET /api/v1/auth/requests/:handle`        | Текущий вход: его приложение, `login_hint` и срок действия                                |
| `GET /api/v1/auth/applications/:client_id` | Публичные сведения о приложении: имя, логотип, ссылки                                     |
| `GET /api/v1/auth/social-providers`        | Доступные социальные провайдеры                                                           |
| `GET /api/v1/auth/sso`                     | Доступные кнопки корпоративного входа                                                     |
| `POST /api/v1/auth/sso/discover`           | `{"email"}`: провайдер удостоверений для домена адреса или `404 no_sso_connection`        |

## Вход

Каждый принимает handle входа как `request` (или `handle`), ставит cookie сессии по завершении и отвечает, [что делать дальше](/ru/sessions#what-a-sign-in-answers).

| Endpoint                                 | Тело                                                                      | Что                                                                         |
| ---------------------------------------- | ------------------------------------------------------------------------- | --------------------------------------------------------------------------- |
| `POST /api/v1/auth/login/start`          | `identifier`, `channel`, `request`                                        | Отправляет код на номер или адрес из одного поля ([ниже](#one-field))       |
| `POST /api/v1/auth/login/code`           | `handle`, `code`, `accept_terms`                                          | Подтверждает его: вход или создание аккаунта                                |
| `POST /api/v1/auth/login/code/resend`    | `handle`                                                                  | Новый код после паузы                                                       |
| `POST /api/v1/auth/login`                | `email`, `password`, `request`                                            | Вход по паролю                                                              |
| `POST /api/v1/auth/login/phone/code`     | `handle`, `code`, `accept_terms`                                          | Подтверждает номер                                                          |
| `POST /api/v1/auth/login/phone/resend`   | `handle`, `channel`                                                       | Новый код тем же или другим каналом                                         |
| `POST /api/v1/auth/login/passkey`        | `request`                                                                 | Параметры WebAuthn для входа по passkey и handle                            |
| `POST /api/v1/auth/login/passkey/finish` | `handle`, `response`                                                      | Ответ браузера                                                              |
| `POST /api/v1/auth/register`             | `email`, `password`, `first_name`, `last_name`, `accept_terms`, `request` | Создаёт аккаунт с паролем ([Регистрация](/ru/registration#with-a-password)) |

### Одно поле {#one-field}

`POST /api/v1/auth/login/start` принимает то, что человек ввёл в одно поле, — номер телефона или адрес почты — и сам определяет, что это: всё с `@` — адрес, всё остальное — номер в международном формате (пробелы, дефисы и скобки допустимы). На адрес код приходит письмом; на номер — через `channel` (`telegram` или `whatsapp`, из настроенных; если не указан — первый настроенный). Код отправляется только на номера из стран, которые разрешает панель.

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

Для адреса ответ — `{"kind": "email", "code": {…}}`. Ответ одинаков, есть аккаунт или нет; то, что не читается ни как номер, ни как адрес, — `400 identifier_invalid`. Затем код подтверждается через `…/login/code` (адрес) или `…/login/phone/code` (номер).

### Второй фактор

Для входа с ответом `{"second_factor": true}`; короткоживущая cookie, поставленная вместе с ним, указывает на этот вход.

| Endpoint                                                      | Что                                                                   |
| ------------------------------------------------------------- | --------------------------------------------------------------------- |
| `GET /api/v1/auth/login/second-factor`                        | Что можно использовать (`methods`) и нужно ли его настроить (`enrol`) |
| `POST /api/v1/auth/login/second-factor`                       | `{"code"}` (аутентификатор или код восстановления) или `{"passkey"}`  |
| `POST /api/v1/auth/login/second-factor/authenticator`         | Начинает настройку приложения-аутентификатора: секрет и QR URI        |
| `POST /api/v1/auth/login/second-factor/authenticator/confirm` | `{"code"}` из приложения: настроено, вход выполнен                    |
| `POST /api/v1/auth/login/second-factor/passkeys`              | Начинает создание passkey                                             |
| `POST /api/v1/auth/login/second-factor/passkeys/finish`       | `{"label", "response"}`: создан, вход выполнен                        |
| `POST /api/v1/auth/login/second-factor/leave`                 | Продолжить без него, если сценарий делает его необязательным          |

### Пароли и адреса

| Endpoint                            | Тело                                                                              | Что                                                                |
| ----------------------------------- | --------------------------------------------------------------------------------- | ------------------------------------------------------------------ |
| `POST /api/v1/auth/forgot-password` | `email`, `request`, `language`                                                    | Отправляет ссылку для сброса; отвечает одинаково для любого адреса |
| `GET /api/v1/auth/reset-password`   | `?token=`                                                                         | Действует ли ещё ссылка для сброса                                 |
| `POST /api/v1/auth/reset-password`  | `token`, `password`                                                               | Задаёт пароль; завершает все сессии и токены                       |
| `POST /api/v1/auth/verify-email`    | `token`, `password`, если ссылка его требует                                      | Подтверждает адрес по ссылке из письма                             |
| `POST /api/v1/auth/logout`          | `client_id`, `post_logout_redirect_uri`, `state`, `ui_locales`, все необязательны | Выход браузера; отвечает, куда идти                                |

## Вошедший здесь

Нужна cookie сессии.

| Endpoint              | Что                                                                                              |
| --------------------- | ------------------------------------------------------------------------------------------------ |
| `GET /api/v1/auth/me` | Кого приветствуют страницы: `id`, `username`, имена, `email`, `phone`; иначе `401 not_signed_in` |

### Шаги входа

Страницы, на которые провайдер отправляет браузер, пока выполняет вход в приложение.

| Endpoint                       | Что                                                                    |
| ------------------------------ | ---------------------------------------------------------------------- |
| `GET /api/v1/auth/consent`     | Что запрашивает приложение (`?request=`), для страницы согласия        |
| `POST /api/v1/auth/consent`    | `{"request", "yes"}`: человек разрешает (`true`) или отказывает        |
| `POST /api/v1/auth/agreements` | `{"accept_terms": true}`: человек принимает условия организации        |
| `GET /api/v1/auth/device`      | Вход устройства по `user_code`, введённому человеком                   |
| `POST /api/v1/auth/device`     | `{"user_code", "yes"}`: человек разрешает или запрещает устройство     |
| `POST /api/v1/auth/step-up`    | `{"user_code"}`: устройство требует более сильного входа, чем у сессии |
