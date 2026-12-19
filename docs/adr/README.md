# Architecture decision records

One file per significant decision, numbered in the order they were taken:
`NNNN-short-name.md`. A record is never rewritten once accepted; a later
decision that changes it is a new record that says which one it supersedes,
and the old one's status says "Superseded by NNNN".

Each record has four parts:

- **Context**: what forces the decision; the facts, not the answer.
- **Decision**: what was decided, in the active voice.
- **Alternatives rejected**: each with the reason.
- **Consequences**: what becomes easier, what becomes harder, what is now owed.

| Record                                                                                                         | Status                                                                     |
| -------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------- |
| [0001 Scope](0001-scope.md)                                                                                    | Proposed                                                                   |
| [0002 `cmd/` and `internal/`](0002-cmd-and-internal.md)                                                        | Accepted                                                                   |
| [0003 Split `internal/oidc`](0003-split-oidc.md)                                                               | Accepted                                                                   |
| [0004 Keep `store` and `model` whole](0004-store-and-model.md)                                                 | Accepted                                                                   |
| [0005 Client profiles](0005-client-profiles.md)                                                                | Accepted; `machine` superseded by 0012                                     |
| [0006 No mutual TLS client authentication](0006-no-mtls.md)                                                    | Accepted                                                                   |
| [0007 Rotating `AUTH_SECRET_KEY`](0007-secret-key-versioning.md)                                               | Accepted                                                                   |
| [0008 Durable back-channel logout, and none on expiry](0008-durable-backchannel-logout.md)                     | Accepted                                                                   |
| [0009 Depending on `crewjam/saml`, and the way out](0009-crewjam-saml.md)                                      | Accepted                                                                   |
| [0010 The passkey RP ID, chosen once](0010-passkey-rp-id.md)                                                   | Accepted                                                                   |
| [0011 The HTTP API's description, and its versions](0011-api-versioning.md)                                    | Accepted; its description superseded by 0018                               |
| [0012 Secrets for servers, origins for browsers](0012-secrets-for-servers-origins-for-browsers.md)             | Accepted; the `machine` default changed by 0013                            |
| [0013 Applications from a name and a callback](0013-applications-from-a-name-and-a-callback.md)                | Accepted; its DPoP rules superseded by 0014, its `machine` default by 0015 |
| [0014 Bearer tokens only](0014-bearer-tokens-only.md)                                                          | Accepted                                                                   |
| [0015 A secret for a new machine](0015-a-secret-for-a-new-machine.md)                                          | Accepted                                                                   |
| [0016 One port for every API](0016-one-port.md)                                                                | Superseded by 0030                                                         |
| [0017 The API description in JSON pieces](0017-json-description.md)                                            | Superseded by 0018                                                         |
| [0018 No API description](0018-no-api-description.md)                                                          | Accepted; its "no `web/docs`" superseded by 0024                           |
| [0019 Russian and Kyrgyz ship with the sign-in pages](0019-shipped-languages.md)                               | Accepted                                                                   |
| [0020 Prometheus metrics, on a listener of their own](0020-prometheus-metrics.md)                              | Accepted                                                                   |
| [0021 One schema for v0.0.1](0021-schema-for-v0.0.1.md)                                                        | Accepted; the setup's file and its never-edited rule changed by 0022       |
| [0022 The schema in Go, folded once more before release](0022-schema-in-go.md)                                 | Accepted; its fold marker changed by 0023                                  |
| [0023 The emailed-code sign-in folded into the setup](0023-emailed-code-folded-into-the-setup.md)              | Accepted; its fold marker changed by 0025                                  |
| [0024 Hand-written API documentation](0024-hand-written-api-docs.md)                                           | Superseded by 0034                                                         |
| [0025 Social accounts without an address folded into the setup](0025-social-accounts-folded-into-the-setup.md) | Accepted; its fold marker changed by 0029                                  |
| [0027 Native sign-in from an app's own screens](0027-native-sign-in.md)                                        | Accepted                                                                   |
| [0028 A mobile app keeps its own configuration](0028-a-mobile-app-keeps-its-own-configuration.md)              | Accepted                                                                   |
| [0029 Native sign-in folded into the setup](0029-native-sign-in-folded-into-the-setup.md)                      | Accepted                                                                   |
| [0030 A listener for each API](0030-a-listener-per-api.md)                                                     | Accepted                                                                   |
| [0031 The account app is a client of the issuer](0031-the-account-app-is-a-client-of-the-issuer.md)            | Accepted                                                                   |
| [0032 One field for a number or an address](0032-one-field-for-a-number-or-an-address.md)                      | Accepted                                                                   |
| [0033 Handlers grouped by the site that serves them](0033-handlers-grouped-by-site.md)                         | Accepted                                                                   |
| [0034 No API documentation app](0034-no-api-documentation-app.md)                                             | Accepted                                                                   |
