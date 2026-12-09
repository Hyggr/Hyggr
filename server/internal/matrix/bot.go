package matrix

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"net/url"
)

// botDeviceID is the device the bot logs in as. Reusing it on every start
// keeps the bot at one device instead of a new one per restart.
const botDeviceID = "HYGGR_SERVER"

// Bot is the instance's service account. It creates event rooms and invites
// people into them. It is a Synapse admin, so it can also lift its own rate
// limits.
type Bot struct {
	*Client
	Session
	// Federation reaches other homeservers, to check OpenID tokens they issued.
	Federation *Federation
}

// NewBot logs the bot in, creating its account on the first start.
//
// Its password is derived from the shared secret, so nothing needs to be
// stored: the server can always log in again, even with an empty database.
func NewBot(ctx context.Context, c *Client, username string) (*Bot, error) {
	password := botPassword(c.sharedSecret, username)

	created, err := c.Register(ctx, username, password, "Hyggr", true)
	switch {
	case err == nil:
		// Registering logs in on a random device. Drop it and log in on the
		// fixed one below, like every later start does.
		_ = c.do(ctx, "POST", "/_matrix/client/v3/logout", created.AccessToken, struct{}{}, nil)
	case HasCode(err, "M_USER_IN_USE"):
		// Created on an earlier start.
	default:
		return nil, err
	}

	var res struct {
		UserID      string `json:"user_id"`
		AccessToken string `json:"access_token"`
		DeviceID    string `json:"device_id"`
	}
	err = c.do(ctx, "POST", "/_matrix/client/v3/login", "", map[string]any{
		"type":                        "m.login.password",
		"identifier":                  map[string]string{"type": "m.id.user", "user": username},
		"password":                    password,
		"device_id":                   botDeviceID,
		"initial_device_display_name": "Hyggr server",
	}, &res)
	if err != nil {
		return nil, err
	}
	b := &Bot{
		Client:     c,
		Session:    Session{UserID: res.UserID, AccessToken: res.AccessToken, DeviceID: res.DeviceID},
		Federation: &Federation{OwnServerName: UserServer(res.UserID), OwnURL: c.baseURL},
	}

	// The bot sends every invite on the instance, so Synapse's per-user rate
	// limits would throttle it on busy days. People keep their limits.
	path := "/_synapse/admin/v1/users/" + url.PathEscape(b.UserID) + "/override_ratelimit"
	if err := c.do(ctx, "POST", path, b.AccessToken, map[string]int{"messages_per_second": 0, "burst_count": 0}, nil); err != nil {
		slog.Warn("couldn't lift the bot's rate limits", "err", err)
	}
	return b, nil
}

// IsLocal reports whether userID is an account on our homeserver, which
// Synapse's admin API knows about, rather than on another one.
func (b *Bot) IsLocal(userID string) bool {
	return UserServer(userID) == UserServer(b.UserID)
}

func botPassword(secret, username string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("bot password\x00" + username))
	return hex.EncodeToString(mac.Sum(nil))
}
