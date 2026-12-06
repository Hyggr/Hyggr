package matrix

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Federation reaches other homeservers over the Matrix federation API, to
// check who an OpenID token belongs to. The server names it's given come from
// whoever calls our API, so it only connects to public addresses: never to
// this machine or the private network it's on.
type Federation struct {
	// Locate finds where a homeserver serves the federation API. Tests replace
	// it; NewFederation's follows the spec's server discovery.
	Locate func(ctx context.Context, serverName string) (Destination, error)
	// AllowPrivate lets it connect to private and loopback addresses, for
	// tests with a homeserver on this machine.
	AllowPrivate bool
}

// Destination is where a homeserver serves the federation API.
type Destination struct {
	// URL is the base URL, e.g. "https://matrix.example.org:8448". Its host is
	// the name the TLS certificate must be for.
	URL string
	// Addr is the address to connect to instead of URL's host, from an SRV
	// record, or "".
	Addr string
}

// NewFederation returns a Federation that finds homeservers the way the
// Matrix spec says.
func NewFederation() *Federation {
	f := &Federation{}
	f.Locate = f.locate
	return f
}

// ErrBadServerName is returned for a server name that isn't one.
var ErrBadServerName = errors.New("matrix: not a server name")

// OpenIDUserinfo asks a homeserver who an OpenID token it issued belongs to.
// The user ID it answers with must be on that homeserver: a token the
// homeserver doesn't know gives an *Error with the code "M_UNKNOWN_TOKEN".
func (f *Federation) OpenIDUserinfo(ctx context.Context, serverName, token string) (string, error) {
	if _, _, ok := splitServerName(serverName); !ok {
		return "", ErrBadServerName
	}
	dest, err := f.Locate(ctx, serverName)
	if err != nil {
		return "", err
	}
	path := "/_matrix/federation/v1/openid/userinfo?access_token=" + url.QueryEscape(token)
	var res struct {
		Sub string `json:"sub"`
	}
	if err := f.getJSON(ctx, dest, path, false, &res); err != nil {
		return "", err
	}
	return ownUser(serverName, res.Sub)
}

// ownUser returns the user ID a homeserver's userinfo answered with, if it's
// one of that homeserver's own: a homeserver can only vouch for its users. If
// not, it's as if the token were unknown.
func ownUser(serverName, sub string) (string, error) {
	if !strings.HasPrefix(sub, "@") || UserServer(sub) != serverName {
		return "", &Error{
			Status:  http.StatusUnauthorized,
			Code:    "M_UNKNOWN_TOKEN",
			Message: fmt.Sprintf("%s vouched for %q, which isn't one of its users", serverName, sub),
		}
	}
	return sub, nil
}

// VerifyOpenID returns the user an OpenID token belongs to, asking the
// homeserver serverName that issued it. Our own homeserver is asked directly,
// as it serves the federation API next to the client API.
func (b *Bot) VerifyOpenID(ctx context.Context, serverName, token string) (string, error) {
	if serverName != UserServer(b.UserID) {
		return b.Federation.OpenIDUserinfo(ctx, serverName, token)
	}
	var res struct {
		Sub string `json:"sub"`
	}
	path := "/_matrix/federation/v1/openid/userinfo?access_token=" + url.QueryEscape(token)
	if err := b.do(ctx, "GET", path, "", nil, &res); err != nil {
		return "", err
	}
	return ownUser(serverName, res.Sub)
}

// UserServer is the server name in a user ID: "example.org" for
// "@alice:example.org", or "" if it has none.
func UserServer(userID string) string {
	_, server, ok := strings.Cut(userID, ":")
	if !ok {
		return ""
	}
	return server
}

// locate is the spec's server discovery
// (https://spec.matrix.org/latest/server-server-api/#resolving-server-names),
// without the deprecated _matrix._tcp SRV record.
func (f *Federation) locate(ctx context.Context, serverName string) (Destination, error) {
	host, port, ok := splitServerName(serverName)
	switch {
	case !ok:
		return Destination{}, ErrBadServerName
	case isIPLiteral(host) || port != "":
		return Destination{URL: "https://" + net.JoinHostPort(trimBrackets(host), defaultPort(port))}, nil
	}
	if delegated, ok := f.wellKnown(ctx, host); ok {
		host, port, _ = splitServerName(delegated)
		if isIPLiteral(host) || port != "" {
			return Destination{URL: "https://" + net.JoinHostPort(trimBrackets(host), defaultPort(port))}, nil
		}
	}
	// A target of "." means there's no such service (RFC 2782).
	if _, srvs, err := net.DefaultResolver.LookupSRV(ctx, "matrix-fed", "tcp", host); err == nil && len(srvs) > 0 && srvs[0].Target != "." {
		srvPort := strconv.Itoa(int(srvs[0].Port))
		return Destination{
			URL:  "https://" + net.JoinHostPort(host, srvPort),
			Addr: net.JoinHostPort(strings.TrimSuffix(srvs[0].Target, "."), srvPort),
		}, nil
	}
	return Destination{URL: "https://" + net.JoinHostPort(host, "8448")}, nil
}

