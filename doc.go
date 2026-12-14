// Package reghelp is the Go client for the REGHelp Key API
// (https://api.reghelp.net): push and VoIP push tokens, notifications
// received on an issued token, iCloud and Gmail addresses with verification
// codes, Google Play Integrity tokens, Android Key Attestation, reCAPTCHA
// Mobile and the provider registrar API. It has no dependencies outside the
// standard library.
//
// # Quick start
//
//	cli := reghelp.New(os.Getenv("REGHELP_API_KEY"))
//	ctx := context.Background()
//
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
//	res, err := cli.WaitForResult(ctx, task.ID, reghelp.ServicePush, 180*time.Second, 2*time.Second)
//	if err != nil {
//	    log.Fatal(err)
//	}
//	st := res.(*reghelp.PushStatusResponse)
//	log.Printf("%s %s", st.Status, st.Token)
//
// Every paid service works the same way: a Get…Token call creates a task and
// returns its ID, the matching Get…Status call (or [Client.WaitForResult])
// reads the result. Notifications sent to an issued push token are read with
// [Client.GetPushes] and [Client.WaitForPush]; those calls are free.
//
// See the README for the full reference and examples/basic for a runnable
// demo.
package reghelp
