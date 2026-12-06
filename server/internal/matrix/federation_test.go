package matrix

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
)

func TestSplitServerName(t *testing.T) {
	for name, want := range map[string]struct {
		host, port string
		ok         bool
	}{
		"example.org":       {"example.org", "", true},
		"example.org:8448":  {"example.org", "8448", true},
		"1.2.3.4:443":       {"1.2.3.4", "443", true},
		"[::1]":             {"[::1]", "", true},
		"[2001:db8::1]:443": {"[2001:db8::1]", "443", true},
		"":                  {"", "", false},
		"example.org:":      {"", "", false},
		"example.org:0":     {"", "", false},
		"example.org:99999": {"", "", false},
		"exa mple.org":      {"", "", false},
		"example.org/path":  {"", "", false},
		"[::1":              {"", "", false},
		"[nope]:443":        {"", "", false},
		"[::1]443":          {"", "", false},
	} {
		host, port, ok := splitServerName(name)
		if host != want.host || port != want.port || ok != want.ok {
			t.Errorf("splitServerName(%q) = %q, %q, %v; want %q, %q, %v", name, host, port, ok, want.host, want.port, want.ok)
		}
	}
}

func TestIsPublic(t *testing.T) {
	for addr, want := range map[string]bool{
		"93.184.216.34":        true,
		"2606:2800:220:1::248": true,
		"127.0.0.1":            false,
		"10.1.2.3":             false,
		"192.168.1.1":          false,
		"172.16.0.1":           false,
		"169.254.169.254":      false,
		"100.64.0.1":           false,
		"0.0.0.0":              false,
		"::1":                  false,
		"fd00::1":              false,
		"fe80::1":              false,
		"::ffff:127.0.0.1":     false,
		"::ffff:93.184.216.34": true,
		"198.18.0.1":           false,
		"240.0.0.1":            false,
		"64:ff9b::a00:1":       false,
		"2002:a00:1::1":        false,
	} {
		if got := isPublic(netip.MustParseAddr(addr)); got != want {
			t.Errorf("isPublic(%s) = %v, want %v", addr, got, want)
		}
	}
}

func TestLocateWithoutLookups(t *testing.T) {
	f := NewFederation()
	for name, want := range map[string]string{
		"example.org:8448":  "https://example.org:8448",
		"1.2.3.4":           "https://1.2.3.4:8448",
		"[2001:db8::1]:443": "https://[2001:db8::1]:443",
	} {
		dest, err := f.Locate(context.Background(), name)
		if err != nil || dest.URL != want || dest.Addr != "" {
			t.Errorf("Locate(%q) = %+v, %v; want %s", name, dest, err, want)
		}
	}
	if _, err := f.Locate(context.Background(), "not a name"); err != ErrBadServerName {
		t.Errorf("Locate of a bad name: err = %v, want ErrBadServerName", err)
	}
}

func TestOpenIDUserinfoRefusesPrivateAddresses(t *testing.T) {
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.Write([]byte(`{"sub": "@alice:example.org"}`))
	}))
	defer srv.Close()
	f := &Federation{Locate: func(context.Context, string) (Destination, error) {
		return Destination{URL: srv.URL}, nil
	}}
	if _, err := f.OpenIDUserinfo(context.Background(), "example.org", "token"); err == nil || called {
		t.Errorf("connected to %s: err = %v, called = %v", srv.URL, err, called)
	}

	f.AllowPrivate = true
	if userID, err := f.OpenIDUserinfo(context.Background(), "example.org", "token"); err != nil || userID != "@alice:example.org" {
		t.Errorf("with AllowPrivate: %q, %v", userID, err)
	}
}
