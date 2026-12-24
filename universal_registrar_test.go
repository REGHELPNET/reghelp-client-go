package reghelp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
)

func TestUniversalRegistrarFlowAndLargeEnc(t *testing.T) {
	enc := strings.Repeat("A", 8192)
	var paths []string
	cli, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		q := r.URL.Query()
		if q.Get("registrarSessionId") != "session-0001" {
			t.Errorf("unexpected session: %q", q.Get("registrarSessionId"))
		}
		switch r.URL.Path {
		case "/registrar/start":
			if q.Get("appName") != "wa" || q.Has("appVersionCode") {
				t.Errorf("unexpected start params: %v", q)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "pending_integrity", "registrarSessionId": "session-0001"})
		case "/registrar/getBinding":
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "bound", "profile_id": "prof-42"})
		case "/registrar/integrity/getToken":
			if q.Get("type") != "std" || q.Get("requestHash") != "hash-example" || q.Has("nonce") {
				t.Errorf("unexpected integrity params: %v", q)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "integrity-task", "status": "success"})
		case "/registrar/integrity/getStatus":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "integrity-task", "status": "done", "token": "token-example"})
		case "/registrar/attestation/getToken":
			if q.Get("authkey") != "YWJjZA==" || q.Get("enc") != enc || q.Has("appName") {
				t.Error("attestation params lost or changed")
			}
			if q.Get("ref") != "developer-code" || q.Get("webHook") != "https://example.test/hook" || r.Header.Get("Idempotency-Key") != "stable-operation-id" {
				t.Error("optional attestation parameters lost or changed")
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "attestation-task", "status": "success"})
		case "/registrar/attestation/getStatus":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "attestation-task", "status": "done", "authorization": "chain", "sign": "signature"})
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
	})
	ctx := context.Background()
	binding, err := cli.StartUniversalRegistrar(ctx, UniversalRegistrarStartRequest{RegistrarSessionID: "session-0001", AppName: "wa"})
	if err != nil || binding.RegistrarSessionID != "session-0001" {
		t.Fatalf("start: %#v %v", binding, err)
	}
	got, err := cli.GetUniversalRegistrarBinding(ctx, "session-0001")
	if err != nil || got.ProfileID != "prof-42" {
		t.Fatalf("binding: %#v %v", got, err)
	}
	task, err := cli.GetUniversalIntegrityToken(ctx, UniversalIntegrityTokenRequest{RegistrarSessionID: "session-0001", RequestHash: "hash-example"})
	if err != nil {
		t.Fatal(err)
	}
	status, err := cli.GetUniversalIntegrityStatus(ctx, task.ID, "session-0001")
	if err != nil || status.Token != "token-example" {
		t.Fatalf("integrity: %#v %v", status, err)
	}
	att, err := cli.GetUniversalAttestationToken(ctx, UniversalAttestationTokenRequest{RegistrarSessionID: "session-0001", AuthKey: "YWJjZA==", Enc: enc, Ref: "developer-code", Webhook: "https://example.test/hook", RequestID: "stable-operation-id"})
	if err != nil {
		t.Fatal(err)
	}
	result, err := cli.GetUniversalAttestationStatus(ctx, att.ID, "session-0001")
	if err != nil || result.Sign != "signature" {
		t.Fatalf("attestation: %#v %v", result, err)
	}
	if len(paths) != 6 {
		t.Fatalf("got %d requests, want 6", len(paths))
	}
}

func TestUniversalRegistrarClassicUsesNonce(t *testing.T) {
	cli, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.URL.Path != "/registrar/integrity/getToken" || q.Get("type") != "classic" || q.Get("nonce") != "classic-nonce" || q.Has("requestHash") {
			t.Errorf("unexpected classic request: %s %v", r.URL.Path, q)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "task"})
	})
	_, err := cli.GetUniversalIntegrityToken(context.Background(), UniversalIntegrityTokenRequest{RegistrarSessionID: "session-0001", Nonce: "classic-nonce", TokenType: IntegrityTokenTypeClassic})
	if err != nil {
		t.Fatal(err)
	}
}

func TestUniversalAttestationEncBoundary(t *testing.T) {
	hits := 0
	cli, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		hits++
		if n := len(r.URL.Query().Get("enc")); n != 16384 {
			t.Errorf("enc length = %d, want 16384", n)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "task"})
	})
	ctx := context.Background()
	_, err := cli.GetUniversalAttestationToken(ctx, UniversalAttestationTokenRequest{RegistrarSessionID: "session-0001", AuthKey: "YWJjZA==", Enc: strings.Repeat("A", 16384)})
	if err != nil {
		t.Fatal(err)
	}
	_, err = cli.GetUniversalAttestationToken(ctx, UniversalAttestationTokenRequest{RegistrarSessionID: "session-0001", AuthKey: "YWJjZA==", Enc: strings.Repeat("A", 16385)})
	if !errors.Is(err, ErrInvalidParameter) || hits != 1 {
		t.Fatalf("oversized enc: error=%v, requests=%d", err, hits)
	}
}

func TestWhatsAppRoutePreserves8192CharacterBodySignature(t *testing.T) {
	enc := strings.Repeat("A", 8192)
	cli, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/whatsapp/attestation/getToken":
			if r.URL.Query().Get("enc") != enc {
				t.Error("enc was lost or changed")
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "attestation-task"})
		case "/whatsapp/attestation/getStatus":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "attestation-task", "status": "done", "sign": "signature"})
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
	})
	ctx := context.Background()
	task, err := cli.GetBoundAttestationToken(ctx, BoundAttestationTokenRequest{Provider: "whatsapp", RegistrarSessionID: "session-0001", AuthKey: "YWJjZA==", AppName: "wa", AppVersionCode: 251234000, Enc: enc})
	if err != nil {
		t.Fatal(err)
	}
	status, err := cli.GetBoundAttestationStatus(ctx, "whatsapp", task.ID, "session-0001")
	if err != nil || status.Sign != "signature" {
		t.Fatalf("status: %#v %v", status, err)
	}
}
