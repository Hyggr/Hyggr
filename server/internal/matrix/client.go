// Package matrix is what the Hyggr server needs from Synapse: creating accounts
// with the shared secret, and a bot user that creates event rooms and invites
// people. Everything else (chat, RSVPs, polls) the web app does itself, as a
// normal Matrix client.
package matrix

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

// Client talks to one Synapse homeserver.
type Client struct {
	baseURL      string
	sharedSecret string
	http         *http.Client
}

// NewClient returns a client for the homeserver at baseURL (e.g.
// "http://127.0.0.1:8008"). sharedSecret is Synapse's registration_shared_secret.
func NewClient(baseURL, sharedSecret string) *Client {
	return &Client{
		baseURL:      strings.TrimRight(baseURL, "/"),
		sharedSecret: sharedSecret,
		http:         &http.Client{Timeout: 15 * time.Second},
	}
}

// Error is an error response from the homeserver, such as
// {"errcode": "M_USER_IN_USE", "error": "User ID already taken."}.
type Error struct {
	Status  int
	Code    string // the Matrix errcode, e.g. "M_USER_IN_USE"
	Message string
	// RetryAfter is how long Synapse asks us to wait, for M_LIMIT_EXCEEDED.
	RetryAfter time.Duration
}

func (e *Error) Error() string {
	return fmt.Sprintf("matrix: %s (%d %s)", e.Message, e.Status, e.Code)
}

// HasCode reports whether err is a Matrix error with the given errcode.
func HasCode(err error, code string) bool {
	var mxErr *Error
	return errors.As(err, &mxErr) && mxErr.Code == code
}

// do sends a request to the homeserver. in is sent as JSON if not nil, and a
// successful response is decoded into out if not nil. token is an access token,
// or "" for requests that need none.
func (c *Client) do(ctx context.Context, method, path, token string, in, out any) error {
	return c.send(ctx, method, path, token, "", in, out)
}

// send is do on behalf of a client at the address forwardedFor, which Synapse
// then sees instead of ours; "" sends none.
func (c *Client) send(ctx context.Context, method, path, token, forwardedFor string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return err
	}
	if forwardedFor != "" {
		req.Header.Set("X-Forwarded-For", forwardedFor)
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	// Errors leave out the query, which can carry a token.
	path, _, _ = strings.Cut(path, "?")
	res, err := c.http.Do(req)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return fmt.Errorf("matrix: %s %s: %w", method, path, err)
	}
	defer res.Body.Close()
	resBody, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("matrix: reading response to %s %s: %w", method, path, err)
	}

	if res.StatusCode >= 300 {
		mxErr := &Error{Status: res.StatusCode, Message: res.Status}
		var e struct {
			Code         string `json:"errcode"`
			Message      string `json:"error"`
			RetryAfterMS int64  `json:"retry_after_ms"`
		}
		if json.Unmarshal(resBody, &e) == nil {
			mxErr.Code = e.Code
			mxErr.RetryAfter = time.Duration(e.RetryAfterMS) * time.Millisecond
			if e.Message != "" {
				mxErr.Message = e.Message
			}
		}
		return mxErr
	}
	if out != nil {
		if err := json.Unmarshal(resBody, out); err != nil {
			return fmt.Errorf("matrix: decoding response to %s %s: %w", method, path, err)
		}
	}
	return nil
}

// InRoom reports whether the user an access token belongs to has joined
// roomID. Synapse checks the token: one it doesn't know gives an *Error with
// the code "M_UNKNOWN_TOKEN".
func (c *Client) InRoom(ctx context.Context, token, roomID string) (bool, error) {
	var res struct {
		JoinedRooms []string `json:"joined_rooms"`
	}
	if err := c.do(ctx, "GET", "/_matrix/client/v3/joined_rooms", token, nil, &res); err != nil {
		return false, err
	}
	return slices.Contains(res.JoinedRooms, roomID), nil
}

// WhoAmI returns the user and device an access token belongs to. Synapse
// checks the token, so the Hyggr server never needs to keep one. A token
// Synapse doesn't know gives an *Error with the code "M_UNKNOWN_TOKEN".
func (c *Client) WhoAmI(ctx context.Context, token string) (userID, deviceID string, err error) {
	var res struct {
		UserID   string `json:"user_id"`
		DeviceID string `json:"device_id"`
	}
	err = c.do(ctx, "GET", "/_matrix/client/v3/account/whoami", token, nil, &res)
	return res.UserID, res.DeviceID, err
}
