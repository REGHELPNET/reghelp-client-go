package reghelp

import (
	"context"
	"strconv"
	"strings"
)

// UniversalRegistrarStartRequest binds one profile under /registrar/start.
// AppVersionCode is optional; zero selects the app's current version.
type UniversalRegistrarStartRequest struct {
	RegistrarSessionID string
	AppName            string
	AppVersionCode     int
	RequestID          string
}

// StartUniversalRegistrar creates or reuses a binding shared by Integrity and Attestation.
func (c *Client) StartUniversalRegistrar(ctx context.Context, req UniversalRegistrarStartRequest) (*RegistrarBindingResponse, error) {
	if err := requireText(req.RegistrarSessionID, "RegistrarSessionID"); err != nil {
		return nil, err
	}
	if err := requireText(req.AppName, "AppName"); err != nil {
		return nil, err
	}
	params := map[string]string{"registrarSessionId": req.RegistrarSessionID, "appName": req.AppName}
	if req.AppVersionCode != 0 {
		if err := validVersionCode(req.AppVersionCode); err != nil {
			return nil, err
		}
		params["appVersionCode"] = strconv.Itoa(req.AppVersionCode)
	}
	raw, err := c.doH(ctx, "/registrar/start", params, idempotencyHeaders(req.RequestID), "", false)
	if err != nil {
		return nil, err
	}
	out := &RegistrarBindingResponse{}
	if err := decode(raw, out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetUniversalRegistrarBinding reads a universal binding. An unknown session returns HTTP 404.
func (c *Client) GetUniversalRegistrarBinding(ctx context.Context, registrarSessionID string) (*RegistrarBindingResponse, error) {
	if err := requireText(registrarSessionID, "registrarSessionID"); err != nil {
		return nil, err
	}
	raw, err := c.do(ctx, "/registrar/getBinding", map[string]string{"registrarSessionId": registrarSessionID}, "", true)
	if err != nil {
		return nil, err
	}
	out := &RegistrarBindingResponse{}
	if err := decode(raw, out); err != nil {
		return nil, err
	}
	return out, nil
}

// UniversalIntegrityTokenRequest creates a Standard or Classic task under /registrar.
// TokenType defaults to Standard. Standard accepts RequestHash or Nonce;
// Classic requires Nonce. AppName is required only when opening a session.
type UniversalIntegrityTokenRequest struct {
	RegistrarSessionID string
	AppName            string
	RequestHash        string
	Nonce              string
	AppVersionCode     int
	TokenType          IntegrityTokenType
	Ref                string
	Webhook            string
	RequestID          string
}

// GetUniversalIntegrityToken creates an Integrity task on the universal binding.
func (c *Client) GetUniversalIntegrityToken(ctx context.Context, req UniversalIntegrityTokenRequest) (*BoundArtifactTaskResponse, error) {
	if err := requireText(req.RegistrarSessionID, "RegistrarSessionID"); err != nil {
		return nil, err
	}
	mode := strings.ToLower(strings.TrimSpace(string(req.TokenType)))
	switch mode {
	case "", "std", "standard", "express":
		mode = "std"
		if req.RequestHash == "" && req.Nonce == "" {
			return nil, &Error{Code: "INVALID_PARAM", Message: "RequestHash or Nonce is required for Standard Integrity"}
		}
	case "classic", "default":
		mode = "classic"
		if req.Nonce == "" {
			return nil, &Error{Code: "INVALID_PARAM", Message: "Nonce is required for Classic Integrity"}
		}
	default:
		return nil, &Error{Code: "INVALID_PARAM", Message: "TokenType must be std or classic"}
	}
	params := map[string]string{"registrarSessionId": req.RegistrarSessionID, "type": mode}
	if req.AppName != "" {
		params["appName"] = req.AppName
	}
	if req.RequestHash != "" {
		params["requestHash"] = req.RequestHash
	}
	if req.Nonce != "" {
		params["nonce"] = req.Nonce
	}
	if req.AppVersionCode != 0 {
		if err := validVersionCode(req.AppVersionCode); err != nil {
			return nil, err
		}
		params["appVersionCode"] = strconv.Itoa(req.AppVersionCode)
	}
	if req.Ref != "" {
		params["ref"] = req.Ref
	}
	if req.Webhook != "" {
		params["webHook"] = req.Webhook
	}
	raw, err := c.doH(ctx, "/registrar/integrity/getToken", params, idempotencyHeaders(req.RequestID), "", false)
	if err != nil {
		return nil, err
	}
	out := &BoundArtifactTaskResponse{}
	if err := decode(raw, out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetUniversalIntegrityStatus polls an Integrity task under the universal session.
func (c *Client) GetUniversalIntegrityStatus(ctx context.Context, taskID, registrarSessionID string) (*BoundIntegrityStatusResponse, error) {
	if err := requireText(taskID, "taskID"); err != nil {
		return nil, err
	}
	if err := requireText(registrarSessionID, "registrarSessionID"); err != nil {
		return nil, err
	}
	raw, err := c.do(ctx, "/registrar/integrity/getStatus", map[string]string{"id": taskID, "registrarSessionId": registrarSessionID}, taskID, true)
	if err != nil {
		return nil, err
	}
	out := &BoundIntegrityStatusResponse{}
	if err := decode(raw, out); err != nil {
		return nil, err
	}
	return out, nil
}

// UniversalAttestationTokenRequest creates a Key Attestation task under /registrar.
// Enc is a Base64 body to sign and accepts at most 16384 characters.
type UniversalAttestationTokenRequest struct {
	RegistrarSessionID string
	AuthKey            string
	AppName            string
	AppVersionCode     int
	APKSignatureSha256 string
	Enc                string
	Ref                string
	Webhook            string
	RequestID          string
}

// GetUniversalAttestationToken creates a Key Attestation task on the bound profile.
func (c *Client) GetUniversalAttestationToken(ctx context.Context, req UniversalAttestationTokenRequest) (*BoundArtifactTaskResponse, error) {
	if err := requireText(req.RegistrarSessionID, "RegistrarSessionID"); err != nil {
		return nil, err
	}
	if err := requireText(req.AuthKey, "AuthKey"); err != nil {
		return nil, err
	}
	if len(req.Enc) > 16384 {
		return nil, &Error{Code: "INVALID_PARAM", Message: "Enc must be at most 16384 characters"}
	}
	params := map[string]string{"registrarSessionId": req.RegistrarSessionID, "authkey": req.AuthKey}
	if req.AppName != "" {
		params["appName"] = req.AppName
	}
	if req.AppVersionCode != 0 {
		if err := validVersionCode(req.AppVersionCode); err != nil {
			return nil, err
		}
		params["appVersionCode"] = strconv.Itoa(req.AppVersionCode)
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
	raw, err := c.doH(ctx, "/registrar/attestation/getToken", params, idempotencyHeaders(req.RequestID), "", false)
	if err != nil {
		return nil, err
	}
	out := &BoundArtifactTaskResponse{}
	if err := decode(raw, out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetUniversalAttestationStatus polls for the certificate chain and optional Sign.
func (c *Client) GetUniversalAttestationStatus(ctx context.Context, taskID, registrarSessionID string) (*BoundAttestationStatusResponse, error) {
	if err := requireText(taskID, "taskID"); err != nil {
		return nil, err
	}
	if err := requireText(registrarSessionID, "registrarSessionID"); err != nil {
		return nil, err
	}
	raw, err := c.do(ctx, "/registrar/attestation/getStatus", map[string]string{"id": taskID, "registrarSessionId": registrarSessionID}, taskID, true)
	if err != nil {
		return nil, err
	}
	out := &BoundAttestationStatusResponse{}
	if err := decode(raw, out); err != nil {
		return nil, err
	}
	if legacy, _ := raw["rebindRequired"].(bool); legacy {
		out.RebindRequired = true
	}
	return out, nil
}
