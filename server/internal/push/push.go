// Package push is Hyggr's Matrix push gateway. The web app registers each
// device as a pusher on the user's homeserver, pointing here. The homeserver
// decides what notifies (the user's push rules) and posts each notification to
// Path; the gateway sends it on to the browser's push service as Web Push,
// which the service worker shows.
package push

import (
	"context"
	"crypto/ecdh"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/SherClockHolmes/webpush-go"
)

// Path is where homeservers post notifications (the Push Gateway API).
const Path = "/_matrix/push/v1/notify"

// AppID is the app_id of the pushers the web app registers.
const AppID = "hyggr.web"

// maxDevices caps the devices one request may ask to push to. Synapse sends one;
// anyone can call the gateway, so it shouldn't fan out much further.
const maxDevices = 10

// GenerateKeys makes a new VAPID key pair.
func GenerateKeys() (public, private string, err error) {
	private, public, err = webpush.GenerateVAPIDKeys()
	return public, private, err
}

// Gateway receives notifications from homeservers and delivers them.
type Gateway struct {
	// PublicKey and PrivateKey are the VAPID pair subscriptions were made with.
	PublicKey, PrivateKey string
	// Contact is how push services can reach whoever runs the server: an
	// https URL or an email address.
	Contact string
	// Client sends to push services. Nil uses one that doesn't follow redirects.
	Client webpush.HTTPClient
	// Allowed says whether an endpoint is a push service. Nil allows only the
	// browsers' own (IsPushService).
	Allowed func(endpoint string) bool
}

// notification is what a homeserver posts, as far as the gateway reads it.
type notification struct {
	EventID           string   `json:"event_id"`
	RoomID            string   `json:"room_id"`
	Type              string   `json:"type"`
	Sender            string   `json:"sender"`
	SenderDisplayName string   `json:"sender_display_name"`
	RoomName          string   `json:"room_name"`
	Content           *content `json:"content"` // nil when the homeserver leaves it out
	Counts            struct {
		Unread int `json:"unread"`
	} `json:"counts"`
	Devices []device `json:"devices"`
}

// content is the part of an event's content the gateway reads; decoding only
// these fields skips the rest, however large.
type content struct {
	MsgType   string `json:"msgtype"`
	Body      string `json:"body"`
	RelatesTo struct {
		RelType string `json:"rel_type"`
	} `json:"m.relates_to"`
}

// device is one pusher. For Web Push the pushkey is the browser's public key
// (p256dh), and data holds the rest of the subscription.
type device struct {
	AppID   string `json:"app_id"`
	Pushkey string `json:"pushkey"`
	Data    struct {
		Endpoint string `json:"endpoint"`
		Auth     string `json:"auth"`
	} `json:"data"`
}

// payload is what the service worker gets (web/public/push-sw.js).
type payload struct {
	Title   string `json:"title"`
	Body    string `json:"body"`
	RoomID  string `json:"room_id"`
	EventID string `json:"event_id"`
	Unread  int    `json:"unread"`
}

func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Notification notification `json:"notification"`
	}
	// Well above the largest event: the homeserver retries a refused notification
	// for up to a day, holding back the device's later ones meanwhile.
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"errcode": "M_NOT_JSON", "error": "invalid notification"})
		return
	}
	rejected := g.notify(r.Context(), req.Notification)
	writeJSON(w, http.StatusOK, map[string][]string{"rejected": rejected})
}

// notify delivers n to its devices and returns the pushkeys of those that are
// gone for good, so the homeserver removes their pushers.
func (g *Gateway) notify(ctx context.Context, n notification) []string {
	rejected := []string{}
	title, body, ok := summarize(n)
	if !ok {
		return rejected
	}
	message, err := json.Marshal(payload{Title: title, Body: body, RoomID: n.RoomID, EventID: n.EventID, Unread: n.Counts.Unread})
	if err != nil {
		slog.Error("encoding a push", "err", err)
		return rejected
	}
	devices := n.Devices
	if len(devices) > maxDevices {
		devices = devices[:maxDevices]
	}
	for _, d := range devices {
		if d.AppID != AppID {
			continue
		}
		if !g.deliver(ctx, d, message) {
			rejected = append(rejected, d.Pushkey)
		}
	}
	return rejected
}

// deliver sends message to one device. It returns false if the device is gone
// for good, or isn't a push service at all.
func (g *Gateway) deliver(ctx context.Context, d device, message []byte) bool {
	allowed := g.Allowed
	if allowed == nil {
		allowed = IsPushService
	}
	if !validKeys(d) || !allowed(d.Data.Endpoint) {
		return false
	}
	client := g.Client
	if client == nil {
		client = defaultClient
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	res, err := webpush.SendNotificationWithContext(ctx, message, &webpush.Subscription{
		Endpoint: d.Data.Endpoint,
		Keys:     webpush.Keys{P256dh: d.Pushkey, Auth: d.Data.Auth},
	}, &webpush.Options{
		HTTPClient:      client,
		Subscriber:      g.Contact,
		VAPIDPublicKey:  g.PublicKey,
		VAPIDPrivateKey: g.PrivateKey,
		TTL:             24 * 60 * 60,
		Urgency:         webpush.UrgencyNormal,
	})
	if err != nil {
		// Maybe a passing problem: keep the pusher.
		slog.Warn("sending a push", "host", hostOf(d.Data.Endpoint), "err", err)
		return true
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode == http.StatusNotFound, res.StatusCode == http.StatusGone:
		return false
	case res.StatusCode >= 300:
		slog.Warn("a push service refused a push", "host", hostOf(d.Data.Endpoint), "status", res.StatusCode)
	}
	return true
}

// validKeys says whether d's subscription keys can be encrypted to: a P-256
// public key and a 16-byte auth secret, base64url-encoded.
func validKeys(d device) bool {
	key, err1 := decodeBase64URL(d.Pushkey)
	auth, err2 := decodeBase64URL(d.Data.Auth)
	if err1 != nil || err2 != nil || len(auth) != 16 {
		return false
	}
	_, err := ecdh.P256().NewPublicKey(key)
	return err == nil
}

// decodeBase64URL reads base64url with or without padding, as browsers differ.
func decodeBase64URL(s string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(strings.TrimRight(s, "="))
}

var defaultClient = &http.Client{
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// pushHosts and pushSuffixes are the browsers' push services.
var (
	pushHosts = []string{
		"fcm.googleapis.com",                // Chrome, Edge on Android, Samsung Internet
		"android.googleapis.com",            // older Chrome subscriptions
		"updates.push.services.mozilla.com", // Firefox
		"web.push.apple.com",                // Safari, iOS Home Screen apps
	}
	pushSuffixes = []string{".notify.windows.com", ".push.apple.com"}
)

// IsPushService says whether endpoint is a browser's push service. Anyone can
// call the gateway, so it only ever posts to those, never to an address a
// caller picks.
func IsPushService(endpoint string) bool {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.User != nil || (u.Port() != "" && u.Port() != "443") {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if net.ParseIP(host) != nil {
		return false
	}
	for _, h := range pushHosts {
		if host == h {
			return true
		}
	}
	for _, s := range pushSuffixes {
		if strings.HasSuffix(host, s) {
			return true
		}
	}
	return false
}

func hostOf(endpoint string) string {
	if u, err := url.Parse(endpoint); err == nil {
		return u.Host
	}
	return ""
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("writing a push gateway response", "err", err)
	}
}
