package api_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Hyggr/Hyggr/server/internal/api"
	"github.com/Hyggr/Hyggr/server/internal/config"
	"github.com/Hyggr/Hyggr/server/internal/matrix"
	"github.com/Hyggr/Hyggr/server/internal/matrix/matrixtest"
)

// remoteHomeserver is another homeserver's federation API, which vouches for
// the OpenID tokens in users (token → user ID).
func remoteHomeserver(t *testing.T, users map[string]string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		userID, ok := users[r.URL.Query().Get("access_token")]
		if r.URL.Path != "/_matrix/federation/v1/openid/userinfo" || !ok {
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprint(w, `{"errcode": "M_UNKNOWN_TOKEN", "error": "Unknown token"}`)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"sub": userID})
	}))
	t.Cleanup(srv.Close)
	return srv
}

// newOpenIDTestServer is newTestServer, with every other homeserver found at
// remoteURL.
func newOpenIDTestServer(t *testing.T, remoteURL string) (*api.Server, *matrixtest.Synapse) {
	t.Helper()
	syn := matrixtest.New(t, "test-secret")
	bot, err := matrix.NewBot(context.Background(), matrix.NewClient(syn.URL, "test-secret"), "hyggrbot")
	if err != nil {
		t.Fatal(err)
	}
	bot.Federation = &matrix.Federation{
		Locate: func(context.Context, string) (matrix.Destination, error) {
			return matrix.Destination{URL: remoteURL}, nil
		},
		AllowPrivate: true,
	}
	cfg := config.Config{ServerName: matrixtest.ServerName, PublicURL: "https://hyggr.example"}
	return api.New(cfg, newMemStore(), bot), syn
}

// joinWithOpenID asks to join the event of an invite link's token with an
// OpenID token from the homeserver serverName.
func joinWithOpenID(s *api.Server, invite, token, serverName string) *httptest.ResponseRecorder {
	return post(s, "/api/invites/"+invite+"/join/openid",
		fmt.Sprintf(`{"openIdToken": %q, "serverName": %q}`, token, serverName))
}

func membership(syn *matrixtest.Synapse, roomID, userID string) any {
	m, _ := syn.State(roomID, "m.room.member", userID).(map[string]any)
	return m["membership"]
}

func TestJoinWithOpenID(t *testing.T) {
	remote := remoteHomeserver(t, map[string]string{
		"alice-token":   "@alice:remote.example",
		"mallory-token": "@mallory:" + matrixtest.ServerName,
	})
	s, syn := newOpenIDTestServer(t, remote.URL)
	event := newEvent(t, s, "Movie night", "alex")
	syn.Join(event.UserID, event.RoomID)

	// Someone on another homeserver is invited, and told to join through ours.
	rec := joinWithOpenID(s, inviteToken(t, event), "alice-token", "remote.example")
	if rec.Code != http.StatusOK {
		t.Fatalf("remote user: status = %d, body %s", rec.Code, rec.Body)
	}
	var res api.JoinOpenIDResponse
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatal(err)
	}
	if res.RoomID != event.RoomID || res.ServerName != matrixtest.ServerName {
		t.Errorf("response = %+v, want room %s through %s", res, event.RoomID, matrixtest.ServerName)
	}
	if got := membership(syn, event.RoomID, "@alice:remote.example"); got != "invite" {
		t.Errorf("remote user's membership = %v, want invite", got)
	}

	// An OpenID token from our own homeserver is checked with it directly.
	sam := signUp(t, s, "sam")
	if rec := joinWithOpenID(s, inviteToken(t, event), syn.OpenIDToken(sam.UserID), matrixtest.ServerName); rec.Code != http.StatusOK {
		t.Fatalf("own user: status = %d, body %s", rec.Code, rec.Body)
	}
	if got := membership(syn, event.RoomID, sam.UserID); got != "invite" {
		t.Errorf("own user's membership = %v, want invite", got)
	}
}

func TestJoinWithOpenIDRefused(t *testing.T) {
	remote := remoteHomeserver(t, map[string]string{
		// remote.example vouching for one of our users.
		"mallory-token": "@mallory:" + matrixtest.ServerName,
	})
	s, syn := newOpenIDTestServer(t, remote.URL)
	event := newEvent(t, s, "Movie night", "alex")
	syn.Join(event.UserID, event.RoomID)

	unreachable := httptest.NewServer(http.NotFoundHandler())
	unreachable.Close()
	down, _ := newOpenIDTestServer(t, unreachable.URL)
	downEvent := newEvent(t, down, "Picnic", "sam")

	invite, downInvite := inviteToken(t, event), inviteToken(t, downEvent)
	for name, tc := range map[string]struct {
		s                   *api.Server
		invite, token, from string
		want                int
	}{
		"unknown token":          {s, invite, "nope", "remote.example", http.StatusUnauthorized},
		"another server's user":  {s, invite, "mallory-token", "remote.example", http.StatusUnauthorized},
		"unknown own token":      {s, invite, "nope", matrixtest.ServerName, http.StatusUnauthorized},
		"not a server name":      {s, invite, "mallory-token", "not a server", http.StatusBadRequest},
		"no token":               {s, invite, "", "remote.example", http.StatusBadRequest},
		"unknown invite":         {s, "nope", "nope", "remote.example", http.StatusNotFound},
		"homeserver unreachable": {down, downInvite, "alice-token", "remote.example", http.StatusBadGateway},
	} {
		t.Run(name, func(t *testing.T) {
			if rec := joinWithOpenID(tc.s, tc.invite, tc.token, tc.from); rec.Code != tc.want {
				t.Errorf("status = %d, want %d; body %s", rec.Code, tc.want, rec.Body)
			}
		})
	}
	if got := membership(syn, event.RoomID, "@mallory:"+matrixtest.ServerName); got != nil {
		t.Errorf("mallory's membership = %v, want none", got)
	}
}
