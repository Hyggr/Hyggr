package matrix

import (
	"context"
	"errors"
	"net/url"
)

// SetPassword replaces a user's password, through Synapse's admin API. The
// user's devices stay signed in.
func (b *Bot) SetPassword(ctx context.Context, userID, password string) error {
	path := "/_synapse/admin/v1/reset_password/" + url.PathEscape(userID)
	return b.do(ctx, "POST", path, b.AccessToken, map[string]any{
		"new_password":   password,
		"logout_devices": false,
	}, nil)
}

// SignOutOtherDevices signs a user out on every device but keep, through
// Synapse's admin API.
func (b *Bot) SignOutOtherDevices(ctx context.Context, userID, keep string) error {
	// Without it, every device would be signed out, the caller's too.
	if keep == "" {
		return errors.New("matrix: no device to keep signed in")
	}
	base := "/_synapse/admin/v2/users/" + url.PathEscape(userID)
	var res struct {
		Devices []struct {
			DeviceID string `json:"device_id"`
		} `json:"devices"`
	}
	if err := b.do(ctx, "GET", base+"/devices", b.AccessToken, nil, &res); err != nil {
		return err
	}
	var others []string
	for _, d := range res.Devices {
		if d.DeviceID != keep {
			others = append(others, d.DeviceID)
		}
	}
	if len(others) == 0 {
		return nil
	}
	return b.do(ctx, "POST", base+"/delete_devices", b.AccessToken, map[string][]string{"devices": others}, nil)
}
