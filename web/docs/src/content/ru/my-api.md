---
title: My API
description: Собственный аккаунт вошедшего человека — профиль, сессии, подключённые приложения и двухэтапная проверка — по bearer-токену, на отдельном listener.
section: reference
order: 3
icon: ri-account-circle-line
---

Под `/api/v1/my`, на отдельном listener (`ID_MY_ADDR`), до которого доходит только сервер приложения: его передаёт приложение аккаунта на `https://my.example.com`. Принимает **только bearer-токен** для My API (`urn:id:my-api`); cookie не читаются. JSON на входе и выходе; ошибки — [problem details](/ru/conventions#problem-details).

## Приложение аккаунта {#the-account-app}

Приложение аккаунта (`web/my`) — встроенное приложение `my`: оно входит у issuer, как любое веб-приложение, с кодом и PKCE, и хранит токены на своём сервере, в запечатанной cookie, которую браузер не может прочитать. Его токены действуют как человек в своём браузере, поэтому привязаны к сессии, в которой выполнен вход: как только она завершается — выход, блокировка, смена пароля, — они сразу перестают действовать, и приложение входит заново, что проходит без страницы, пока жива сессия у issuer. Приложение создаётся, получает redirect URI (`ID_MY_URL` + `/auth/callback`) и секрет (`ID_MY_CLIENT_SECRET`) и доступ к My API при каждом запуске; удалить его нельзя.

## С токеном {#with-a-token}

Другое приложение тоже может показывать и менять собственный аккаунт вошедшего человека:

1. Разрешите приложению **My API** (`urn:id:my-api`) со scope `my.read` и `my.write`, если оно что-то меняет.
2. При входе запросите `resource=urn:id:my-api` и эти scopes.
3. Вызывайте endpoints ниже с `Authorization: Bearer <token>` через свой сервер.

```bash
curl -s http://127.0.0.1:8081/api/v1/my/me -H "Authorization: Bearer $MY_TOKEN"
```

`GET` требует `my.read` или `my.write`; всё остальное — `my.write`, иначе ответ `403 my_scope_missing`. Отсутствующий, истёкший, отозванный или выданный для другого API токен — `401 my_token_refused`. Доступ проверяется заново при каждом вызове, поэтому отзыв scope действует сразу. Endpoints с отметкой _браузер_ доступны только приложению аккаунта: токен другого приложения получает `403 browser_session_required`.

## Endpoints

| Endpoint                                              | Scope   | Что                                                                                            |
| ----------------------------------------------------- | ------- | ---------------------------------------------------------------------------------------------- |
| `GET /api/v1/my/me`                                   | read    | Профиль: `id`, `email`, `username`, `phone`, имена, подтверждения, даты                        |
| `PATCH /api/v1/my/me`                                 | write   | `{"first_name", "last_name"}`                                                                  |
| `DELETE /api/v1/my/me`                                | write   | Удаляет аккаунт при `{"current_password"}`                                                     |
| `POST /api/v1/my/password`                            | write   | `{"current_password", "new_password"}`; завершает все сессии и токены, включая этот            |
| `POST /api/v1/my/email`                               | браузер | `{"email", "current_password"}`: начинает перенос аккаунта на другой адрес со ссылкой на новый |
| `GET /api/v1/my/sessions`                             | read    | Где человек вошёл                                                                              |
| `DELETE /api/v1/my/sessions/:id`                      | write   | Завершает одну сессию                                                                          |
| `GET /api/v1/my/connected-applications`               | read    | Приложения, у которых есть refresh token человека                                              |
| `DELETE /api/v1/my/connected-applications/:client_id` | write   | Отключает одно: его токены отзываются                                                          |

### Двухэтапная проверка

Всё — _браузер_: только приложение аккаунта меняет то, как человек входит.

| Endpoint                                         | Что                                                                   |
| ------------------------------------------------ | --------------------------------------------------------------------- |
| `GET /api/v1/my/two-step`                        | Факторы человека и сколько осталось кодов восстановления              |
| `POST /api/v1/my/two-step/authenticator`         | Начинает добавление приложения-аутентификатора                        |
| `POST /api/v1/my/two-step/authenticator/confirm` | `{"code"}`: добавлено; с первым фактором приходят коды восстановления |
| `POST /api/v1/my/two-step/passkeys`              | Начинает добавление passkey                                           |
| `POST /api/v1/my/two-step/passkeys/finish`       | `{"label", "response"}`: добавлен                                     |
| `DELETE /api/v1/my/two-step/factors/:id`         | Удаляет фактор                                                        |
| `POST /api/v1/my/two-step/recovery-codes`        | Новые коды восстановления; старые перестают действовать               |

О каждом новом факторе на почту аккаунта приходит письмо.
