# Changelog

All notable changes to **reghelp-client-go** will be documented in this file.
The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/);
the project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.6.3] - 2026-12-14

### Documentation

- Reception works on Android (FCM) as well as iOS (APNs); every place that said
  it was being rolled out now says it works.
- On Android the registration key is mandatory, so an encrypted body is the
  normal case there; `PushType` is empty on FCM and `MessageID` is hex only on
  APNs.

### Changed

- Default User-Agent is now `reghelp-client-go/1.6.3`. No other code changed.

## [1.6.2] - 2026-12-14

### Documentation

- Reception works on Android (FCM) as well, not "is being rolled out": a real
  Telegram notification reached an Android push task and came back through
  `GET /push/getPushes` on 13.12.2026. The caveat that stays is the one that
  always mattered -- a window does not open for every task even within one
  platform, so check `Listened()` before waiting on a code.
- An encrypted FCM body has two keys, not one. Next to Telegram's ciphertext in
  `p`, Google adds `google.c.sender.id` of its own. Said where the field is
  described, not only in this file.
- `ReceivedPush.PushType` is 0 on FCM always, since the field is an APNs one.

No code changed in this release; the user agent carries the new version.

## [1.6.1] - 2026-12-14

### Documentation

- Say what decides whether a received push is readable. `account.registerDevice`
  takes a `secret`: register the token without one, as plain APNs
  (`token_type=1`) allows, and Telegram sends the alert in the clear with the
  code in `aps.alert`; register it with a 256-byte key -- mandatory for FCM
  (`token_type=2`) and VoIP (`token_type=9`), and always present in the official
  clients -- and Telegram encrypts the body: the ciphertext arrives in a `p`
  field, next to whatever the transport adds of its own (`google.c.sender.id` on
  FCM). We never see that key and cannot decrypt for you. A readable alert is a
  property of the registration, not of the platform.
- `ReceivedPush.PushType` is an APNs field and is absent on FCM; `MessageID` is
  hex on APNs and the transport's own id on FCM.
- README links the endpoint reference at
  <https://reghelp.net/api-docs#push-getpushes>.

### Changed

- Default User-Agent is now `reghelp-client-go/1.6.1`. No other code changed.

## [1.6.0] - 2026-12-13

### Added

- `GetPushes(ctx, taskID)` reads the notifications received on an issued push
  token from `GET /push/getPushes`, and `WaitForPush(ctx, taskID, timeout,
  pollInterval)` polls it until a notification arrives or reception ends. Both
  are free: the paid result of a push task is the token, and these calls never
  change the task, charge or refund -- unlike `GetPushStatus`, which may still
  run a stale-timeout refund.
- Types `PushListResponse` and `ReceivedPush`, with `Listened()`, `Finished()`
  and `Dropped()` for the three questions a caller actually has: was anything
  listening, can anything still arrive, and how many bodies were pushed out
  past the stored limit.

### Changed

- A 503 on `/push/getPushes` is now repeated like one on a `getStatus` read:
  both are GET reads that write nothing, so a failed read is not a lost
  request. Before this, a 503 there surfaced at once and ended a wait.
- `PushStatusResponse` is unchanged: notifications never appear on
  `/push/getStatus`.
- Default User-Agent is now `reghelp-client-go/1.6.0`.

### Notes

- Reception works on iOS (APNs) and is being rolled out on Android (FCM). A
  window does not open for every task even within one platform, so
  `PushesUntil` can be nil -- that is a normal answer, and `Listened()` is the
  method to check before waiting on a verification code.

## [1.5.0] - 2026-12-03

### Removed

- The Cloudflare Turnstile service is closed. Removed `GetTurnstileToken`,
  `GetTurnstileStatus`, `TurnstileRequest`, `TurnstileStatusResponse` and
  `ServiceTurnstile`; `WaitForResult` with the service name `"turnstile"` now
  returns an `INVALID_PARAM` error. The API has answered these calls with
  HTTP 503 since 2025-12 and is dropping the endpoints.
- The Turnstile section and mentions in README and the package doc.

### Changed

- Updated the default User-Agent to `reghelp-client-go/1.5.0`.

## [1.4.0] - 2026-11-22

### Changed

- `Get*Status` calls repeat the request on a temporary HTTP 503 (up to
  `WithMaxRetries`, waiting for the server's `Retry-After` when sent, capped at
  30 s). A disabled service and maintenance mode are not repeated; requests
  other than `getStatus` are not repeated on 503.
- `WaitForResult` no longer gives the task up on a temporary 503: it keeps
  polling until its own deadline. A single poll, including its retries, is cut
  off at that deadline. A timeout that follows a 503 wraps `ErrTimeout` with
  the last status-read error: match it with `errors.Is`.

### Added

- `ErrUnavailable` sentinel and `Error.RetryAfter` for a temporary HTTP 503 on
  a status poll. Such an error still matches `ErrExternalService` when the
  server sends `EXTERNAL_ERROR`. A 503 on a task-creating request is not
  `ErrUnavailable`: it does not prove the task was not created.
- Updated the default User-Agent to `reghelp-client-go/1.4.0`.

