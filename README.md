# REGHelp Go Client

[![Go Reference](https://pkg.go.dev/badge/github.com/REGHELPNET/reghelp-client-go.svg)](https://pkg.go.dev/github.com/REGHELPNET/reghelp-client-go)
![Go](https://img.shields.io/badge/go-1.22%2B-00ADD8.svg)
![License](https://img.shields.io/badge/license-MIT-blue.svg)

Go client for the REGHelp Key API (`https://api.reghelp.net`): push and VoIP
push tokens, notifications received on an issued token, iCloud and Gmail
addresses with verification codes, Google Play Integrity tokens, Android Key
Attestation, reCAPTCHA Mobile and the universal and provider registrar APIs. Standard library
only.

```bash
go get github.com/REGHELPNET/reghelp-client-go@latest
```

```go
import "github.com/REGHELPNET/reghelp-client-go" // package reghelp
```

Русская версия — [ниже](#русская-версия).

## Contents

1. [Quick start](#quick-start)
2. [API key](#api-key)
3. [Client setup](#client-setup)
4. [How tasks work](#how-tasks-work)
5. [Balance](#balance)
6. [Push tokens](#push-tokens)
7. [Notifications received on a token](#notifications-received-on-a-token)
8. [VoIP push tokens](#voip-push-tokens)
9. [Email](#email)
10. [Play Integrity](#play-integrity)
11. [Android Key Attestation](#android-key-attestation)
12. [reCAPTCHA Mobile](#recaptcha-mobile)
13. [Universal registrar API](#universal-registrar-api)
14. [Provider registrar API](#provider-registrar-api)
    — [One device profile for Integrity and Attestation](#one-device-profile-for-integrity-and-attestation)
15. [Webhooks](#webhooks)
16. [Automatic retries](#automatic-retries)
17. [Errors](#errors)

## Quick start

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/REGHELPNET/reghelp-client-go"
)

func main() {
	cli := reghelp.New(os.Getenv("REGHELP_API_KEY"))
	ctx := context.Background()

	bal, err := cli.GetBalance(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("balance: %.4f %s\n", bal.Balance, bal.Currency)

	task, err := cli.GetPushToken(ctx, reghelp.PushTokenRequest{
		AppName:   "tgiOS",
		AppDevice: reghelp.AppDeviceIOS,
	})
	if err != nil {
		log.Fatal(err)
	}

	res, err := cli.WaitForResult(ctx, task.ID, reghelp.ServicePush, 180*time.Second, 2*time.Second)
	if err != nil {
		log.Fatal(err)
	}
	st := res.(*reghelp.PushStatusResponse)
	if st.Status == reghelp.TaskStatusDone {
		fmt.Println("push token:", st.Token)
	} else {
		fmt.Println("task failed:", st.Message)
	}
}
```

A runnable version is in [`examples/basic`](examples/basic):
`REGHELP_API_KEY=your_key go run ./examples/basic`.

## API key

Sign up at [reghelp.net](https://reghelp.net), top up the balance and copy the
API key from your dashboard. Every request carries it as the `apiKey` query
parameter; the client adds it for you. The client does not read environment
variables: pass the key to `reghelp.New` yourself.

## Client setup

```go
cli := reghelp.New(apiKey,
	reghelp.WithBaseURL("https://api.reghelp.net"), // default
	reghelp.WithTimeout(45*time.Second),            // per HTTP request, default 30s
	reghelp.WithMaxRetries(3),                      // default 3, 0 disables retries
	reghelp.WithRetryDelay(time.Second),            // base delay, default 1s
	reghelp.WithUserAgent("my-app/1.0"),            // default reghelp-client-go/<version>
)
```

`WithHTTPClient(h *http.Client)` replaces the HTTP client. `WithTimeout` works
in any order with it: the timeout applies to this client's requests, and the
`*http.Client` you passed is not modified. Without `WithTimeout`, that client's
own `Timeout` applies.

`cli.HealthCheck(ctx)` sends `GET /health` without the API key and returns
`true` on HTTP 200. `cli.BaseURL()` returns the configured base URL.

Every method takes a `context.Context`; cancel it to stop a call or a wait.

## How tasks work

Every paid service works the same way:

1. A `Get…Token` / `GetEmail` call creates a task and returns its `ID`, the
   `Price` and your remaining `Balance`.
2. You read the result with the matching `Get…Status(ctx, taskID)` call, wait
   for it with `WaitForResult`, or receive a [webhook](#webhooks).

Task statuses (`TaskStatus`): `wait`, `pending`, `submitted`, `running`,
`processing`, `done`, `error`, `timeout`. Only `done`, `error` and `timeout`
are final (`TaskStatus.IsTerminal()`). `timeout` (`TaskStatusTimeout`) is
reported only for [email](#email) tasks; handle it the same way as `error`.

Status calls return the response as is, even when `Status` is
`TaskStatusError` or `TaskStatusTimeout`: check `Status` and read `Message` for
the reason. They return an error only when the request itself fails (see
[Errors](#errors)).

```go
res, err := cli.WaitForResult(ctx, task.ID, reghelp.ServicePush, 180*time.Second, 2*time.Second)
```

`Service` values: `ServicePush`, `ServiceVoIP`, `ServiceEmail`,
`ServiceIntegrity`, `ServiceAttestation`, `ServiceRecaptcha`. A zero timeout
means 180 s, a zero poll interval 2 s. `WaitForResult` returns an `AnyStatus`;
type-assert it to the concrete type:

| Service | Type |
|---------|------|
| `ServicePush` | `*PushStatusResponse` |
| `ServiceVoIP` | `*VoipStatusResponse` |
| `ServiceEmail` | `*EmailStatusResponse` |
| `ServiceIntegrity` | `*IntegrityStatusResponse` |
| `ServiceAttestation` | `*AttestationStatusResponse` |
| `ServiceRecaptcha` | `*RecaptchaMobileStatusResponse` |

When the timeout runs out first, the error matches `ErrTimeout`
(`errors.Is`). The task keeps running and can be read later with its status
call. `ErrTimeout` is about the wait itself and is unrelated to the `timeout`
task status, which is returned like any other final status, with a nil error.

## Balance

```go
bal, err := cli.GetBalance(ctx) // Balance, Currency
```

## Push tokens

```go
task, err := cli.GetPushToken(ctx, reghelp.PushTokenRequest{
	AppName:    "tgiOS",
	AppDevice:  reghelp.AppDeviceIOS,
	AppVersion: "10.9.2",                               // optional
	AppBuild:   "25345",                                // optional
	Ref:        "my_ref_tag",                           // optional
	Webhook:    "https://example.com/reghelp-webhook",  // optional
})

st, err := cli.GetPushStatus(ctx, task.ID)
if err == nil && st.Status == reghelp.TaskStatusDone {
	fmt.Println(st.Token)
}
```

| Platform | `AppName` | Application |
|----------|-----------|-------------|
| Android | `tg` | `org.telegram.messenger` |
| Android | `tg_beta` | `org.telegram.messenger.beta` |
| Android | `tg_web` | `org.telegram.messenger.web` |
| Android | `tg_x` | `org.thunderdog.challegram` |
| iOS | `tgiOS` | `ph.telegra.Telegraph` |

### Reporting a token that did not work

```go
res, err := cli.SetPushStatus(ctx, task.ID, "+15551234567", reghelp.PushStatusTypeNoSMS)
// res.Success, res.Balance (*float64, when the API returned one), res.Raw
```

Reasons: `PushStatusTypeNoSMS`, `PushStatusTypeFlood`, `PushStatusTypeBanned`,
`PushStatusType2FA`. The phone number is in E.164. The report goes to
`/push/setStatus` and is used for refunds under the service rules.

## Notifications received on a token

After a push token is issued, notifications sent to it are collected for a
limited time and can be read back, for example a Telegram verification code.
Reading them is free: the token is the paid result, and these calls never
change the task, charge or refund. They work with tasks from both
`GetPushToken` and `GetVoIPToken`.

```go
got, err := cli.WaitForPush(ctx, task.ID, 90*time.Second, 2*time.Second)
switch {
case err != nil:
	log.Println(err) // errors.Is(err, reghelp.ErrTimeout): reception open, nothing yet
case !got.Listened():
	log.Println("no reception for this task")
case len(got.Pushes) > 0:
	p := got.Pushes[0]
	log.Println(p.ReceivedAt, p.PushType, p.Payload)
default:
	log.Println("reception ended:", got.PushesClosed)
}

snapshot, err := cli.GetPushes(ctx, task.ID) // one read, no waiting
```

`GetPushes` calls `GET /push/getPushes` and returns `*PushListResponse`:

| Field | Meaning |
|-------|---------|
| `ID`, `Status` | Task id and task status. |
| `Pushes` | Up to 8 most recent notifications, in arrival order (`ReceivedPush`). |
| `PushesCount` | How many arrived in total, including bodies no longer stored. |
| `PushesUntil` | End of reception, UTC. `nil` when this task has no reception. |
| `PushesClosed` | Set once reception has ended. `window` means its time ran out; any other code means it stopped earlier. |

Helpers: `Listened()` is `PushesUntil != nil`, `Finished()` is
`PushesClosed != ""`, `Dropped()` is `PushesCount - len(Pushes)`.

`ReceivedPush` fields: `ReceivedAt` (UTC), `PushType` (APNs notification type,
0 on Android), `MessageID` (hex on APNs), `Payload` (the body as delivered;
`{"raw": "<base64>"}` when the body is not a JSON object).

Reception is not opened for every task. When `PushesUntil` is `nil`, nothing
will arrive for this task: that is a normal answer, not an error, so check
`Listened()` before waiting for a code.

`WaitForPush` (zero values mean 90 s and 2 s) returns as soon as a notification
is stored, reception has ended, or the task has no reception. If reception is
still open and empty when the timeout runs out, the error matches
`ErrTimeout`.

Whether the body is readable depends on how the token was registered with
Telegram. `account.registerDevice` takes a `secret`. Without it, which plain
APNs (`token_type=1`) allows, Telegram sends the alert in the clear and the code
is in `Payload["aps"]["alert"]`. With a 256-byte key, which FCM (`token_type=2`)
and VoIP (`token_type=9`) require and official clients always set, Telegram
encrypts the body: the ciphertext is in `Payload["p"]`, next to fields the
transport adds itself (`google.c.sender.id` on FCM). REGHelp does not have your
key and cannot decrypt it. On Android an encrypted body is therefore the normal
case.

## VoIP push tokens

```go
task, err := cli.GetVoIPToken(ctx, reghelp.VoIPTokenRequest{AppName: "tgiOS"})
st, err := cli.GetVoIPStatus(ctx, task.ID) // st.Token when done
```

`VoIPTokenRequest` also takes `Ref` and `Webhook`.

## Email

```go
stock, err := cli.GetEmailStock(ctx, "tg", reghelp.EmailTypeICloud)
// stock.AppName, stock.Count, stock.UpdatedAt

mail, err := cli.GetEmail(ctx, reghelp.EmailRequest{
	AppName:   "tg",
	AppDevice: reghelp.AppDeviceIOS,
	Phone:     "+15551234567",         // E.164
	Type:      reghelp.EmailTypeICloud, // or EmailTypeGmail
})
fmt.Println(mail.Email)

res, err := cli.WaitForResult(ctx, mail.ID, reghelp.ServiceEmail, 0, 0)
code := res.(*reghelp.EmailStatusResponse).Code
```

`GetEmailStock` (`GET /email/getStock`) is free: it creates no task, reserves
no address and does not touch the balance. `Count` is the number of addresses
available at `UpdatedAt` (UTC); `Count == 0` is a valid answer. Stock is not a
reservation, so the address may be gone by the time you call `GetEmail`.
Application codes: `tg` (Telegram), `ig` (Instagram), `wa` (WhatsApp);
`AppName` in the answer is the canonical code. A disabled email type returns an
error matching `ErrServiceDisabled`; when the stock cannot be read the error
matches `ErrExternalService`.

`EmailGetResponse` carries `ID`, `Email`, `Service`, `Product`, `Price`,
`Balance`. `EmailStatusResponse` adds `Email` and `Code` to the task status.
`EmailRequest` also takes `Ref` and `Webhook`.

When the code does not arrive in time, the task ends with `Message` equal to
`"TIMEOUT"` and `Status` either `TaskStatusTimeout` or `TaskStatusError`. Both
are final and `Code` stays empty, so check for `TaskStatusDone` before reading
it:

```go
st := res.(*reghelp.EmailStatusResponse)
if st.Status == reghelp.TaskStatusDone {
	fmt.Println(st.Code)
} else { // TaskStatusError or TaskStatusTimeout
	fmt.Println("no code:", st.Message)
}
```

## Play Integrity

```go
nonce := base64.RawURLEncoding.EncodeToString([]byte("your-nonce-bytes")) // 16-500 chars

task, err := cli.GetIntegrityToken(ctx, reghelp.IntegrityTokenRequest{
	AppName:        "tg",
	AppDevice:      reghelp.AppDeviceAndroid,
	Nonce:          nonce,
	AppVersionCode: 12345,                      // required: versionCode of the target APK
	TokenType:      reghelp.IntegrityTokenTypeStd, // optional, see below
	AndroidSDK:     35,                            // optional: matching Android API level
})
st, err := cli.GetIntegrityStatus(ctx, task.ID) // st.Token when done
```

* `AppVersionCode` is required, 1..2147483647. Read it with
  `aapt dump badging <apk> | grep versionCode` or in Play Console.
* `TokenType`: leave it empty or set `IntegrityTokenTypeClassic` for a classic
  Play Integrity request; `IntegrityTokenTypeStd` (or `"standard"`,
  `"express"`) for a standard request. Case does not matter.
* `Nonce` length, `AppVersionCode` range and `TokenType` are checked before
  sending; a bad value returns an error matching `ErrInvalidParameter`.
* `AndroidSDK`: optional integer from 1 to 100. A matching Integrity profile
  is required; if none is available, the API returns HTTP 409 with
  `INTEGRITY_SDK_UNAVAILABLE`. Zero keeps the default profile selection.

Supported applications and their `cloudProjectNumber` are listed at
<https://reghelp.net/api-docs>.

## Android Key Attestation

```go
task, err := cli.GetAttestationToken(ctx, reghelp.AttestationTokenRequest{
	AuthKey: "<challenge from Google>", // required, hex or base64, 4-512 chars
	// Optional: PackageName, APKVersionCode (1..2147483647),
	// APKSignatureSha256, VerifiedBootKey, VerifiedBootHash (32-byte hex),
	// Enc (base64 payload to sign), Ref, Webhook.
})
res, err := cli.WaitForResult(ctx, task.ID, reghelp.ServiceAttestation, 0, 0)
att := res.(*reghelp.AttestationStatusResponse)
```

This call is standalone: the chain is built from the API's own defaults, not
from a device profile of yours. To get a chain that belongs to the same device
as your Play Integrity tokens, use the [registrar API](#provider-registrar-api)
instead.

Only `AuthKey` is required; empty fields are filled in by the API. When the
task is `done`, `AttestationStatusResponse` carries:

* `Authorization` — the X.509 certificate chain, base64 of the concatenated DER;
* `LeafPrivateKeyB64` — the leaf private key, base64 PKCS#8;
* `Sign` — a base64 ECDSA signature of `Enc` with the leaf key, when `Enc` was sent.

`KeyboxDeviceID` is always empty here and is kept for compatibility.

## reCAPTCHA Mobile

```go
task, err := cli.GetRecaptchaMobileToken(ctx, reghelp.RecaptchaMobileRequest{
	AppName:   "org.telegram.messenger",
	AppDevice: reghelp.AppDeviceAndroid,
	AppKey:    "6Lc-your-site-key",
	AppAction: "login",
	Proxy: &reghelp.ProxyConfig{ // optional
		Type:     reghelp.ProxyTypeHTTP, // HTTP, HTTPS, SOCKS4, SOCKS5
		Address:  "proxy.example.com",
		Port:     8080,
		Login:    "user",   // optional
		Password: "secret", // optional, up to 128 characters
	},
})
st, err := cli.GetRecaptchaMobileStatus(ctx, task.ID) // st.Token when done
```

`ProxyConfig.Validate()` checks the proxy before sending; a password longer
than 128 characters is rejected there.
`RecaptchaMobileRequest` also takes `Ref` and `Webhook`.

## Universal registrar API

Use `/registrar/*` for any connected Android app with Integrity and
Attestation enabled. One `RegistrarSessionID` (6–160 characters) holds the
device profile for both task types. `StartUniversalRegistrar` binds it;
`GetUniversalIntegrityToken` can also open a session when `AppName` is set.
Attestation requires an existing binding.

```go
session := "my-session-0001"
binding, err := cli.StartUniversalRegistrar(ctx, reghelp.UniversalRegistrarStartRequest{
	RegistrarSessionID: session, AppName: "wa",
})
if err != nil { log.Fatal(err) }
task, err := cli.GetUniversalIntegrityToken(ctx, reghelp.UniversalIntegrityTokenRequest{
	RegistrarSessionID: session, RequestHash: requestHash,
}) // TokenType defaults to Standard
if err != nil { log.Fatal(err) }
integrity, err := cli.GetUniversalIntegrityStatus(ctx, task.ID, session)
if err != nil { log.Fatal(err) }
att, err := cli.GetUniversalAttestationToken(ctx, reghelp.UniversalAttestationTokenRequest{
	RegistrarSessionID: session, AuthKey: authKey, Enc: bodyBase64,
})
if err != nil { log.Fatal(err) }
result, err := cli.GetUniversalAttestationStatus(ctx, att.ID, session)
if err != nil { log.Fatal(err) }
// Poll both status methods until Status is done or error.
// On done, result.Authorization is the chain and result.Sign signs Enc.
_, _, _ = binding, integrity, result
```

For Classic Integrity, set `Nonce` and `TokenType: reghelp.IntegrityTokenTypeClassic`.
`AppVersionCode` is optional (zero selects the current build). The task create
requests also accept `Ref`, `Webhook` and `RequestID`. `Enc` is Base64 in the
query; the API accepts at most **16,384 characters**, including an
8,192-character body. The client URL-encodes it. An unknown binding returns
HTTP 404. Status calls require the same session and task ID. The older
provider methods below remain available and use their own bindings.

| Method | Endpoint | Returns |
|--------|----------|---------|
| `StartUniversalRegistrar(ctx, UniversalRegistrarStartRequest)` | `/registrar/start` | `*RegistrarBindingResponse` |
| `GetUniversalRegistrarBinding(ctx, sessionID)` | `/registrar/getBinding` | `*RegistrarBindingResponse` |
| `GetUniversalIntegrityToken(ctx, UniversalIntegrityTokenRequest)` | `/registrar/integrity/getToken` | `*BoundArtifactTaskResponse` |
| `GetUniversalIntegrityStatus(ctx, taskID, sessionID)` | `/registrar/integrity/getStatus` | `*BoundIntegrityStatusResponse` |
| `GetUniversalAttestationToken(ctx, UniversalAttestationTokenRequest)` | `/registrar/attestation/getToken` | `*BoundArtifactTaskResponse` |
| `GetUniversalAttestationStatus(ctx, taskID, sessionID)` | `/registrar/attestation/getStatus` | `*BoundAttestationStatusResponse` |

## Provider registrar API

The registrar API ties several artifacts to one session that you own: a device
profile, Play Integrity tokens and Key Attestation chains. You choose the
registrar session id (6–160 characters); every call with that id works on the
same binding. `Provider` names the provider namespace, for example `whatsapp`.

### One device profile for Integrity and Attestation

A binding pins one Android device profile to your session, and both the Play
Integrity tokens and the Key Attestation chains of that session are issued for
that profile. The device and build properties the chain attests — Android
version, security patch level, verified boot values and the package — come from
the same profile the Integrity tokens are computed on, so the two artifacts
describe one device rather than two unrelated ones.

What this means for your code:

* `StartRegistrar` pins the profile. `GetBoundIntegrityToken` pins one too when
  the session has none yet, so either call can open a session.
* `GetBoundAttestationToken` never pins one. Call it after the session has a
  profile, otherwise the API answers HTTP 409 with `PROFILE_NOT_BOUND`. After
  that, Integrity and Attestation can be requested in any order and as often as
  you need.
* `ProfileID` names the pinned profile and `DeviceProfile` carries its
  properties: `model`, `device`, `brand`, `manufacturer`, `product`,
  `fingerprint`, `build_id`, `android_sdk`, `android_version`, `hardware`,
  `board`, `total_ram`, `os_patch`, `boot_patch`, `vendor_patch`. Fields the
  profile does not have are left out. Use them for the device properties your
  own client reports, so it matches the device the artifacts were issued for.
* `LeaseUntil` is when the session's hold on that profile expires, as an
  ISO-8601 time. Every call on the session pushes it further out; a session left
  idle past it can be given a different profile.
* A status call that reports `Message == "PROFILE_MISMATCH"` with
  `Status == "error"` means the result does not belong to the session's current
  profile. Start a new session rather than using it.

```go
params, err := cli.GetProviderAppParams(ctx, "whatsapp", "wa")
vc := *params.VersionCode

binding, err := cli.StartRegistrar(ctx, reghelp.StartRegistrarRequest{
	Provider:           "whatsapp",
	RegistrarSessionID: "my-session-0001",
	AppName:            "wa",
	AppVersionCode:     vc,
	RequestID:          "stable-operation-id", // optional, see below
})

task, err := cli.GetBoundIntegrityToken(ctx, reghelp.BoundIntegrityTokenRequest{
	Provider: "whatsapp", RegistrarSessionID: "my-session-0001",
	AppName: "wa", Nonce: nonce, AppVersionCode: vc,
	TokenType: reghelp.IntegrityTokenTypeStd,
})
integrity, err := cli.GetBoundIntegrityStatus(ctx, "whatsapp", task.ID, "my-session-0001")

att, err := cli.GetBoundAttestationToken(ctx, reghelp.BoundAttestationTokenRequest{
	Provider: "whatsapp", RegistrarSessionID: "my-session-0001",
	AuthKey: authKey, AppName: "wa", AppVersionCode: vc,
	APKSignatureSha256: "<32-byte hex>", // optional, filled in by the API when empty
	Enc:                "",              // optional base64 payload to sign with the leaf key
})
attestation, err := cli.GetBoundAttestationStatus(ctx, "whatsapp", att.ID, "my-session-0001")
```

| Method | Endpoint | Returns |
|--------|----------|---------|
| `GetProviderAppParams(ctx, provider, appName)` | `/{provider}/appParams` | `*AppParamsResponse` |
| `StartRegistrar(ctx, StartRegistrarRequest)` | `/{provider}/registrar/start` | `*RegistrarBindingResponse` |
| `GetRegistrarBinding(ctx, provider, sessionID)` | `/{provider}/registrar/getBinding` | `*RegistrarBindingResponse` |
| `GetBoundIntegrityToken(ctx, BoundIntegrityTokenRequest)` | `/{provider}/integrity/getToken` | `*BoundArtifactTaskResponse` |
| `GetBoundIntegrityStatus(ctx, provider, taskID, sessionID)` | `/{provider}/integrity/getStatus` | `*BoundIntegrityStatusResponse` |
| `GetBoundAttestationToken(ctx, BoundAttestationTokenRequest)` | `/{provider}/attestation/getToken` | `*BoundArtifactTaskResponse` |
| `GetBoundAttestationStatus(ctx, provider, taskID, sessionID)` | `/{provider}/attestation/getStatus` | `*BoundAttestationStatusResponse` |

* `AppParamsResponse`: `App`, `VersionCode` and `VersionName` of the current
  application build, `Params` (application parameters, pass them on as they
  are), `NativeFieldsStale` (true when part of `Params` still matches an older
  build, `NativeFieldsVersionCode`).
* `StartRegistrar` returns the same binding when repeated for the same session.
  `RegistrarBindingResponse` carries `Status`, `RegistrarSessionID`,
  `ProfileID`, `DeviceProfile` (device and build properties), `KeyboxDeviceID`,
  `LeaseUntil`, `Message`, `Detail`. `Provider` and `AppName` are not sent by
  the API and stay empty.
* `GetRegistrarBinding` for an unknown session returns `Status == "not_found"`
  instead of an error.
* Bound status calls return the response as is, including `Error`, `Reason`,
  `Message` and `Detail` when the task failed.
* `BoundAttestationStatusResponse.KeyboxDeviceID` is an opaque `kb_<hex>` id of
  the attestation key bound to the session: stable while the binding keeps that
  key, different after a rebind, empty when none is bound.
  `RebindRequired == true` means that key is no longer available: the next
  attestation task in the session gets a new key and a different
  `KeyboxDeviceID`.
* `RequestID` on the three registrar create requests is sent as the
  `Idempotency-Key` header: a repeat with the same key and the same parameters
  returns the original result instead of a second task. Without `RequestID` no
  key is sent.
* `APKSignatureSha256` is optional: left empty, the API fills it in for the
  application's current release.
* `BoundIntegrityTokenRequest` has no `AndroidSDK` field: in a registrar
  session the Android API level comes from the bound profile.
* `Provider` must match `^[a-z][a-z0-9_-]{0,63}$`; session ids, app names and
  `AuthKey` must not be empty; nonces are 16–500 characters; `AppVersionCode`
  must be 1..2147483647; an unknown `TokenType` is rejected. Invalid values
  return an error matching `ErrInvalidParameter` before anything is sent.
* Registrar requests have no `Ref` or `Webhook` field in this client, although
  the API accepts both.

## Webhooks

Set `Webhook: "https://..."` on `PushTokenRequest`, `VoIPTokenRequest`,
`EmailRequest`, `IntegrityTokenRequest`, `AttestationTokenRequest` or
`RecaptchaMobileRequest`. When the task finishes, the API sends a `POST` with a
JSON body carrying the task `id` and `status` to that URL. Treat it as a signal
and read the full result with the matching status call. The URL must be
reachable from the internet: `localhost` and private addresses are not called.

## Automatic retries

The client repeats a request up to `WithMaxRetries` times (default 3), waiting
`retryDelay * 2^attempt` plus a random jitter below `retryDelay`, when:

* the connection fails or the HTTP client times out;
* the API answers HTTP 429.

This applies to every call, task-creating ones included. Only the registrar
create requests carry an idempotency key (`RequestID`); the other `Get…Token`
and `GetEmail` calls do not. A retry after a timeout on those calls can create
and charge a second task if the first request had already been accepted. Use
`WithMaxRetries(0)` and handle retries yourself if you need at most one task
per call.

HTTP 503 is repeated only on reads that change nothing: `Get…Status`,
`GetPushes`. The client waits for the `Retry-After` value when the API sends
one (at most 30 s). A disabled service (`SERVICE_DISABLED`) and maintenance mode
(`MAINTENANCE_MODE`) are not repeated. `WaitForResult` and `WaitForPush` keep
polling through a temporary 503 until their own timeout. A 503 on a
task-creating call is returned at once.

## Errors

API errors are returned as `*reghelp.Error`:

```go
type Error struct {
	Status     int            // HTTP status, 0 for errors raised before sending
	Code       string         // API error id, e.g. "TASK_NOT_FOUND", or "NETWORK"
	Message    string
	Raw        map[string]any // decoded error body
	Cause      error          // underlying error, e.g. the transport error
	RetryAfter time.Duration  // Retry-After of a 503, when sent
}
```

Match them with `errors.Is`:

| Sentinel | Matches |
|----------|---------|
| `ErrUnauthorized` | HTTP 401 or `UNAUTHORIZED`, invalid API key. |
| `ErrRateLimit` | HTTP 429 or `RATE_LIMIT`, after all retries. |
| `ErrInvalidParameter` | HTTP 400 or `INVALID_PARAM`, including values rejected before sending. |
| `ErrTaskNotFound` | HTTP 404 or `TASK_NOT_FOUND`. |
| `ErrServiceDisabled` | `SERVICE_DISABLED`, the service is turned off for now. |
| `ErrMaintenance` | `MAINTENANCE_MODE`. |
| `ErrExternalService` | HTTP 502, `EXTERNAL_ERROR` or `UPSTREAM_ERROR`. |
| `ErrUnavailable` | Temporary HTTP 503 on a status read or `GetPushes` after all retries; see `RetryAfter`. |
| `ErrNetwork` | `Code == "NETWORK"`: the connection failed or no response arrived, after all retries; the transport error is in `Cause`. |

Other errors are not `*reghelp.Error`:

* `ErrTimeout` — `WaitForResult` / `WaitForPush` ran out of time (match with
  `errors.Is`);
* `ErrInvalidJSONResult` — the response body is not valid JSON, for example an
  HTML error page in front of the API;
* errors matching `ctx.Err()` when the context is canceled;
* a validation error from `ProxyConfig.Validate()`.

An HTTP 402 (insufficient balance) has no sentinel: check `apiErr.Status == 402`.

```go
var apiErr *reghelp.Error
switch {
case errors.Is(err, reghelp.ErrUnauthorized):
	// invalid API key
case errors.Is(err, reghelp.ErrRateLimit):
	// slow down
case errors.Is(err, reghelp.ErrUnavailable):
	// status read failed, the task is not lost: ask again later
case errors.As(err, &apiErr) && apiErr.Status == 402:
	// top up the balance
case errors.Is(err, reghelp.ErrNetwork):
	// connection failed
case err != nil:
	// anything else
}
```

`net/http` puts the request URL, with the `apiKey` parameter, into its
errors. The client replaces the key with `REDACTED` in `err.Error()`,
`Message` and `Cause` of a network error. `errors.Is` and `errors.As` still
reach the underlying error, for example `context.DeadlineExceeded`,
`*net.OpError` or a `*url.Error` with the cleaned URL. The other query
parameters stay in the URL, the reCAPTCHA proxy login and password among them,
so keep network errors of such requests out of logs others can read.

## Support

* API reference: <https://reghelp.net/api-docs>
* Support: support@reghelp.net, Telegram [@reghelp](https://t.me/reghelp)
* Issues: <https://github.com/REGHELPNET/reghelp-client-go/issues>
* Release history: [CHANGELOG.md](CHANGELOG.md)
* Python client: [reghelp_client](https://github.com/REGHELPNET/reghelp_client)

MIT License, see [LICENSE](LICENSE).

---

# Русская версия

Go-клиент для REGHelp Key API (`https://api.reghelp.net`): push- и
VoIP-токены, уведомления, пришедшие на выданный токен, адреса iCloud и Gmail с
кодами подтверждения, токены Google Play Integrity, Android Key Attestation,
reCAPTCHA Mobile и API регистратора. Только стандартная библиотека.

```bash
go get github.com/REGHELPNET/reghelp-client-go@latest
```

Пример целиком — в [Quick start](#quick-start) и в
[`examples/basic`](examples/basic): `REGHELP_API_KEY=your_key go run ./examples/basic`.
Сигнатуры, поля и таблицы — в английской части; ниже то же самое коротко.

## API-ключ

Зарегистрируйтесь на [reghelp.net](https://reghelp.net), пополните баланс и
скопируйте ключ в личном кабинете. Ключ уходит в каждом запросе параметром
`apiKey`, клиент подставляет его сам. Переменные окружения клиент не читает:
передайте ключ в `reghelp.New` сами.

## Настройка клиента

`reghelp.New(apiKey, opts...)`. Опции: `WithBaseURL` (по умолчанию
`https://api.reghelp.net`), `WithTimeout` (таймаут HTTP-запроса, по умолчанию
30 с), `WithMaxRetries` (по умолчанию 3, 0 — без повторов), `WithRetryDelay`
(базовая пауза, по умолчанию 1 с), `WithUserAgent`, `WithHTTPClient`.
`WithTimeout` действует в любом порядке с `WithHTTPClient`: таймаут применяется
к запросам этого клиента, а переданный `*http.Client` не меняется. Без
`WithTimeout` действует собственный `Timeout` переданного клиента.

`HealthCheck(ctx)` шлёт `GET /health` без ключа и возвращает `true` на
HTTP 200. Все методы принимают `context.Context`, отмена контекста
останавливает вызов или ожидание.

## Как устроены задачи

Вызов `Get…Token` / `GetEmail` создаёт задачу и возвращает `ID`, цену `Price`
и остаток `Balance`. Результат читается методом `Get…Status(ctx, taskID)`,
ожидается через `WaitForResult` или приходит [вебхуком](#вебхуки).

Статусы (`TaskStatus`): `wait`, `pending`, `submitted`, `running`,
`processing`, `done`, `error`, `timeout`; конечные — `done`, `error` и
`timeout` (`TaskStatus.IsTerminal()`). Статус `timeout` (`TaskStatusTimeout`)
бывает только у задач [почты](#почта); обращайтесь с ним так же, как с `error`.
Метод статуса возвращает ответ как есть, даже при `TaskStatusError` и
`TaskStatusTimeout`: проверяйте `Status`, причина — в `Message`.

`WaitForResult(ctx, taskID, service, timeout, pollInterval)` возвращает
`AnyStatus`, который приводится к конкретному типу (таблица в английской
части). Нулевой таймаут — 180 с, нулевой интервал — 2 с. По таймауту ошибка
совпадает с `ErrTimeout`; задача при этом продолжает выполняться. `ErrTimeout`
относится к самому ожиданию и не связан со статусом задачи `timeout`: тот
возвращается как любой другой конечный статус, без ошибки.

## Push-токены

`GetPushToken(ctx, PushTokenRequest{AppName, AppDevice, AppVersion, AppBuild,
Ref, Webhook})`, затем `GetPushStatus` или `WaitForResult(..., ServicePush,
...)`. `AppName`: `tg`, `tg_beta`, `tg_web`, `tg_x` (Android), `tgiOS` (iOS).

`SetPushStatus(ctx, taskID, phone, reason)` сообщает, что токен не сработал;
причины `PushStatusTypeNoSMS`, `PushStatusTypeFlood`, `PushStatusTypeBanned`,
`PushStatusType2FA`, телефон в E.164. Отметка служит для возврата по правилам
сервиса.

## Уведомления, пришедшие на токен

После выдачи push-токена уведомления на него какое-то время собираются, и их
можно прочитать — например, код подтверждения Telegram. Чтение бесплатное и не
меняет задачу, не списывает и не возвращает деньги. Работает с задачами
`GetPushToken` и `GetVoIPToken`.

`GetPushes(ctx, taskID)` — одно чтение `GET /push/getPushes`.
`WaitForPush(ctx, taskID, timeout, pollInterval)` (нули — 90 с и 2 с) ждёт,
пока придёт уведомление, закончится приём или выяснится, что приёма по задаче
нет. Если к концу таймаута приём ещё открыт и пуст, ошибка совпадает с
`ErrTimeout`.

Поля `PushListResponse`: `Pushes` — до 8 последних уведомлений;
`PushesCount` — сколько пришло всего; `PushesUntil` — конец приёма (UTC), `nil`
— по задаче приёма нет; `PushesClosed` — приём закончился (`window` — истекло
время, другой код — остановился раньше). Помощники `Listened()`, `Finished()`,
`Dropped()`.

Приём открывается не для каждой задачи. Если `PushesUntil == nil`, по этой
задаче ничего не придёт: это обычный ответ, не ошибка.

Читаемо ли тело, зависит от регистрации токена в Telegram. Без `secret` в
`account.registerDevice` (так можно для обычного APNs, `token_type=1`) код лежит
открытым текстом в `Payload["aps"]["alert"]`. С 256-байтным ключом — он
обязателен для FCM (`token_type=2`) и VoIP (`token_type=9`) — тело зашифровано,
шифртекст в `Payload["p"]` (на FCM рядом `google.c.sender.id`). Вашего ключа у
REGHelp нет, расшифровать тело мы не можем; на Android шифрованное тело —
обычный случай.

## VoIP-токены

`GetVoIPToken(ctx, VoIPTokenRequest{AppName: "tgiOS", Ref, Webhook})`, затем
`GetVoIPStatus`.

## Почта

`GetEmailStock(ctx, "tg", EmailTypeICloud)` — бесплатный остаток адресов: не
создаёт задачу, не резервирует адрес, не трогает баланс; `Count == 0` —
корректный ответ, остаток — не бронь. Коды приложений: `tg`, `ig`, `wa`.

`GetEmail(ctx, EmailRequest{AppName, AppDevice, Phone, Type, Ref, Webhook})`
сразу возвращает адрес; код подтверждения — в `EmailStatusResponse.Code`
через `GetEmailStatus` или `WaitForResult(..., ServiceEmail, ...)`.
Отключённый тип почты — ошибка `ErrServiceDisabled`.

Если код не пришёл вовремя, задача заканчивается с `Message == "TIMEOUT"` и
статусом `TaskStatusTimeout` или `TaskStatusError`. Оба статуса конечные,
`Code` остаётся пустым, поэтому перед чтением кода проверяйте
`TaskStatusDone`.

## Play Integrity

`GetIntegrityToken(ctx, IntegrityTokenRequest{AppName, AppDevice, Nonce,
AppVersionCode, AndroidSDK, TokenType, Ref, Webhook})`. `Nonce` — URL-safe Base64, 16–500
символов. `AppVersionCode` обязателен (versionCode целевого APK,
1..2147483647). `TokenType`: пусто или `IntegrityTokenTypeClassic` —
классический запрос, `IntegrityTokenTypeStd` — стандартный; любое другое
значение возвращает `ErrInvalidParameter` без запроса. Приложения и их
`cloudProjectNumber` — <https://reghelp.net/api-docs>. `AndroidSDK` — необязательный
уровень Android API от 1 до 100; ноль оставляет обычный выбор профиля. Если
подходящего профиля нет, API вернёт HTTP 409 с `INTEGRITY_SDK_UNAVAILABLE`.

## Android Key Attestation

`GetAttestationToken(ctx, AttestationTokenRequest{AuthKey, ...})`. Обязателен
только `AuthKey` (hex или base64, 4–512 символов), остальное API заполнит само.
В `AttestationStatusResponse` при `done`: `Authorization` (цепочка X.509,
base64 склеенных DER), `LeafPrivateKeyB64` (base64 PKCS#8), `Sign` (подпись
`Enc`, если он передан). `KeyboxDeviceID` здесь всегда пустой.

Этот вызов самостоятельный: цепочка строится на значениях API по умолчанию, а
не на вашем профиле устройства. Цепочку того же устройства, что и ваши токены
Play Integrity, даёт [API регистратора](#api-регистратора).

## reCAPTCHA Mobile

`GetRecaptchaMobileToken(ctx, RecaptchaMobileRequest{AppName, AppDevice,
AppKey, AppAction, Proxy, Ref, Webhook})`. `Proxy` необязателен: `Type`
(HTTP, HTTPS, SOCKS4, SOCKS5), `Address`, `Port`, `Login`, `Password` (пароль до
128 символов). `ProxyConfig.Validate()` отклоняет более длинный пароль до
отправки запроса.

## Универсальный API регистратора

Методы `/registrar/*` работают для любого подключённого Android-приложения,
у которого включены Integrity и Attestation. Один `RegistrarSessionID`
закрепляет профиль для обеих задач. Вызовите `StartUniversalRegistrar`,
затем `GetUniversalIntegrityToken` с `RequestHash` для Standard или с `Nonce`
и `TokenType: IntegrityTokenTypeClassic` для Classic. После этого вызовите
`GetUniversalAttestationToken` с `AuthKey` и `Enc`. Опросите оба статуса
до `done` или `error`: `Authorization` содержит цепочку, `Sign` — подпись `Enc`.

`AppVersionCode` необязателен. `Enc` передаётся в Base64 и может содержать
до **16 384 символов**; значение длиной 8192 символа проходит без обрезки.
Все шесть методов перечислены в [английской части](#universal-registrar-api).
Старые методы с `Provider` сохраняют свои привязки.

## API регистратора

API регистратора привязывает к одной вашей сессии профиль устройства, токены
Play Integrity и цепочки Key Attestation. Идентификатор сессии (6–160
символов) выбираете вы. Методы и адреса — в таблице английской части.

### Один профиль устройства для Integrity и аттестации

Привязка закрепляет за сессией один профиль Android-устройства, и токены Play
Integrity и цепочки Key Attestation этой сессии выпускаются на этот профиль.
Свойства устройства и сборки, которые подтверждает цепочка — версия Android,
уровень патча безопасности, значения verified boot, пакет приложения — берутся
из того же профиля, на котором считаются токены Integrity. Поэтому оба
результата описывают одно устройство, а не два разных.

Что это значит на практике:

* Профиль закрепляет `StartRegistrar`, а также `GetBoundIntegrityToken`, если
  у сессии профиля ещё нет. Открыть сессию можно любым из двух.
* `GetBoundAttestationToken` профиль не закрепляет. Вызывайте его, когда у
  сессии уже есть профиль, иначе API ответит HTTP 409 с `PROFILE_NOT_BOUND`.
  Дальше Integrity и аттестацию можно запрашивать в любом порядке и сколько
  нужно.
* `ProfileID` называет закреплённый профиль, а `DeviceProfile` несёт его
  свойства: `model`, `device`, `brand`, `manufacturer`, `product`,
  `fingerprint`, `build_id`, `android_sdk`, `android_version`, `hardware`,
  `board`, `total_ram`, `os_patch`, `boot_patch`, `vendor_patch`. Отсутствующие
  в профиле поля не приходят. Используйте их для свойств устройства, которые
  сообщает ваш клиент, чтобы они совпадали с устройством выданных результатов.
* `LeaseUntil` — время (ISO-8601), до которого профиль закреплён за сессией.
  Каждый вызов сессии продлевает его; простоявшая дольше сессия может получить
  другой профиль.
* `Status == "error"` с `Message == "PROFILE_MISMATCH"` в ответе статуса
  значит, что результат не принадлежит текущему профилю сессии. Заводите новую
  сессию, а не используйте такой результат.

* `StartRegistrar` при повторе для той же сессии возвращает ту же привязку.
  `RegistrarBindingResponse` несёт `Status`, `RegistrarSessionID`, `ProfileID`,
  `DeviceProfile`, `KeyboxDeviceID`, `LeaseUntil`, `Message`, `Detail`.
  `Provider` и `AppName` API не отдаёт, они остаются пустыми.
* `GetRegistrarBinding` для неизвестной сессии возвращает
  `Status == "not_found"`, а не ошибку.
* `KeyboxDeviceID` в `BoundAttestationStatusResponse` — непрозрачный
  `kb_<hex>` ключа аттестации сессии: не меняется, пока привязка держит ключ,
  меняется после перепривязки. `RebindRequired == true` значит, что ключ
  больше недоступен: следующая задача аттестации в этой сессии получит новый
  ключ и другой `KeyboxDeviceID`.
* `RequestID` трёх создающих запросов уходит заголовком `Idempotency-Key`:
  повтор с тем же ключом и параметрами возвращает исходный результат. Без
  `RequestID` ключ не отправляется.
* `APKSignatureSha256` необязателен: если он пуст, API подставит подпись
  текущего релиза приложения.
* Полей `Ref` и `Webhook` у запросов регистратора в этом клиенте нет, хотя API
  принимает оба.

## Вебхуки

Поле `Webhook` есть у `PushTokenRequest`, `VoIPTokenRequest`, `EmailRequest`,
`IntegrityTokenRequest`, `AttestationTokenRequest` и `RecaptchaMobileRequest`.
Когда задача завершится, API отправит `POST` с JSON, где есть `id` и `status`
задачи; полный результат читайте методом статуса. Адрес должен быть доступен
из интернета.

## Автоматические повторы

Клиент повторяет запрос до `WithMaxRetries` раз с растущей паузой, если не
удалось соединение, истёк таймаут HTTP-клиента или API ответил 429. Это
касается всех вызовов, включая создание задач. Ключ идемпотентности есть только
у запросов регистратора (`RequestID`); у остальных `Get…Token` и `GetEmail` его
нет, поэтому повтор после таймаута может создать и оплатить вторую задачу,
если первая уже принята. Нужна гарантия «не больше одной задачи на вызов» —
ставьте `WithMaxRetries(0)` и повторяйте сами.

503 повторяется только на чтениях статуса и `GetPushes`, с учётом
`Retry-After` (не больше 30 с). `SERVICE_DISABLED` и `MAINTENANCE_MODE` не
повторяются. 503 на создании задачи возвращается сразу.

## Ошибки

Ошибки API — `*reghelp.Error` (`Status`, `Code`, `Message`, `Raw`, `Cause`,
`RetryAfter`), сравниваются через `errors.Is` с `ErrUnauthorized`,
`ErrRateLimit`, `ErrInvalidParameter`, `ErrTaskNotFound`, `ErrServiceDisabled`,
`ErrMaintenance`, `ErrExternalService`, `ErrUnavailable`, `ErrNetwork`.
`ErrNetwork` — `*Error` с `Code == "NETWORK"`: не удалось соединение или не
пришёл ответ после всех повторов, ошибка транспорта лежит в `Cause`. Отдельно:
`ErrTimeout` (истекло ожидание), `ErrInvalidJSONResult` (ответ не JSON),
ошибки контекста.
HTTP 402 (не хватает баланса) — `apiErr.Status == 402`.

`net/http` вставляет в свои ошибки адрес запроса с параметром `apiKey`.
Клиент заменяет ключ на `REDACTED` в `err.Error()`, `Message` и `Cause`
сетевой ошибки. `errors.Is` и `errors.As` по-прежнему находят исходную ошибку:
`context.DeadlineExceeded`, `*net.OpError` или `*url.Error` с очищенным
адресом. Остальные параметры остаются в адресе, в том числе логин и пароль
прокси у reCAPTCHA, поэтому сетевые ошибки таких запросов не пишите в
общедоступные логи.

## Поддержка

* Документация API: <https://reghelp.net/api-docs>
* Поддержка: support@reghelp.net, Telegram [@reghelp](https://t.me/reghelp)
* Issues: <https://github.com/REGHELPNET/reghelp-client-go/issues>
* История версий: [CHANGELOG.md](CHANGELOG.md)

Лицензия MIT, см. [LICENSE](LICENSE).
