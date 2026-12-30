# Changelog

All notable changes to **reghelp-client-go** will be documented in this file.
The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/);
the project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.11.0] - 2026-12-31

### Added

- `TaskStatusTimeout` (`"timeout"`): the final status of an email task whose
  verification code did not arrive in time. `Message` is `"TIMEOUT"`. Handle it
  the same way as `TaskStatusError`. Other services do not report this status.

### Fixed

- `TaskStatus.IsTerminal()` now reports `true` for `timeout`. `WaitForResult`
  kept polling an email task with this status until its own deadline and then
  returned `ErrTimeout`; it now returns the response at once, as it does for
  `error`.

### Changed

- Default User-Agent is now `reghelp-client-go/1.11.0`.

### Upgrade note

- Code that compares `Status` only with `TaskStatusDone` and `TaskStatusError`
  should include `TaskStatusTimeout`, or use `IsTerminal()`. An email task
  whose code did not arrive in time can end with either `timeout` or `error`;
  `Message` is `"TIMEOUT"` in both.

## [1.10.0] - 2026-12-24

### Added

- Six universal Registrar methods under `/registrar`, with one
  `RegistrarSessionID` shared by Play Integrity and Key Attestation for any
  connected app. Standard sends `requestHash` (or `nonce`); Classic sends
  `nonce`. App version, reference, webhook and idempotency key are optional.
- `UniversalAttestationTokenRequest.Enc` forwards up to 16,384 Base64
  characters; `GetUniversalAttestationStatus` exposes the resulting `Sign`.

### Verified

- Universal and existing WhatsApp attestation methods preserve an
  8,192-character `Enc` and parse `Sign` from `getStatus`.
- Existing provider-scoped Registrar methods remain available.

### Changed

- Default User-Agent is now `reghelp-client-go/1.10.0`.

## [1.9.0] - 2026-12-14

### Added

- `RegistrarBindingResponse.LeaseUntil`: when the session's hold on its device
  profile expires, as an ISO-8601 time. Every call on the session extends it.
- `RegistrarBindingResponse.KeyboxDeviceID`, which the binding response carries
  next to the profile.

### Fixed

- `GetBoundAttestationToken` no longer requires `APKSignatureSha256`: the API
  fills it in for the application's current release when it is omitted.
- `GetBoundIntegrityToken` rejects an unknown `TokenType` with an error
  matching `ErrInvalidParameter`, as `GetIntegrityToken` does. It used to drop
  the value silently.

### Documentation

- The README explains the one device profile a registrar session pins: both the
  Play Integrity tokens and the Key Attestation chains of that session are
  issued for it, which call pins it, that `GetBoundAttestationToken` answers
  HTTP 409 `PROFILE_NOT_BOUND` without one, what `DeviceProfile` carries, and
  what `PROFILE_MISMATCH` means.
- `GetAttestationToken` is documented as standalone: its chain comes from the
  API's defaults, not from a device profile of yours.
- The README no longer promises `Provider` and `AppName` on a binding response:
  the API does not send them.

### Changed

- Default User-Agent is now `reghelp-client-go/1.9.0`.

## [1.8.0] - 2026-12-14

### Added

- `IntegrityTokenRequest.AndroidSDK` optionally selects an Android API level
  (1..100) and sends `androidSdk`. Zero retains the default profile selection.
  The API returns HTTP 409 `INTEGRITY_SDK_UNAVAILABLE` when no matching
  Integrity profile is available.

### Changed

- Default User-Agent is now `reghelp-client-go/1.8.0`.

## [1.7.0] - 2026-12-14

### Added

- `errors.Is(err, reghelp.ErrNetwork)` now matches an `*Error` with
  `Code == "NETWORK"`: the connection failed or no response arrived, after all
  retries. Checks on `Code` keep working.
- `BoundAttestationStatusResponse.RebindRequired` (`rebind_required` in the
  response; the older `rebindRequired` is read too): the attestation key bound
  to the session is no longer available, and the next attestation task in the
  session gets a new key and a different `KeyboxDeviceID`.

### Fixed

- `WithTimeout` works in any order with `WithHTTPClient`; placed before it,
  the timeout used to be lost. The timeout is applied after all options, and
  the `*http.Client` passed to `WithHTTPClient` is no longer modified.
- Network errors no longer carry the API key. `net/http` puts the request URL,
  with the `apiKey` parameter, into its errors; the client now replaces the key
  with `REDACTED` in `err.Error()`, `Message` and `Cause`. `errors.Is` and
  `errors.As` still reach the underlying error. Other query parameters, such
  as the reCAPTCHA proxy password, are left as they are.
- `ProxyConfig.Validate` rejects a password longer than 128 characters, the
  API's limit. It allowed 256, and the API refused such a request.
- `GetIntegrityToken` rejects an unknown `TokenType` with an error matching
  `ErrInvalidParameter` before sending. It used to drop the value silently and
  send a classic request.

### Changed

- Default User-Agent is now `reghelp-client-go/1.7.0`.

### Documentation

- README rewritten as a client reference for the Key API: every method with
  its parameters and response fields, task statuses, retries, errors and
  webhooks, in English and Russian. It now covers Android Key Attestation,
  the provider registrar API, `HealthCheck`, `BaseURL` and every status call.
- The README says which errors are not `*reghelp.Error` (`ErrTimeout`,
  `ErrInvalidJSONResult`, context errors) and that `ErrUnavailable` can come
  from `GetPushes` / `WaitForPush` too.
