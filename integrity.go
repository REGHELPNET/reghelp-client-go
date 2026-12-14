package reghelp

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

// IntegrityTokenRequest contains the parameters for [Client.GetIntegrityToken].
//
// AppVersionCode is required: the APK versionCode of the target app.
// Valid range: 1..2_147_483_647.
//
// TokenType selects the Play Integrity request:
//   - "" or [IntegrityTokenTypeClassic] — classic request; the `type`
//     parameter is not sent.
//   - [IntegrityTokenTypeStd] (or "standard", "express") — standard request,
//     sent as `type=std`.
//
// Values are case-insensitive; "default" is the same as classic. Any other
// value is rejected with an INVALID_PARAM error ([ErrInvalidParameter])
// before a request is sent.
type IntegrityTokenRequest struct {
	AppName        string
	AppDevice      AppDevice
	Nonce          string // URL-safe Base64, 16..500 chars
	AppVersionCode int    // 1..2_147_483_647 (mandatory)
	AndroidSDK     int    // optional Android API level, 1..100; zero omits it
	TokenType      IntegrityTokenType
	Ref            string
	Webhook        string
}

// GetIntegrityToken creates a Play Integrity attestation task.
func (c *Client) GetIntegrityToken(ctx context.Context, req IntegrityTokenRequest) (*TokenResponse, error) {
	if req.AppVersionCode < 1 || req.AppVersionCode > 2_147_483_647 {
		return nil, &Error{Code: "INVALID_PARAM", Message: "AppVersionCode must be in range 1..2_147_483_647"}
	}
	if req.AndroidSDK < 0 || req.AndroidSDK > 100 {
		return nil, &Error{Code: "INVALID_PARAM", Message: "AndroidSDK must be in range 1..100 when set"}
	}
	if l := len(req.Nonce); l < 16 || l > 500 {
		return nil, &Error{Code: "INVALID_PARAM", Message: fmt.Sprintf("Nonce length must be 16..500, got %d", l)}
	}

	params := map[string]string{
		"appName":        req.AppName,
		"appDevice":      string(req.AppDevice),
		"nonce":          req.Nonce,
		"appVersionCode": strconv.Itoa(req.AppVersionCode),
	}
	if req.AndroidSDK != 0 {
		params["androidSdk"] = strconv.Itoa(req.AndroidSDK)
	}
	// Server default is Classic; only forward `type` for the STD/express flow.
	switch strings.ToLower(string(req.TokenType)) {
	case "std", "standard", "express":
		params["type"] = "std"
	case "", "classic", "default":
		// omit
	default:
		return nil, &Error{Code: "INVALID_PARAM", Message: fmt.Sprintf("unknown TokenType %q: use classic or std", req.TokenType)}
	}
	if req.Ref != "" {
		params["ref"] = req.Ref
	}
	if req.Webhook != "" {
		params["webHook"] = req.Webhook
	}

	raw, err := c.do(ctx, "/integrity/getToken", params, "", false)
	if err != nil {
		return nil, err
	}
	out := &TokenResponse{}
	if err := decode(raw, out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetIntegrityStatus polls a Play Integrity task.
func (c *Client) GetIntegrityStatus(ctx context.Context, taskID string) (*IntegrityStatusResponse, error) {
	raw, err := c.do(ctx, "/integrity/getStatus", map[string]string{"id": taskID}, taskID, true)
	if err != nil {
		return nil, err
	}
	out := &IntegrityStatusResponse{}
	if err := decode(raw, out); err != nil {
		return nil, err
	}
	return out, nil
}
