package reghelp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
)

// The binding response carries the pinned profile, the session's hold on it
// and the session's keybox id.
func TestStartRegistrar_BindingCarriesProfileLeaseAndKeybox(t *testing.T) {
	cli, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/whatsapp/registrar/start" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status":             "pending_integrity",
			"registrarSessionId": "session-0001",
			"profile_id":         "prof-42",
			"device_profile": map[string]any{
				"profile_id": "prof-42", "model": "Pixel 8", "brand": "google",
				"android_sdk": 35, "os_patch": "2026-11-05",
			},
			"keyboxDeviceId": "kb_00ff11",
			"lease_until":    "2026-12-14T21:30:00+00:00",
		})
	})
	bnd, err := cli.StartRegistrar(context.Background(), StartRegistrarRequest{
		Provider: "whatsapp", RegistrarSessionID: "session-0001",
		AppName: "wa", AppVersionCode: 251234000,
	})
	if err != nil {
		t.Fatal(err)
	}
	if bnd.ProfileID != "prof-42" {
		t.Errorf("ProfileID = %q", bnd.ProfileID)
	}
	if bnd.LeaseUntil != "2026-12-14T21:30:00+00:00" {
		t.Errorf("LeaseUntil = %q", bnd.LeaseUntil)
	}
	if bnd.KeyboxDeviceID != "kb_00ff11" {
		t.Errorf("KeyboxDeviceID = %q", bnd.KeyboxDeviceID)
	}
	if bnd.DeviceProfile["model"] != "Pixel 8" {
		t.Errorf("DeviceProfile = %#v", bnd.DeviceProfile)
	}
}

// An attestation task asked for before a profile is pinned is refused by the
// API with HTTP 409 PROFILE_NOT_BOUND, which reaches the caller as an *Error.
func TestGetBoundAttestationToken_ProfileNotBound(t *testing.T) {
	cli, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(409)
		_ = json.NewEncoder(w).Encode(map[string]any{"detail": "PROFILE_NOT_BOUND"})
	})
	_, err := cli.GetBoundAttestationToken(context.Background(), BoundAttestationTokenRequest{
		Provider: "whatsapp", RegistrarSessionID: "session-0001",
		AuthKey: "challenge", AppName: "wa", AppVersionCode: 251234000,
	})
	var apiErr *Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("want *Error, got %v", err)
	}
	if apiErr.Status != 409 || apiErr.Code != "PROFILE_NOT_BOUND" {
		t.Fatalf("got %#v", apiErr)
	}
}

// APKSignatureSha256 is optional: when empty the parameter is left out so the
// API can fill it in for the current release.
func TestGetBoundAttestationToken_SignatureOptional(t *testing.T) {
	for name, sig := range map[string]string{
		"omitted": "",
		"given":   strings.Repeat("ab", 32),
	} {
		t.Run(name, func(t *testing.T) {
			cli, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if got, ok := r.URL.Query()["apkSignatureSha256"]; ok != (sig != "") {
					t.Errorf("apkSignatureSha256 present = %v (%q), want %v", ok, got, sig != "")
				} else if sig != "" && got[0] != sig {
					t.Errorf("apkSignatureSha256 = %q, want %q", got[0], sig)
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"status": "success", "id": "t1"})
			})
			if _, err := cli.GetBoundAttestationToken(context.Background(), BoundAttestationTokenRequest{
				Provider: "whatsapp", RegistrarSessionID: "session-0001",
				AuthKey: "challenge", AppName: "wa", AppVersionCode: 251234000,
				APKSignatureSha256: sig,
			}); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestGetBoundIntegrityToken_UnknownTokenType(t *testing.T) {
	var hits int32
	cli, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "success", "id": "t1"})
	})
	_, err := cli.GetBoundIntegrityToken(context.Background(), BoundIntegrityTokenRequest{
		Provider: "whatsapp", RegistrarSessionID: "session-0001", AppName: "wa",
		Nonce: strings.Repeat("a", 32), AppVersionCode: 251234000, TokenType: "premium",
	})
	if !errors.Is(err, ErrInvalidParameter) {
		t.Fatalf("want ErrInvalidParameter, got %v", err)
	}
	if n := atomic.LoadInt32(&hits); n != 0 {
		t.Fatalf("no request may be sent, got %d", n)
	}
}

func TestGetBoundIntegrityToken_KnownTokenTypes(t *testing.T) {
	for tt, wantType := range map[IntegrityTokenType]string{
		"":                        "",
		IntegrityTokenTypeStd:     "std",
		"standard":                "std",
		IntegrityTokenTypeClassic: "classic",
		"CLASSIC":                 "classic",
	} {
		t.Run(string(tt), func(t *testing.T) {
			cli, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if got := r.URL.Query().Get("type"); got != wantType {
					t.Errorf("type = %q, want %q", got, wantType)
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"status": "success", "id": "t1"})
			})
			if _, err := cli.GetBoundIntegrityToken(context.Background(), BoundIntegrityTokenRequest{
				Provider: "whatsapp", RegistrarSessionID: "session-0001", AppName: "wa",
				Nonce: strings.Repeat("a", 32), AppVersionCode: 251234000, TokenType: tt,
			}); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// A result that does not belong to the session's current profile comes back as
// a readable error status, not as an HTTP error.
func TestGetBoundIntegrityStatus_ProfileMismatch(t *testing.T) {
	cli, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "t1", "status": "error", "message": "PROFILE_MISMATCH",
		})
	})
	st, err := cli.GetBoundIntegrityStatus(context.Background(), "whatsapp", "t1", "session-0001")
	if err != nil {
		t.Fatal(err)
	}
	if st.Status != TaskStatusError || st.Message != "PROFILE_MISMATCH" {
		t.Fatalf("got %#v", st)
	}
}