- The README states that `Get…Token` and `GetEmail` carry no idempotency key
  and are retried after a timeout, so a retry can create a second task.
- Doc comments describe the API contract only; `WithMaxRetries` documents that
  it also covers 503 on status reads.

## [1.6.3] - 2026-12-14

### Documentation

- Documented that reception works on Android (FCM) as well as iOS (APNs).
- On Android the registration key is mandatory, so an encrypted body is the
  normal case there; `PushType` is empty on FCM and `MessageID` is hex only on
  APNs.

### Changed

- Default User-Agent is now `reghelp-client-go/1.6.3`. No other code changed.

## [1.6.2] - 2026-12-14

### Documentation

- Reception works on Android (FCM) as well as iOS (APNs). Reception is not
  opened for every task, so check `Listened()` before waiting on a code.
- An encrypted FCM body has two keys, not one. Next to Telegram's ciphertext in
  `p`, Google adds `google.c.sender.id` of its own.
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
  FCM). REGHelp does not have that key and cannot decrypt the body. A readable alert is a
  property of the registration, not of the platform.
- `ReceivedPush.PushType` is an APNs field and is absent on FCM; `MessageID` is
  hex on APNs and the transport's own id on FCM.
- README links the API reference at <https://reghelp.net/api-docs>.

### Changed

- Default User-Agent is now `reghelp-client-go/1.6.1`. No other code changed.

## [1.6.0] - 2026-12-13

### Added

- `GetPushes(ctx, taskID)` reads the notifications received on an issued push
  token from `GET /push/getPushes`, and `WaitForPush(ctx, taskID, timeout,
  pollInterval)` polls it until a notification arrives or reception ends. Both
  are free: the paid result of a push task is the token, and these calls never
  change the task, charge or refund.
- Types `PushListResponse` and `ReceivedPush`, with `Listened()`, `Finished()`
  and `Dropped()` for the three questions a caller actually has: was anything
  listening, can anything still arrive, and how many bodies were pushed out
  past the stored limit.

### Changed

- A 503 on `/push/getPushes` is repeated like one on a `getStatus` read:
  both are GET reads that write nothing, so a failed read is not a lost
  request.
- `PushStatusResponse` is unchanged: notifications never appear on
  `/push/getStatus`.
- Default User-Agent is now `reghelp-client-go/1.6.0`.

### Notes

- Reception is not opened for every task, so `PushesUntil` can be nil -- that
  is a normal answer, and `Listened()` is the method to check before waiting
  on a verification code.

## [1.5.0] - 2026-12-03

### Removed

- The Cloudflare Turnstile service is closed. Removed `GetTurnstileToken`,
  `GetTurnstileStatus`, `TurnstileRequest`, `TurnstileStatusResponse` and
  `ServiceTurnstile`; `WaitForResult` with the service name `"turnstile"` now
  returns an `INVALID_PARAM` error. The API has answered these calls with
  HTTP 503 since 2025-12.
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
  off at that deadline. A timeout that follows a 503 matches `ErrTimeout`
  (`errors.Is`); the last status-read error is added to its message.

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

- Docs: the attestation service is described as Android Key Attestation; it
  works for any package. No code or wire-format changes.

## [1.1.1] - 2026-05-20

### Removed

- `Client.PostAttestationFeedback` + `AttestationFeedbackRequest`: clients
  no longer need to report attestation verdicts.

## [1.1.0] - 2026-05-20

### Added

- New service **`attestation`**: Android Key Attestation certificate chains via
  `Client.GetAttestationToken` + `Client.GetAttestationStatus`.
  Backward-compatible additive change.

  ```go
  task, err := c.GetAttestationToken(ctx, reghelp.AttestationTokenRequest{
      AuthKey: challengeBase64,
  })
  if err != nil { return err }
  result, err := c.WaitForResult(ctx, task.ID, reghelp.ServiceAttestation, 60*time.Second, 2*time.Second)
  if err != nil { return err }
  st := result.(*reghelp.AttestationStatusResponse)
  certChainDERB64 := st.Authorization
  leafKeyB64      := st.LeafPrivateKeyB64
  ```

- `AttestationStatusResponse`, `AttestationTokenRequest`,
  `ServiceAttestation`.

## [1.0.0] - 2026-05-20

First public release. Feature parity with Python SDK
[`reghelp_client`](https://github.com/REGHELPNET/reghelp_client) v1.4.0.

### Added
- `Client` with functional options (`WithBaseURL`, `WithHTTPClient`,
  `WithTimeout`, `WithMaxRetries`, `WithRetryDelay`, `WithUserAgent`).
- Push token API (`GetPushToken`, `GetPushStatus`, `SetPushStatus` with refund
  envelope handling for `NOSMS` / `FLOOD` / `BANNED` / `2FA`).
- VoIP push token API (`GetVoIPToken`, `GetVoIPStatus`).
- Email API (`GetEmail`, `GetEmailStatus`) — iCloud Hide My Email & Gmail OAuth.
- Play Integrity API (`GetIntegrityToken`, `GetIntegrityStatus`) — classic and
  standard requests, with required `AppVersionCode`.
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
- `examples/basic` end-to-end sample driven by `REGHELP_API_KEY` env var.

### Notes
- Stdlib only — no transitive Go module dependencies.
- Targets Go 1.22+.
- MIT License preserved from upstream Python SDK.
