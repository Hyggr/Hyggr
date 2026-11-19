package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Hyggr/Hyggr/server/internal/api"
	"github.com/Hyggr/Hyggr/server/internal/config"
	"github.com/Hyggr/Hyggr/server/internal/matrix"
	"github.com/Hyggr/Hyggr/server/internal/matrix/matrixtest"
)

func newTestServer(t *testing.T) (*api.Server, *matrixtest.Synapse) {
	t.Helper()
	s, syn, _ := newTestServerWithStore(t)
	return s, syn
}

func newTestServerWithStore(t *testing.T) (*api.Server, *matrixtest.Synapse, *memStore) {
	t.Helper()
	db := newMemStore()
	syn := matrixtest.New(t, "test-secret")
	bot, err := matrix.NewBot(context.Background(), matrix.NewClient(syn.URL, "test-secret"), "hyggrbot")
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{ServerName: matrixtest.ServerName, PublicURL: "https://hyggr.example/"}
	return api.New(cfg, db, bot), syn, db
}

func post(s *api.Server, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	s.ServeHTTP(rec, req)
	return rec
}

func TestCreateEvent(t *testing.T) {
	s, syn, db := newTestServerWithStore(t)

	rec := post(s, "/api/events", `{"title": " Movie night ", "displayName": "Alex", "encrypted": true}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
	}
	var res api.CreateEventResponse
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatal(err)
	}

	// The organiser got a working login for a new name-only account...
	if !strings.HasPrefix(res.UserID, "@alex-") || syn.TokenOwner(res.AccessToken) != res.UserID || res.DeviceID == "" {
		t.Errorf("response = %+v", res)
	}
	if u := syn.User(res.UserID); u == nil || u.DisplayName != "Alex" || u.Admin {
		t.Errorf("organiser account = %+v", u)
	}
	// ...and the bot created their room, with the trimmed title.
	if len(syn.Rooms) != 1 || syn.Rooms[0].ID != res.RoomID || syn.Rooms[0].Creator != "@hyggrbot:"+matrixtest.ServerName {
		t.Fatalf("rooms = %+v", syn.Rooms)
	}
	if name := syn.Rooms[0].Body["name"]; name != "Movie night" {
		t.Errorf("room name = %v", name)
	}
	// The invite link's token leads to the new room.
	token, ok := strings.CutPrefix(res.InviteLink, "https://hyggr.example/invitation?token=")
	if !ok || token == "" {
		t.Fatalf("invite link = %q", res.InviteLink)
	}
	if roomID, err := db.LookupInvite(context.Background(), token); err != nil || roomID != res.RoomID {
		t.Errorf("invite token leads to %q, %v; want %q", roomID, err, res.RoomID)
	}
	// ...and the room was created with the same link.
	var roomLink any
	for _, e := range syn.Rooms[0].Body["initial_state"].([]any) {
		if e := e.(map[string]any); e["type"] == "hyggr.invite" {
			roomLink = e["content"].(map[string]any)["link"]
		}
	}
	if roomLink != res.InviteLink {
		t.Errorf("room's invite link = %v, want %q", roomLink, res.InviteLink)
	}
	if invite := syn.Rooms[0].Body["invite"].([]any); len(invite) != 1 || invite[0] != res.UserID {
		t.Errorf("invite = %v, want the organiser", invite)
	}
}

func TestCreateEventValidation(t *testing.T) {
	s, syn := newTestServer(t)
	for _, body := range []string{
		`{"displayName": "Alex"}`,
		`{"title": "   ", "displayName": "Alex"}`,
		`{"title": "Movie night"}`,
		`{"title": "` + strings.Repeat("x", 121) + `", "displayName": "Alex"}`,
		`{"title": "Movie night", "displayName": "Alex", "surprise": 1}`,
		`not json`,
	} {
		if rec := post(s, "/api/events", body); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", body, rec.Code)
		}
	}
	if len(syn.Rooms) != 0 {
		t.Errorf("rooms were created: %+v", syn.Rooms)
	}
}

// postAs is post with a Matrix access token, as a signed-in web app sends it.
func postAs(s *api.Server, token, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	s.ServeHTTP(rec, req)
	return rec
}

func TestCreateEventSignedIn(t *testing.T) {
	s, syn := newTestServer(t)
	first := post(s, "/api/events", `{"title": "Movie night", "displayName": "Alex"}`)
	var alex api.CreateEventResponse
	if err := json.NewDecoder(first.Body).Decode(&alex); err != nil {
		t.Fatal(err)
	}
	users := len(syn.Users)

	// Signed in, no display name needed: the event is Alex's, with no new account.
	rec := postAs(s, alex.AccessToken, "/api/events", `{"title": "Board games"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
	}
	var res api.CreateEventResponse
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatal(err)
	}
	if res.UserID != alex.UserID || res.AccessToken != "" || res.DeviceID != "" {
		t.Errorf("response = %+v, want only Alex's user ID and the room", res)
	}
	if len(syn.Users) != users {
		t.Errorf("an account was created: %d users, want %d", len(syn.Users), users)
	}
	room := syn.Rooms[len(syn.Rooms)-1]
	if room.ID != res.RoomID || room.Body["name"] != "Board games" {
		t.Errorf("room = %+v", room)
	}
	if invite := room.Body["invite"].([]any); len(invite) != 1 || invite[0] != alex.UserID {
		t.Errorf("invite = %v, want Alex", invite)
	}
}

func TestCreateEventBadToken(t *testing.T) {
	s, syn := newTestServer(t)
	rec := postAs(s, "not-a-token", "/api/events", `{"title": "Movie night", "displayName": "Alex"}`)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rec.Code)
	}
	if len(syn.Rooms) != 0 {
		t.Errorf("rooms were created: %+v", syn.Rooms)
	}
}
