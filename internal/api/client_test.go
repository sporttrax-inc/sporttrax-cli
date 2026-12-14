package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestGetSendsIdentificationHeaders(t *testing.T) {
	var got http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Clone()
		w.Write([]byte(`{"data":[]}`))
	}))
	defer srv.Close()

	c := New(srv.URL, "1|tok", false)
	if err := c.Get(context.Background(), "/events", nil, nil); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Get("Authorization") != "Bearer 1|tok" {
		t.Errorf("Authorization = %q", got.Get("Authorization"))
	}
	if got.Get("X-SPORTTRAX-CLIENT-DEVICE-TYPE") != "cli" {
		t.Errorf("device type = %q, want cli", got.Get("X-SPORTTRAX-CLIENT-DEVICE-TYPE"))
	}
	if got.Get("X-SPORTTRAX-CLI-VERSION") == "" || got.Get("X-SPORTTRAX-CLIENT-NOW") == "" {
		t.Errorf("missing version/now headers: %v", got)
	}
	if !strings.HasPrefix(got.Get("User-Agent"), "sporttrax-cli/") {
		t.Errorf("User-Agent = %q", got.Get("User-Agent"))
	}
}

func TestGetRetriesRateLimitThenSucceeds(t *testing.T) {
	attempts := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	var out map[string]bool
	if err := New(srv.URL, "t", false).Get(context.Background(), "/meets", nil, &out); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if attempts != 2 || !out["ok"] {
		t.Fatalf("attempts=%d out=%v, want retry then success", attempts, out)
	}
}

func TestGetMapsAuthErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"message":"This token is not permitted to use the public API."}`))
	}))
	defer srv.Close()

	err := New(srv.URL, "t", false).Get(context.Background(), "/meets", nil, nil)
	if !IsAuthError(err) {
		t.Fatalf("IsAuthError = false for %v", err)
	}
	if !strings.Contains(err.Error(), "not permitted to use the public API") {
		t.Fatalf("server message not surfaced: %v", err)
	}
}

func TestGetMaintenanceHeader(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-SPORTTRAX-DOWN", "1")
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	err := New(srv.URL, "t", false).Get(context.Background(), "/meets", nil, nil)
	if err == nil || !strings.Contains(err.Error(), "maintenance") {
		t.Fatalf("maintenance header not mapped: %v", err)
	}
}

func TestGetHonorsCancellation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "5")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := New(srv.URL, "t", false).Get(ctx, "/meets", nil, nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("want context.Canceled, got %v", err)
	}
}

func TestValidateBaseURLRefusesPlaintext(t *testing.T) {
	ok := []string{
		"https://sporttrax.com",
		"https://localhost:8555",
		"http://localhost:8555",
		"http://127.0.0.1:8555",
		"http://[::1]:8555",
	}
	for _, u := range ok {
		if err := ValidateBaseURL(u); err != nil {
			t.Errorf("ValidateBaseURL(%q) = %v, want allowed", u, err)
		}
	}

	// Anything that would put a bearer token on the wire in the clear, and
	// anything whose scheme we can't reason about.
	bad := []string{
		"http://sporttrax.com",
		"http://staging.sporttrax.com",
		"http://192.168.1.10:8555",
		"ftp://sporttrax.com",
		"sporttrax.com",
		"https://user:pass@sporttrax.com",
		"https://sporttrax.com?foo=bar",
		"https://sporttrax.com#frag",
	}
	for _, u := range bad {
		if err := ValidateBaseURL(u); err == nil {
			t.Errorf("ValidateBaseURL(%q) = nil, want refusal", u)
		}
	}
}

func TestIsLoopbackHost(t *testing.T) {
	for _, h := range []string{"localhost", "localhost:8555", "127.0.0.1:9000", "[::1]:80", "::1"} {
		if !IsLoopbackHost(h) {
			t.Errorf("IsLoopbackHost(%q) = false", h)
		}
	}
	for _, h := range []string{"sporttrax.com", "192.168.1.10:8555", "notlocalhost.com"} {
		if IsLoopbackHost(h) {
			t.Errorf("IsLoopbackHost(%q) = true", h)
		}
	}
}

func TestGetRejectsOversizedResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// A well-formed but unending array: a decoder without a ceiling
		// would keep allocating until the process died.
		fmt.Fprint(w, `{"data":[`)
		chunk := strings.Repeat(`{"id":1},`, 1024)
		for written := 0; written < maxResponseBytes+len(chunk); written += len(chunk) {
			if _, err := fmt.Fprint(w, chunk); err != nil {
				return
			}
		}
	}))
	defer srv.Close()

	var out map[string]any
	err := New(srv.URL, "t", false).Get(context.Background(), "/meets", nil, &out)
	if err == nil || !strings.Contains(err.Error(), "exceeded") {
		t.Fatalf("want size-limit error, got %v", err)
	}
}

func TestListReportsHasMore(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("cursor") == "" {
			fmt.Fprint(w, `{"data": [{"id": 1}, {"id": 2}], "links": {"next": "/x?cursor=p2"}}`)
			return
		}
		fmt.Fprint(w, `{"data": [{"id": 3}], "links": {"next": null}}`)
	}))
	defer srv.Close()
	c := New(srv.URL, "t", false)

	// Limit hit while a next cursor exists: more available.
	res, err := c.List(context.Background(), "/things", nil, 2)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(res.Items) != 2 || !res.HasMore {
		t.Fatalf("want 2 items with HasMore=true, got %d/%v", len(res.Items), res.HasMore)
	}

	// Depleting everything: no more.
	res, err = c.List(context.Background(), "/things", nil, 0)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(res.Items) != 3 || res.HasMore {
		t.Fatalf("want 3 items with HasMore=false, got %d/%v", len(res.Items), res.HasMore)
	}
}

func TestHostNormalizesCase(t *testing.T) {
	got, err := Host("https://SportTrax.COM:8443/path")
	if err != nil {
		t.Fatalf("Host: %v", err)
	}
	if got != "sporttrax.com:8443" {
		t.Fatalf("Host = %q, want sporttrax.com:8443", got)
	}
}

func TestGetRefusesCrossHostRedirect(t *testing.T) {
	var originHits, targetHits atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		targetHits.Add(1)
		w.Write([]byte(`{"ok":true}`))
	}))
	defer target.Close()

	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		originHits.Add(1)
		http.Redirect(w, r, target.URL+"/public-api/v1/meets", http.StatusFound)
	}))
	defer origin.Close()

	err := New(origin.URL, "secret-token", false).Get(context.Background(), "/meets", nil, nil)
	if err == nil || !strings.Contains(err.Error(), "cross-host redirect") {
		t.Fatalf("want cross-host redirect refusal, got %v", err)
	}
	if originHits.Load() != 1 {
		t.Fatalf("refused redirect must not be retried, got %d origin requests", originHits.Load())
	}
	if targetHits.Load() != 0 {
		t.Fatalf("redirect target must never be contacted, got %d hits", targetHits.Load())
	}
}

func TestGetRefusesHTTPSDowngradeRedirect(t *testing.T) {
	var httpHits atomic.Int32
	plain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpHits.Add(1)
		w.Write([]byte(`{"ok":true}`))
	}))
	defer plain.Close()

	tlsSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Redirect to http:// on the same host to test scheme downgrade
		// specifically (distinct from cross-host).
		downgraded := "http://" + r.Host + "/public-api/v1/meets"
		http.Redirect(w, r, downgraded, http.StatusFound)
	}))
	defer tlsSrv.Close()

	c := New(tlsSrv.URL, "secret-token", true)
	err := c.Get(context.Background(), "/meets", nil, nil)
	if err == nil || !strings.Contains(err.Error(), "downgrades") {
		t.Fatalf("want scheme-downgrade refusal, got %v", err)
	}
	if httpHits.Load() != 0 {
		t.Fatalf("plaintext target must never be contacted, got %d hits", httpHits.Load())
	}
}

func TestGetAllowsSameHostRedirect(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/public-api/v1/old" {
			http.Redirect(w, r, "/public-api/v1/new", http.StatusMovedPermanently)
			return
		}
		w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	var out map[string]bool
	if err := New(srv.URL, "t", false).Get(context.Background(), "/old", nil, &out); err != nil {
		t.Fatalf("same-host redirect should succeed: %v", err)
	}
	if !out["ok"] {
		t.Fatalf("unexpected payload: %v", out)
	}
}

func TestRetryAfterParsing(t *testing.T) {
	for header, want := range map[string]time.Duration{
		"0":   0,
		"5":   5 * time.Second,
		"-1":  2 * time.Second,
		"abc": 2 * time.Second,
		"":    2 * time.Second,
	} {
		resp := &http.Response{Header: http.Header{}}
		if header != "" {
			resp.Header.Set("Retry-After", header)
		}
		if got := retryAfter(resp); got != want {
			t.Errorf("retryAfter(%q) = %v, want %v", header, got, want)
		}
	}
}

func TestListStopsOnPaginationLoop(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		// Always points back to the same cursor, which would loop forever
		// under --limit all without cycle detection.
		fmt.Fprint(w, `{"data": [{"id": 1}], "links": {"next": "/things?cursor=stuck"}}`)
	}))
	defer srv.Close()

	_, err := New(srv.URL, "t", false).List(context.Background(), "/things", nil, 0)
	if err == nil || !strings.Contains(err.Error(), "pagination loop") {
		t.Fatalf("want pagination loop error, got %v", err)
	}
	if hits.Load() != 2 {
		t.Fatalf("expected 2 requests before detecting loop, got %d", hits.Load())
	}
}

func TestHostStripsTrailingDot(t *testing.T) {
	for input, want := range map[string]string{
		"https://sporttrax.com.":          "sporttrax.com",
		"https://SportTrax.COM.:443":      "sporttrax.com:443",
		"https://staging.sporttrax.com..": "staging.sporttrax.com",
	} {
		got, err := Host(input)
		if err != nil || got != want {
			t.Errorf("Host(%q) = %q err=%v, want %q", input, got, err, want)
		}
	}
}

func TestValidateBaseURLRejectsWhitespaceAndTraversal(t *testing.T) {
	for _, bad := range []string{
		"https://sporttrax.com/foo bar",
		"https://sporttrax.com/../admin",
		"https://.",
		"https://sporttrax.com\n",
	} {
		if err := ValidateBaseURL(bad); err == nil {
			t.Errorf("ValidateBaseURL(%q) = nil, want error", bad)
		}
	}
}

func TestRetryAfterHandlesHugeValuesWithoutOverflow(t *testing.T) {
	for _, header := range []string{"91", "9223372037", "999999999999999999999999"} {
		resp := &http.Response{Header: http.Header{}}
		resp.Header.Set("Retry-After", header)
		if got := retryAfter(resp); got <= maxRetryAfter {
			t.Errorf("retryAfter(%q) = %v, want > %v", header, got, maxRetryAfter)
		}
	}
}

func TestStatusErrorSanitizesServerMessageAndHeaders(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"message":"denied \u001b]0;pwned\u0007\u202eok"}`))
	}))
	defer srv.Close()

	err := New(srv.URL, "t", false).Get(context.Background(), "/meets", nil, nil)
	if err == nil {
		t.Fatal("want error")
	}
	if strings.ContainsAny(err.Error(), "\x1b\x07\u202e") {
		t.Fatalf("status error leaked control/bidi sequence: %q", err.Error())
	}
	if !strings.Contains(err.Error(), "denied ok") {
		t.Fatalf("unexpected sanitized error: %q", err.Error())
	}

	header := http.Header{}
	header.Set("Retry-After", "60\x1b[2J")
	err = statusError(http.StatusTooManyRequests, header, nil)
	if strings.ContainsRune(err.Error(), 0x1b) {
		t.Fatalf("Retry-After error leaked escape sequence: %q", err.Error())
	}
}