## [1.3.0] - 2026-09-10

### Added

- `Client.GetEmailStock(ctx, appName, emailType)` for `GET /email/getStock`.
- `EmailStockResponse` with canonical app code, nonnegative count and UTC
  observation time. Reading stock creates no task, reservation or charge.
- English/Russian README examples and versioned upgrade instructions.

### Fixed

- Recognize `UPSTREAM_ERROR` with `errors.Is(err, ErrExternalService)`, preserving
  the original error code and compatibility with `EXTERNAL_ERROR`.
- Reject incomplete or invalid stock responses instead of reporting a false zero.
- Updated the default User-Agent to `reghelp-client-go/1.3.0`.

## [1.1.2] - 2026-05-20

### Changed

- Docs: rebranded the attestation skill from "WhatsApp Key Attestation"
  to "Android Key Attestation". The flow has always been generic across
  any package — the WhatsApp framing in the docstring was misleading.
  No code or wire-format changes; safe drop-in upgrade.

## [1.1.1] - 2026-05-20

### Removed

- `Client.PostAttestationFeedback` + `AttestationFeedbackRequest` —
  downstream verdict relay was deemed unnecessary for the public API
  surface. Internal canary reporting still happens at the
  attestation-server layer based on its own CRL checks.

## [1.1.0] - 2026-05-20

### Added

- New skill **`attestation`** — WhatsApp Key Attestation cert chains via
  `Client.GetAttestationToken` + `Client.GetAttestationStatus`.
  Backward-compatible additive change.

  ```go
  task, err := c.GetAttestationToken(ctx, reghelp.AttestationTokenRequest{
      AuthKey: challengeBase64,
  })
  if err != nil { return err }
  result, err := c.WaitForResult(ctx, reghelp.ServiceAttestation, task.ID, 60*time.Second, 2*time.Second)
  if err != nil { return err }
  st := result.(*reghelp.AttestationStatusResponse)
  certChainDERB64 := st.Authorization
  leafKeyB64      := st.LeafPrivateKeyB64
  keyboxID        := st.KeyboxDeviceID
  ```

- `AttestationStatusResponse`, `AttestationTokenRequest`,
  `ServiceAttestation`.

### Changed

- `Client.do()` is now a thin wrapper around `doMethod()` (internal).

## [1.0.0] - 2026-05-20

First public release. Feature parity with Python SDK
[`reghelp_client`](https://github.com/REGHELPNET/reghelp_client) v1.4.0.

### Added
- `Client` with functional options (`WithBaseURL`, `WithHTTPClient`,
  `WithTimeout`, `WithMaxRetries`, `WithRetryDelay`, `WithUserAgent`).
- Push token API (`GetPushToken`, `GetPushStatus`, `SetPushStatus` with refund
  envelope handling for `NOSMS` / `FLOOD` / `BANNED` / `2FA`).
- VoIP push token API (`GetVoIPToken`, `GetVoIPStatus`) — required alongside
  APNS on iOS Telegram registrations.
- Email API (`GetEmail`, `GetEmailStatus`) — iCloud Hide My Email & Gmail OAuth.
- Play Integrity API (`GetIntegrityToken`, `GetIntegrityStatus`) — Classic
  (`MEETS_STRONG_INTEGRITY`) and Standard / Express
  (`MEETS_DEVICE_INTEGRITY`) flows with mandatory `AppVersionCode` validation
  (Key API v2026-05).
- Mobile reCAPTCHA API (`GetRecaptchaMobileToken`, `GetRecaptchaMobileStatus`)
  with optional `ProxyConfig` per request.
- Cloudflare Turnstile API (`GetTurnstileToken`, `GetTurnstileStatus`).
- Balance API (`GetBalance`).
- Health check (`HealthCheck`) — no auth required.
- `WaitForResult` polling helper across all services with timeout and
  cancellation via `context.Context`.
- Typed errors via sentinel values (`ErrUnauthorized`, `ErrRateLimit`,
  `ErrServiceDisabled`, `ErrMaintenance`, `ErrTaskNotFound`,
  `ErrInvalidParameter`, `ErrExternalService`, `ErrTimeout`, `ErrNetwork`,
  `ErrInvalidJSONResult`) usable with `errors.Is` / `errors.As`. Underlying
  `*reghelp.Error` carries HTTP status, server `id`, message, and raw envelope.
- Automatic retry on HTTP 429 and transport errors with exponential back-off
  plus jitter (configurable via `WithMaxRetries` / `WithRetryDelay`).
- Bilingual EN + RU README with API matrix mapping Go ↔ Python method names.
- Comprehensive `httptest`-based unit suite (parameter forwarding, error
  envelope translation, retry-on-429, polling deadlines, Integrity flow
  selection, proxy injection, recoverable refund envelope).
- `examples/basic` end-to-end sample driven by `REGHELP_API_KEY` env var.

### Notes
- Stdlib only — no transitive Go module dependencies.
- Targets Go 1.22+ (uses `errors.Is` and modern `net/http`).
- MIT License preserved from upstream Python SDK.
