package platform_test

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"

	"github.com/taoworklabs/mmerp/internal/platform"
)

func clientOf(t *testing.T, trusted []netip.Prefix, remote, forwarded string) platform.Client {
	t.Helper()
	var got platform.Client
	h := platform.ClientMiddleware(trusted)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		var ok bool
		if got, ok = platform.ClientFrom(r.Context()); !ok {
			t.Fatal("no client in ctx")
		}
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = remote
	req.Header.Set("User-Agent", "test-agent")
	if forwarded != "" {
		req.Header.Set("X-Forwarded-For", forwarded)
	}
	h.ServeHTTP(httptest.NewRecorder(), req)
	return got
}

var lan = []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}

func TestClientDirect(t *testing.T) {
	c := clientOf(t, nil, "203.0.113.5:4000", "")
	if c.IP != netip.MustParseAddr("203.0.113.5") || c.UserAgent != "test-agent" {
		t.Fatalf("client = %+v", c)
	}
}

func TestClientTrustedProxy(t *testing.T) {
	if c := clientOf(t, lan, "10.0.0.2:4000", "198.51.100.7, 10.0.0.9"); c.IP != netip.MustParseAddr("198.51.100.7") {
		t.Fatalf("client = %+v", c)
	}
}

func TestClientIgnoresUntrustedForwardedFor(t *testing.T) {
	if c := clientOf(t, lan, "203.0.113.5:4000", "10.1.1.1"); c.IP != netip.MustParseAddr("203.0.113.5") {
		t.Fatalf("client = %+v", c)
	}
	// A forged left-most entry behind a trusted proxy is not taken either.
	if c := clientOf(t, lan, "10.0.0.2:4000", "10.9.9.9, 198.51.100.7"); c.IP != netip.MustParseAddr("198.51.100.7") {
		t.Fatalf("client = %+v", c)
	}
}

// A proxy may add its own X-Forwarded-For line instead of appending to the client's.
func TestClientForwardedForOnSeveralLines(t *testing.T) {
	var got platform.Client
	h := platform.ClientMiddleware(lan)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { got, _ = platform.ClientFrom(r.Context()) }))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "10.0.0.2:4000"
	req.Header.Add("X-Forwarded-For", "198.51.100.7")
	req.Header.Add("X-Forwarded-For", "203.0.113.9")
	h.ServeHTTP(httptest.NewRecorder(), req)
	if got.IP != netip.MustParseAddr("203.0.113.9") {
		t.Fatalf("client = %+v, want the proxy's line", got)
	}
}

func TestClientDropsZone(t *testing.T) {
	if c := clientOf(t, nil, "[fe80::1%eth0]:4000", ""); c.IP != netip.MustParseAddr("fe80::1") {
		t.Fatalf("client = %+v", c)
	}
}
