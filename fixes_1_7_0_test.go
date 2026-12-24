package reghelp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// secretKey is long and distinctive so a leak cannot hide in other text; the
// "+" and "/" make its query-escaped form differ from the raw one.
const secretKey = "sk_live+9f3c/Ab12Cd34Ef56Gh78"

// assertNoKey fails if the key, raw or query-escaped, is in any error of the
// Unwrap chain.
func assertNoKey(t *testing.T, err error) {
	t.Helper()
	escaped := url.QueryEscape(secretKey)
	for e := err; e != nil; e = errors.Unwrap(e) {
		msg := e.Error()
		if strings.Contains(msg, secretKey) || strings.Contains(msg, escaped) {
			t.Fatalf("API key leaked in %T: %q", e, msg)
		}
	}
	var apiErr *Error
	if errors.As(err, &apiErr) && apiErr.Cause != nil {
		msg := apiErr.Cause.Error()
		if strings.Contains(msg, secretKey) || strings.Contains(msg, escaped) {
			t.Fatalf("API key leaked in Cause: %q", msg)
		}
	}
}

// closedServerURL returns the URL of a server that no longer listens.
func closedServerURL(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.NotFoundHandler())
	u := srv.URL
	srv.Close()
	return u
}

// ── 1. ErrNetwork ───────────────────────────────────────────────────────────

func TestErrNetwork_MatchesNetworkCode(t *testing.T) {
	if !errors.Is(&Error{Code: "NETWORK"}, ErrNetwork) {
		t.Fatal(`*Error{Code:"NETWORK"} must match ErrNetwork`)
	}
	for _, e := range []*Error{
		{Status: 401, Code: "UNAUTHORIZED"},
		{Status: 503},
		{Code: "UNKNOWN_ERROR"},
	} {
		if errors.Is(e, ErrNetwork) {
			t.Errorf("%v must not match ErrNetwork", e)
		}
	}
}

func TestErrNetwork_FailedConnection(t *testing.T) {
	cli := New("test-key", WithBaseURL(closedServerURL(t)), WithMaxRetries(0))
	_, err := cli.GetBalance(context.Background())
	if err == nil {
		t.Fatal("expected a network error")
	}
	if !errors.Is(err, ErrNetwork) {
		t.Fatalf("want errors.Is(err, ErrNetwork), got %v", err)
	}
	var apiErr *Error
	if !errors.As(err, &apiErr) || apiErr.Code != "NETWORK" || apiErr.Cause == nil {
		t.Fatalf(`want *Error{Code:"NETWORK"} with Cause, got %#v`, err)
	}
	// HealthCheck reports the same kind of error.
	if _, err := cli.HealthCheck(context.Background()); !errors.Is(err, ErrNetwork) {
		t.Fatalf("HealthCheck: want ErrNetwork, got %v", err)
	}
}

func TestErrNetwork_NotOnHTTPError(t *testing.T) {
	cli, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "error", "id": "UNAUTHORIZED"})
	})
	_, err := cli.GetBalance(context.Background())
	if err == nil || errors.Is(err, ErrNetwork) {
		t.Fatalf("an HTTP 401 is not a network error, got %v", err)
	}
}

// ── 2. WithTimeout in any order ─────────────────────────────────────────────

func TestWithTimeout_AnyOrderWithHTTPClient(t *testing.T) {
	transport := &http.Transport{}
	for name, opts := range map[string][]Option{
		"timeout first": {WithTimeout(7 * time.Second), WithHTTPClient(&http.Client{Transport: transport})},
		"timeout last":  {WithHTTPClient(&http.Client{Transport: transport}), WithTimeout(7 * time.Second)},
	} {
		t.Run(name, func(t *testing.T) {
			cli := New("k", opts...)
			if cli.httpClient.Timeout != 7*time.Second {
				t.Fatalf("Timeout = %v, want 7s", cli.httpClient.Timeout)
			}
			if cli.httpClient.Transport != transport {
				t.Fatal("the supplied client's Transport must be kept")
			}
		})
	}
}

func TestWithTimeout_DoesNotModifySuppliedClient(t *testing.T) {
	supplied := &http.Client{Timeout: 3 * time.Second}
	cli := New("k", WithTimeout(9*time.Second), WithHTTPClient(supplied))
	if supplied.Timeout != 3*time.Second {
		t.Fatalf("supplied client changed: Timeout = %v", supplied.Timeout)
	}
	if cli.httpClient.Timeout != 9*time.Second {
		t.Fatalf("client Timeout = %v, want 9s", cli.httpClient.Timeout)
	}
}

