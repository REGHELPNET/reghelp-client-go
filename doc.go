// Package reghelp is the official Go SDK for the REGHelp Key API — push tokens
// (APNS, FCM), reCAPTCHA Mobile, Google Play Integrity,
// iCloud Hide My Email, Gmail OAuth and VoIP push, with typed errors,
// configurable retries and zero external dependencies.
//
// It mirrors the Python SDK (github.com/REGHELPNET/reghelp_client) in feature
// coverage and method naming while following Go idioms: context-first APIs,
// typed errors via [errors.As] / [errors.Is], and stdlib-only HTTP transport.
//
// # Quick start
//
//	cli := reghelp.New("your_api_key")
//
//	ctx := context.Background()
//	bal, err := cli.GetBalance(ctx)
//	if err != nil {
//	    log.Fatal(err)
//	}
//	log.Printf("balance: %.4f %s", bal.Balance, bal.Currency)
//
//	task, err := cli.GetPushToken(ctx, reghelp.PushTokenRequest{
//	    AppName:   "tgiOS",
//	    AppDevice: reghelp.AppDeviceIOS,
//	})
//	if err != nil {
//	    log.Fatal(err)
//	}
//	status, err := cli.WaitForResult(ctx, task.ID, reghelp.ServicePush, 180*time.Second, 2*time.Second)
//	if err != nil {
//	    log.Fatal(err)
//	}
//	log.Printf("push token: %s", status.(*reghelp.PushStatusResponse).Token)
//
// Notifications that arrive on an issued push token are read separately, with
// GetPushes and WaitForPush — readable only when the token was registered
// without a secret, since a registered key makes Telegram encrypt the body. The
// paid result of a push task is the token, so
// those calls are free and write nothing.
//
// All services (Push, VoIP, Email, Integrity, RecaptchaMobile) are
// supported. See examples/basic for an end-to-end demo.
package reghelp
