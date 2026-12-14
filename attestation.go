package reghelp

import (
	"context"
	"strconv"
)

// AttestationTokenRequest contains the parameters for
// [Client.GetAttestationToken].
//
// AuthKey is the only required field: the API fills in every field you
// leave empty. The result is an X.509 certificate chain with the KeyMint
// attestation extension (OID 1.3.6.1.4.1.11129.2.1.17) over the given
// challenge.
type AttestationTokenRequest struct {
	// AuthKey is the Google-issued challenge nonce.
	// Hex or base64 (std/url-safe), 4..512 characters.
	AuthKey string

	// Optional, 32-byte hex each.
	VerifiedBootKey  string
	VerifiedBootHash string

	// Optional APK metadata: version code (1..2147483647), package name,
	// signature digest (32-byte hex).
	APKVersionCode     int
	PackageName        string
	APKSignatureSha256 string

	// Optional base64 payload to ECDSA-sign with the leaf key. The
	// signature comes back as `Sign` in the status response.
	Enc string

	// Ref is an optional referral tag.
	Ref string
	// Webhook is an optional URL to receive completion notifications.
	Webhook string
}

// GetAttestationToken creates an Android Key Attestation task.
//
// The result is asynchronous: the returned TokenResponse carries the
// task ID; poll GetAttestationStatus (or WaitForResult with
// service="attestation") until Status == TaskStatusDone.
func (c *Client) GetAttestationToken(ctx context.Context, req AttestationTokenRequest) (*TokenResponse, error) {
	if l := len(req.AuthKey); l < 4 || l > 512 {
		return nil, &Error{Code: "INVALID_PARAM", Message: "AuthKey length must be 4..512"}
	}
	if req.APKVersionCode != 0 && (req.APKVersionCode < 1 || req.APKVersionCode > 2_147_483_647) {
		return nil, &Error{Code: "INVALID_PARAM", Message: "APKVersionCode must be in range 1..2_147_483_647"}
	}

	params := map[string]string{"authkey": req.AuthKey}
	if req.VerifiedBootKey != "" {
		params["verifiedBootKey"] = req.VerifiedBootKey
	}
	if req.VerifiedBootHash != "" {
		params["verifiedBootHash"] = req.VerifiedBootHash
	}
	if req.APKVersionCode != 0 {
		params["apkVersionCode"] = strconv.Itoa(req.APKVersionCode)
	}
	if req.PackageName != "" {
		params["packageName"] = req.PackageName
	}
	if req.APKSignatureSha256 != "" {
		params["apkSignatureSha256"] = req.APKSignatureSha256
	}
	if req.Enc != "" {
		params["enc"] = req.Enc
	}
	if req.Ref != "" {
		params["ref"] = req.Ref
	}
	if req.Webhook != "" {
		params["webHook"] = req.Webhook
	}

	raw, err := c.do(ctx, "/attestation/getToken", params, "", false)
	if err != nil {
		return nil, err
	}
	out := &TokenResponse{}
	if err := decode(raw, out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetAttestationStatus polls an Android Key Attestation task.
func (c *Client) GetAttestationStatus(ctx context.Context, taskID string) (*AttestationStatusResponse, error) {
	raw, err := c.do(ctx, "/attestation/getStatus", map[string]string{"id": taskID}, taskID, true)
	if err != nil {
		return nil, err
	}
	out := &AttestationStatusResponse{}
	if err := decode(raw, out); err != nil {
		return nil, err
	}
	return out, nil
}