func TestWithTimeout_AbsentKeepsSuppliedClient(t *testing.T) {
	supplied := &http.Client{Timeout: 3 * time.Second}
	cli := New("k", WithHTTPClient(supplied))
	if cli.httpClient != supplied {
		t.Fatal("without WithTimeout the supplied client is used as is")
	}
	if def := New("k"); def.httpClient.Timeout != 30*time.Second {
		t.Fatalf("default Timeout = %v, want 30s", def.httpClient.Timeout)
	}
}

func TestWithTimeout_BeforeHTTPClientTakesEffect(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(func() { close(release); srv.Close() })

	cli := New("k",
		WithTimeout(50*time.Millisecond),
		WithHTTPClient(&http.Client{}), // no Timeout of its own
		WithBaseURL(srv.URL),
		WithMaxRetries(0),
	)
	// The context is a safety net so a lost timeout fails here instead of
	// hanging the test run; the client timeout must fire long before it.
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, err := cli.GetBalance(ctx)
	if ctx.Err() != nil {
		t.Fatal("timeout not applied: the call ran until the context expired")
	}
	if !errors.Is(err, ErrNetwork) {
		t.Fatalf("want a network error from the timeout, got %v", err)
	}
	var ue *url.Error
	if !errors.As(err, &ue) || !ue.Timeout() {
		t.Fatalf("want a timeout *url.Error in the chain, got %v", err)
	}
}

// ── 3. API key redacted from transport errors ───────────────────────────────

func TestNetworkError_RedactsAPIKey_DialFailure(t *testing.T) {
	cli := New(secretKey, WithBaseURL(closedServerURL(t)), WithMaxRetries(0))
	_, err := cli.GetBalance(context.Background())
	if err == nil {
		t.Fatal("expected a network error")
	}
	assertNoKey(t, err)
	if !strings.Contains(err.Error(), "apiKey="+redacted) {
		t.Fatalf("want apiKey=%s in the message, got %q", redacted, err.Error())
	}
	var ue *url.Error
	if !errors.As(err, &ue) {
		t.Fatalf("want a *url.Error in the chain, got %v", err)
	}
	if !strings.Contains(ue.URL, "apiKey="+redacted) {
		t.Fatalf("url.Error.URL not redacted: %q", ue.URL)
	}
	var opErr *net.OpError
	if !errors.As(err, &opErr) {
		t.Fatalf("errors.As must still reach *net.OpError, got %v", err)
	}
}

func TestNetworkError_RedactsAPIKey_ContextDeadline(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(func() { close(release); srv.Close() })

	cli := New(secretKey, WithBaseURL(srv.URL), WithMaxRetries(0))
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, err := cli.GetBalance(ctx)
	if err == nil {
		t.Fatal("expected an error")
	}
	assertNoKey(t, err)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("errors.Is(err, context.DeadlineExceeded) must hold, got %v", err)
	}
	if !errors.Is(err, ErrNetwork) {
		t.Fatalf("want ErrNetwork, got %v", err)
	}
}

// keyQuotingTransport fails every request with an error that quotes the URL,
// as a custom RoundTripper might.
type keyQuotingTransport struct{ cause error }

func (k keyQuotingTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return nil, fmt.Errorf("proxy refused %s: %w", r.URL, k.cause)
}

func TestNetworkError_RedactsAPIKey_InWrappedError(t *testing.T) {
	cause := errors.New("proxy says no")
	cli := New(secretKey,
		WithHTTPClient(&http.Client{Transport: keyQuotingTransport{cause: cause}}),
		WithMaxRetries(0),
	)
	_, err := cli.GetBalance(context.Background())
	if err == nil {
		t.Fatal("expected an error")
	}
	assertNoKey(t, err)
	if !errors.Is(err, cause) {
		t.Fatalf("errors.Is must still reach the transport's cause, got %v", err)
	}
	if !errors.Is(err, ErrNetwork) {
		t.Fatalf("want ErrNetwork, got %v", err)
	}
	if !strings.Contains(err.Error(), "proxy says no") {
		t.Fatalf("the rest of the message must stay, got %q", err.Error())
	}
}

func TestNetworkError_RetriesStillRedacted(t *testing.T) {
	cli := New(secretKey, WithBaseURL(closedServerURL(t)), WithMaxRetries(2), WithRetryDelay(time.Millisecond))
	_, err := cli.GetBalance(context.Background())
	if err == nil {
		t.Fatal("expected a network error")
	}
	assertNoKey(t, err)
}

func TestRedactError_LeavesCleanErrorsAlone(t *testing.T) {
	cli := New(secretKey)
	plain := errors.New("connection reset by peer")
	if got := cli.redactError(plain); got != plain {
		t.Fatalf("an error without the key must be returned as is, got %#v", got)
	}
	if got := New("").redactError(plain); got != plain {
		t.Fatal("an empty key redacts nothing")
	}
}

// ── 4. RebindRequired ───────────────────────────────────────────────────────

