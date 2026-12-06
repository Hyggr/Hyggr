package matrix

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Federation reaches homeservers over the Matrix federation API, to check who
// an OpenID token belongs to. The server names it's given come from whoever
// calls our API, so it only connects to public addresses, never to this
// machine or the private network it's on, except for a trusted Destination.
type Federation struct {
	// OwnServerName is our homeserver's server name, which is reached at
	// OwnURL directly instead of through server discovery.
	OwnServerName, OwnURL string
	// Locate finds where any other homeserver serves the federation API. Nil
	// follows the spec's server discovery; tests replace it.
	Locate func(ctx context.Context, serverName string) (Destination, error)
}

// Destination is where a homeserver serves the federation API.
type Destination struct {
	// URL is the base URL, e.g. "https://matrix.example.org:8448". Its host is
	// the name the TLS certificate must be for.
	URL string
	// Addr is the address to connect to instead of URL's host, from an SRV
	// record, or "".
	Addr string
	// Trusted lets it be on a private address, like our own homeserver.
	Trusted bool
}

// ErrBadServerName is returned for a server name that isn't one.
var ErrBadServerName = errors.New("matrix: not a server name")

// OpenIDUserinfo asks the homeserver serverName who an OpenID token it issued
// belongs to. The user ID it answers with must be on that homeserver: a token
// the homeserver doesn't know gives an *Error with the code "M_UNKNOWN_TOKEN".
func (f *Federation) OpenIDUserinfo(ctx context.Context, serverName, token string) (string, error) {
	host, port, ok := splitServerName(serverName)
	if !ok {
		return "", ErrBadServerName
	}
	var dest Destination
	var err error
	switch {
	case serverName == f.OwnServerName:
		dest = Destination{URL: f.OwnURL, Trusted: true}
	case f.Locate != nil:
		dest, err = f.Locate(ctx, serverName)
	default:
		dest = f.locate(ctx, host, port)
	}
	if err != nil {
		return "", err
	}
	var res struct {
		Sub string `json:"sub"`
	}
	path := "/_matrix/federation/v1/openid/userinfo?access_token=" + url.QueryEscape(token)
	if err := f.client(dest, false).do(ctx, "GET", path, "", nil, &res); err != nil {
		return "", err
	}
	// A homeserver can only vouch for its own users.
	if !strings.HasPrefix(res.Sub, "@") || UserServer(res.Sub) != serverName {
		return "", &Error{
			Status:  http.StatusUnauthorized,
			Code:    "M_UNKNOWN_TOKEN",
			Message: fmt.Sprintf("%s vouched for %q, which isn't one of its users", serverName, res.Sub),
		}
	}
	return res.Sub, nil
}

// UserServer is the server name in a user ID: "example.org" for
// "@alice:example.org", or "" if it has none.
func UserServer(userID string) string {
	_, server, _ := strings.Cut(userID, ":")
	return server
}

// locate is the spec's server discovery
// (https://spec.matrix.org/latest/server-server-api/#resolving-server-names)
// for a server name's host and port, without the deprecated _matrix._tcp SRV
// record.
func (f *Federation) locate(ctx context.Context, host, port string) Destination {
	if !isIPLiteral(host) && port == "" {
		host, port = f.wellKnown(ctx, host, port)
	}
	if isIPLiteral(host) || port != "" {
		return Destination{URL: "https://" + net.JoinHostPort(host, cmp.Or(port, "8448"))}
	}
	// A target of "." means there's no such service (RFC 2782).
	if _, srvs, err := net.DefaultResolver.LookupSRV(ctx, "matrix-fed", "tcp", host); err == nil && len(srvs) > 0 && srvs[0].Target != "." {
		srvPort := strconv.Itoa(int(srvs[0].Port))
		return Destination{
			URL:  "https://" + net.JoinHostPort(host, srvPort),
			Addr: net.JoinHostPort(strings.TrimSuffix(srvs[0].Target, "."), srvPort),
		}
	}
	return Destination{URL: "https://" + net.JoinHostPort(host, "8448")}
}

// wellKnown is the host and port a hostname delegates federation to in its
// /.well-known/matrix/server, or the ones it's given if it doesn't.
func (f *Federation) wellKnown(ctx context.Context, host, port string) (string, string) {
	var res struct {
		Server string `json:"m.server"`
	}
	err := f.client(Destination{URL: "https://" + host}, true).
		do(ctx, "GET", "/.well-known/matrix/server", "", nil, &res)
	if err != nil {
		return host, port
	}
	if h, p, ok := splitServerName(res.Server); ok {
		return h, p
	}
	return host, port
}

// client is a Client for requests to dest. It connects to dest.Addr if set,
// and only to public addresses unless dest is trusted.
func (f *Federation) client(dest Destination, followRedirects bool) *Client {
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	if !dest.Trusted {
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
	return &Client{baseURL: strings.TrimRight(dest.URL, "/"), http: c}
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
// "example.org:8448" or "[::1]:8448", into its host (without brackets) and
// port ("" if none). ok is false if it isn't a valid server name.
func splitServerName(name string) (host, port string, ok bool) {
	host = name
	if i := strings.LastIndexByte(name, ':'); i > strings.LastIndexByte(name, ']') {
		host, port = name[:i], name[i+1:]
		if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
			return "", "", false
		}
	}
	if inner, isIPv6 := strings.CutPrefix(host, "["); isIPv6 {
		ip, closed := strings.CutSuffix(inner, "]")
		if _, err := netip.ParseAddr(ip); !closed || err != nil {
			return "", "", false
		}
		return ip, port, true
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
	_, err := netip.ParseAddr(host)
	return err == nil
}