func TestListEnforcesCumulativeCaps(t *testing.T) {
	origPages := maxListPages
	maxListPages = 3
	t.Cleanup(func() { maxListPages = origPages })

	var pageNum atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := pageNum.Add(1)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"data":[{"id":%d}],"links":{"next":"/things?cursor=c%d"}}`, n, n)
	}))
	defer srv.Close()

	_, err := New(srv.URL, "t", false).List(context.Background(), "/things", nil, 0)
	if err == nil || !strings.Contains(err.Error(), "page list limit") {
		t.Fatalf("want page-limit error, got %v", err)
	}

	maxListPages = origPages
	origBytes := maxListBytes
	maxListBytes = 32
	t.Cleanup(func() { maxListBytes = origBytes })

	_, err = New(srv.URL, "t", false).List(context.Background(), "/things", nil, 0)
	if err == nil || !strings.Contains(err.Error(), "list limit") {
		t.Fatalf("want byte-limit error, got %v", err)
	}
}

func TestCheckRedirectRejectsCredentialsAndUnsupportedSchemes(t *testing.T) {
	origin, err := http.NewRequest(http.MethodGet, "https://sporttrax.com/public-api/v1/meets", nil)
	if err != nil {
		t.Fatal(err)
	}
	via := []*http.Request{origin}

	for _, target := range []string{
		"https://user:pass@sporttrax.com/public-api/v1/meets",
		"file://sporttrax.com/etc/passwd",
		"ftp://sporttrax.com/public-api/v1/meets",
	} {
		req, err := http.NewRequest(http.MethodGet, target, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := checkRedirect(req, via); !errors.Is(err, errRedirectRefused) {
			t.Errorf("checkRedirect(%q) = %v, want errRedirectRefused", target, err)
		}
	}
}

func TestInsecureClientClonesDefaultTransport(t *testing.T) {
	c := New("https://localhost:8555", "t", true)
	tr, ok := c.HTTP.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("expected *http.Transport, got %T", c.HTTP.Transport)
	}
	if tr.Proxy == nil || tr.TLSHandshakeTimeout == 0 {
		t.Fatalf("insecure transport must clone http.DefaultTransport (proxySet=%v TLSHandshakeTimeout=%v)", tr.Proxy != nil, tr.TLSHandshakeTimeout)
	}
}