func TestBoundAttestationStatus_RebindRequired(t *testing.T) {
	for name, tc := range map[string]struct {
		body map[string]any
		want bool
	}{
		"rebind_required": {map[string]any{"status": "error", "message": "KEYBOX_REBIND_REQUIRED", "rebind_required": true}, true},
		"legacy":          {map[string]any{"status": "error", "rebindRequired": true}, true},
		"absent":          {map[string]any{"status": "done", "keyboxDeviceId": "kb_0011"}, false},
		"false":           {map[string]any{"status": "done", "rebind_required": false}, false},
	} {
		t.Run(name, func(t *testing.T) {
			cli, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/whatsapp/attestation/getStatus" {
					t.Errorf("unexpected path %s", r.URL.Path)
				}
				_ = json.NewEncoder(w).Encode(tc.body)
			})
			st, err := cli.GetBoundAttestationStatus(context.Background(), "whatsapp", "task-1", "session-0001")
			if err != nil {
				t.Fatal(err)
			}
			if st.RebindRequired != tc.want {
				t.Fatalf("RebindRequired = %v, want %v", st.RebindRequired, tc.want)
			}
		})
	}
}

// ── 5. Proxy password limit ─────────────────────────────────────────────────

func TestProxyConfig_PasswordLimit128(t *testing.T) {
	base := ProxyConfig{Type: ProxyTypeHTTP, Address: "p.example.com", Port: 8080}
	ok := base
	ok.Password = strings.Repeat("p", 128)
	if err := ok.Validate(); err != nil {
		t.Fatalf("128 chars must pass: %v", err)
	}
	long := base
	long.Password = strings.Repeat("p", 129)
	if err := long.Validate(); err == nil {
		t.Fatal("129 chars must be rejected")
	}
}

func TestRecaptchaMobile_LongProxyPasswordNotSent(t *testing.T) {
	var hits int32
	cli, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "success", "id": "t"})
	})
	_, err := cli.GetRecaptchaMobileToken(context.Background(), RecaptchaMobileRequest{
		AppName: "org.telegram.messenger", AppDevice: AppDeviceAndroid, AppKey: "6Lc", AppAction: "login",
		Proxy: &ProxyConfig{Type: ProxyTypeHTTP, Address: "p.example.com", Port: 8080, Password: strings.Repeat("p", 129)},
	})
	if err == nil {
		t.Fatal("expected a validation error")
	}
	if n := atomic.LoadInt32(&hits); n != 0 {
		t.Fatalf("no request may be sent, got %d", n)
	}
}

// ── 6. Unknown TokenType ────────────────────────────────────────────────────

func TestGetIntegrityToken_UnknownTokenType(t *testing.T) {
	var hits int32
	cli, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "success", "id": "t"})
	})
	_, err := cli.GetIntegrityToken(context.Background(), IntegrityTokenRequest{
		AppName: "wa", AppDevice: AppDeviceAndroid, Nonce: strings.Repeat("a", 32),
		AppVersionCode: 1, TokenType: "premium",
	})
	if !errors.Is(err, ErrInvalidParameter) {
		t.Fatalf("want ErrInvalidParameter, got %v", err)
	}
	var apiErr *Error
	if !errors.As(err, &apiErr) || apiErr.Code != "INVALID_PARAM" {
		t.Fatalf(`want *Error{Code:"INVALID_PARAM"}, got %#v`, err)
	}
	if n := atomic.LoadInt32(&hits); n != 0 {
		t.Fatalf("no request may be sent, got %d", n)
	}
}

func TestGetIntegrityToken_KnownTokenTypes(t *testing.T) {
	for tt, wantType := range map[IntegrityTokenType]string{
		"":                        "",
		IntegrityTokenTypeClassic: "",
		"default":                 "",
		"CLASSIC":                 "",
		IntegrityTokenTypeStd:     "std",
		"standard":                "std",
		"express":                 "std",
		"STD":                     "std",
	} {
		t.Run(string(tt), func(t *testing.T) {
			cli, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if got := r.URL.Query().Get("type"); got != wantType {
					t.Errorf("type = %q, want %q", got, wantType)
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"status": "success", "id": "t"})
			})
			if _, err := cli.GetIntegrityToken(context.Background(), IntegrityTokenRequest{
				AppName: "wa", AppDevice: AppDeviceAndroid, Nonce: strings.Repeat("a", 32),
				AppVersionCode: 1, TokenType: tt,
			}); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// ── Version ─────────────────────────────────────────────────────────────────

func TestDefaultUserAgentVersion(t *testing.T) {
	if ua := New("k").userAgent; ua != "reghelp-client-go/1.10.0" {
		t.Fatalf("default User-Agent = %q", ua)
	}
}