// wellKnown is the server a hostname delegates federation to in its
// /.well-known/matrix/server, if it does.
func (f *Federation) wellKnown(ctx context.Context, host string) (string, bool) {
	var res struct {
		Server string `json:"m.server"`
	}
	err := f.getJSON(ctx, Destination{URL: "https://" + host}, "/.well-known/matrix/server", true, &res)
	if err != nil {
		return "", false
	}
	if _, _, ok := splitServerName(res.Server); !ok {
		return "", false
	}
	return res.Server, true
}

// getJSON GETs path from dest and decodes the JSON response into out.
func (f *Federation) getJSON(ctx context.Context, dest Destination, path string, followRedirects bool, out any) error {
	req, err := http.NewRequestWithContext(ctx, "GET", dest.URL+path, nil)
	if err != nil {
		return err
	}
	res, err := f.client(dest, followRedirects).Do(req)
	if err != nil {
		// Without the URL, which can carry a token.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return fmt.Errorf("matrix: GET %s: %w", dest.URL, err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	if err != nil {
		return fmt.Errorf("matrix: reading %s: %w", dest.URL, err)
	}
	if res.StatusCode != http.StatusOK {
		mxErr := &Error{Status: res.StatusCode, Message: res.Status}
		var e struct {
			Code    string `json:"errcode"`
			Message string `json:"error"`
		}
		if json.Unmarshal(body, &e) == nil {
			mxErr.Code = e.Code
			if e.Message != "" {
				mxErr.Message = e.Message
			}
		}
		return mxErr
	}
	return json.Unmarshal(body, out)
}

// client is an HTTP client for one request to dest. It connects to dest.Addr
// if set, and refuses private addresses unless AllowPrivate is set.
func (f *Federation) client(dest Destination, followRedirects bool) *http.Client {
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	if !f.AllowPrivate {
		dialer.Control = refusePrivate
	}
	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			if dest.Addr != "" {
				addr = dest.Addr
			}
			return dialer.DialContext(ctx, network, addr)
		},
		TLSHandshakeTimeout: 10 * time.Second,
		DisableKeepAlives:   true,
	}
	c := &http.Client{Transport: transport, Timeout: 15 * time.Second}
	if !followRedirects {
		c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	}
	return c
}

// refusePrivate is a net.Dialer Control that refuses to connect to addresses
// that aren't on the public internet.
func refusePrivate(network, address string, _ syscall.RawConn) error {
	addrPort, err := netip.ParseAddrPort(address)
	if err != nil {
		return err
	}
	if !isPublic(addrPort.Addr()) {
		return fmt.Errorf("matrix: refusing to connect to %s, which isn't a public address", address)
	}
	return nil
}

// notPublic are ranges that aren't on the public internet but that netip
// doesn't count as private: carrier-grade NAT, special-purpose and reserved
// IPv4 ranges, and IPv6 ranges that embed an IPv4 address (NAT64, 6to4,
// Teredo), which could lead to a private one.
var notPublic = []netip.Prefix{
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("2001::/32"),
	netip.MustParsePrefix("2002::/16"),
}

func isPublic(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return false
	}
	for _, p := range notPublic {
		if p.Contains(ip) {
			return false
		}
	}
	return true
}

// splitServerName splits a server name, such as "example.org",
// "example.org:8448" or "[::1]:8448", into its host and port ("" if none). ok is
// false if it isn't a valid server name.
func splitServerName(name string) (host, port string, ok bool) {
	host = name
	if strings.HasPrefix(name, "[") {
		end := strings.Index(name, "]")
		if end < 0 {
			return "", "", false
		}
		host, port = name[:end+1], strings.TrimPrefix(name[end+1:], ":")
		if name[end+1:] != "" && !strings.HasPrefix(name[end+1:], ":") {
			return "", "", false
		}
		if _, err := netip.ParseAddr(trimBrackets(host)); err != nil {
			return "", "", false
		}
	} else if h, p, found := strings.Cut(name, ":"); found {
		host, port = h, p
	}
	if port != "" {
		if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
			return "", "", false
		}
	} else if strings.HasSuffix(name, ":") {
		return "", "", false
	}
	if strings.HasPrefix(host, "[") {
		return host, port, true
	}
	if host == "" || len(host) > 255 {
		return "", "", false
	}
	for _, r := range host {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '.') {
			return "", "", false
		}
	}
	return host, port, true
}

func isIPLiteral(host string) bool {
	_, err := netip.ParseAddr(trimBrackets(host))
	return err == nil
}

func trimBrackets(host string) string {
	return strings.TrimSuffix(strings.TrimPrefix(host, "["), "]")
}

func defaultPort(port string) string {
	if port == "" {
		return "8448"
	}
	return port
}
