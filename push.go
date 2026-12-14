package reghelp

import "context"

// PushTokenRequest contains the parameters for [Client.GetPushToken].
type PushTokenRequest struct {
	AppName    string    // e.g. "tgiOS", "tg", "tg_beta", "tg_x"
	AppDevice  AppDevice // AppDeviceIOS / AppDeviceAndroid
	AppVersion string    // optional
	AppBuild   string    // optional
	Ref        string    // optional referral tag
	Webhook    string    // optional notification URL
}

// GetPushToken creates an asynchronous task for an APNS / FCM push token.
func (c *Client) GetPushToken(ctx context.Context, req PushTokenRequest) (*TokenResponse, error) {
	params := map[string]string{
		"appName":    req.AppName,
		"appDevice":  string(req.AppDevice),
		"appVersion": req.AppVersion,
		"appBuild":   req.AppBuild,
		"ref":        req.Ref,
		"webHook":    req.Webhook,
	}
	raw, err := c.do(ctx, "/push/getToken", params, "", false)
	if err != nil {
		return nil, err
	}
	out := &TokenResponse{}
	if err := decode(raw, out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetPushStatus polls a push-token task.
func (c *Client) GetPushStatus(ctx context.Context, taskID string) (*PushStatusResponse, error) {
	raw, err := c.do(ctx, "/push/getStatus", map[string]string{"id": taskID}, taskID, true)
	if err != nil {
		return nil, err
	}
	out := &PushStatusResponse{}
	if err := decode(raw, out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetPushes reads the notifications received on an issued push token.
//
// Free: the paid result of a push task is the token, so this call never
// changes the task, charges or refunds, and it may be polled faster than the
// status.
//
// A nil PushesUntil means this task has no reception and no notification will
// appear for it; that is a normal answer, not an error. A non-empty
// PushesClosed means reception has ended and polling can stop.
//
// Whether a body is readable depends on how the token was registered with
// Telegram: account.registerDevice takes a secret. Without one, which plain
// APNs (token_type=1) allows, Telegram sends the alert in the clear with the
// code in aps.alert. With a 256-byte key, required for FCM (token_type=2) and
// VoIP (token_type=9) and always set by the official clients, Telegram
// encrypts the body: the ciphertext arrives in a "p" field, next to fields the
// transport adds itself (google.c.sender.id on FCM). REGHelp does not have
// that key and cannot decrypt the body.
//
// A /pushVoip/getToken task id is accepted too.
func (c *Client) GetPushes(ctx context.Context, taskID string) (*PushListResponse, error) {
	raw, err := c.do(ctx, "/push/getPushes", map[string]string{"id": taskID}, taskID, true)
	if err != nil {
		return nil, err
	}
	out := &PushListResponse{}
	if err := decode(raw, out); err != nil {
		return nil, err
	}
	return out, nil
}

// SetPushStatusResult is the parsed envelope returned by SetPushStatus.
type SetPushStatusResult struct {
	Success bool
	// Balance is set when the API returned an updated balance, on a "success"
	// or an "error" envelope.
	Balance *float64
	// Raw is the original decoded JSON envelope, in case the caller needs more.
	Raw map[string]any
}

// SetPushStatus reports a push token that did not work, for a refund under the
// service rules.
// Status is one of [PushStatusType] values (NOSMS, FLOOD, BANNED, 2FA).
// PhoneNumber must be in E.164 format.
func (c *Client) SetPushStatus(ctx context.Context, taskID, phoneNumber string, status PushStatusType) (*SetPushStatusResult, error) {
	params := map[string]string{
		"id":     taskID,
		"number": phoneNumber,
		"status": string(status),
	}
	raw, err := c.do(ctx, "/push/setStatus", params, taskID, true)
	if err != nil {
		return nil, err
	}
	res := &SetPushStatusResult{Raw: raw}
	if b, ok := raw["balance"].(float64); ok {
		bb := b
		res.Balance = &bb
	}
	switch asString(raw["status"]) {
	case "success":
		res.Success = true
	case "error":
		// Refund-with-balance is allowed by the server; surface as Success=true
		// when balance is present.
		if res.Balance != nil {
			res.Success = true
		}
	}
	return res, nil
}
