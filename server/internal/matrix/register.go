package matrix

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
)

// Session is a logged-in Matrix account: what a client needs to act as it.
type Session struct {
	UserID      string `json:"userId"`
	AccessToken string `json:"accessToken"`
	DeviceID    string `json:"deviceId"`
}

// Register creates an account through Synapse's shared-secret admin API, which
// works although normal sign-up is closed, and returns a session for it.
//
// Synapse hands out a nonce (valid once), and the request carries an HMAC of the
// nonce and the account details keyed with the shared secret. The secret itself
// is never sent. See
// https://element-hq.github.io/synapse/latest/admin_api/register_api.html
func (c *Client) Register(ctx context.Context, username, password, displayName string, admin bool) (Session, error) {
	const path = "/_synapse/admin/v1/register"
	var n struct {
		Nonce string `json:"nonce"`
	}
	if err := c.do(ctx, "GET", path, "", nil, &n); err != nil {
		return Session{}, err
	}

	var res struct {
		UserID      string `json:"user_id"`
		AccessToken string `json:"access_token"`
		DeviceID    string `json:"device_id"`
	}
	err := c.do(ctx, "POST", path, "", map[string]any{
		"nonce":       n.Nonce,
		"username":    username,
		"password":    password,
		"displayname": displayName,
		"admin":       admin,
		"mac":         registrationMAC(c.sharedSecret, n.Nonce, username, password, admin),
	}, &res)
	if err != nil {
		return Session{}, err
	}
	return Session{UserID: res.UserID, AccessToken: res.AccessToken, DeviceID: res.DeviceID}, nil
}

// registrationMAC is the HMAC-SHA1 Synapse expects: the nonce, username,
// password and admin flag joined by NUL bytes, keyed with the shared secret.
func registrationMAC(secret, nonce, username, password string, admin bool) string {
	flag := "notadmin"
	if admin {
		flag = "admin"
	}
	mac := hmac.New(sha1.New, []byte(secret))
	mac.Write([]byte(strings.Join([]string{nonce, username, password, flag}, "\x00")))
	return hex.EncodeToString(mac.Sum(nil))
}

// RegisterGuest creates the account for a name on an event's participant
// list: a readable user ID made from the name plus a random suffix ("Søren"
// becomes @soeren-3f9a:server). Its password is derived from the shared secret
// (guestPassword), so nothing has to be stored to log in as it later, with
// LoginGuest. It returns the new user ID; the registration's own login is
// dropped.
func (c *Client) RegisterGuest(ctx context.Context, displayName string) (userID string, err error) {
	base := Slugify(displayName)
	if base == "" {
		base = "guest"
	}
	for attempt := 0; ; attempt++ {
		// A short suffix first, a longer one if short ones keep colliding.
		suffixBytes := 2
		if attempt >= 3 {
			suffixBytes = 4
		}
		username := base + "-" + hex.EncodeToString(randomBytes(suffixBytes))
		s, err := c.Register(ctx, username, guestPassword(c.sharedSecret, username), displayName, false)
		if err == nil {
			_ = c.do(ctx, "POST", "/_matrix/client/v3/logout", s.AccessToken, struct{}{}, nil)
			return s.UserID, nil
		}
		if !HasCode(err, "M_USER_IN_USE") || attempt >= 5 {
			return "", err
		}
	}
}

// LoginGuest logs in to an account RegisterGuest made, on a new device each
// time, so every phone or laptop that picks the name has its own login and
// encryption keys.
//
// clientIP is the guest's own address, passed on as X-Forwarded-For. Synapse
// limits logins per address, and without it every guest would count as this
// server's. "" sends none.
func (c *Client) LoginGuest(ctx context.Context, userID, clientIP string) (Session, error) {
	username, _, _ := strings.Cut(strings.TrimPrefix(userID, "@"), ":")
	var res struct {
		UserID      string `json:"user_id"`
		AccessToken string `json:"access_token"`
		DeviceID    string `json:"device_id"`
	}
	var header http.Header
	if clientIP != "" {
		header = http.Header{"X-Forwarded-For": {clientIP}}
	}
	err := c.send(ctx, "POST", "/_matrix/client/v3/login", "", header, map[string]any{
		"type":                        "m.login.password",
		"identifier":                  map[string]string{"type": "m.id.user", "user": username},
		"password":                    guestPassword(c.sharedSecret, username),
		"initial_device_display_name": "Hyggr web",
	}, &res)
	return Session{UserID: res.UserID, AccessToken: res.AccessToken, DeviceID: res.DeviceID}, err
}

// guestPassword is a guest account's password, derived from the shared secret
// like the bot's. Changing the secret locks every guest out.
func guestPassword(secret, username string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("guest password\x00" + username))
	return hex.EncodeToString(mac.Sum(nil))
}

// danish spells out letters that don't fit in a Matrix user ID, so
// "Æbleskiver Åse" becomes "aebleskiver-aase" rather than "bleskiver-se".
var danish = strings.NewReplacer(
	"æ", "ae", "ø", "oe", "å", "aa", "ß", "ss",
	"ä", "ae", "ö", "oe", "ü", "ue",
	"á", "a", "à", "a", "â", "a", "é", "e", "è", "e", "ê", "e", "ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i", "ó", "o", "ò", "o", "ô", "o",
	"ú", "u", "ù", "u", "û", "u", "ñ", "n", "ç", "c",
)

// Slugify turns a display name into the readable part of a user ID: lowercase
// a-z, 0-9 and single dashes, at most 20 characters. It returns "" for names
// with nothing usable in them, such as emoji only.
func Slugify(name string) string {
	s := danish.Replace(strings.ToLower(name))
	var b strings.Builder
	dash := false
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			dash = false
			b.WriteRune(r)
			if b.Len() >= 20 {
				break
			}
		} else {
			dash = true
		}
	}
	return strings.TrimRight(b.String(), "-")
}

func randomBytes(n int) []byte {
	b := make([]byte, n)
	rand.Read(b) // never fails, see crypto/rand
	return b
}
