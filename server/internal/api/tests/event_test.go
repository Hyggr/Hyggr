package api_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/Hyggr/Hyggr/server/internal/api"
	"github.com/Hyggr/Hyggr/server/internal/config"
	"github.com/Hyggr/Hyggr/server/internal/matrix"
	"github.com/Hyggr/Hyggr/server/internal/matrix/matrixtest"
	"github.com/Hyggr/Hyggr/server/internal/push"
)

func newTestServer(t *testing.T) (*api.Server, *matrixtest.Synapse) {
	t.Helper()
	s, syn, _ := newTestServerWithStore(t)
	return s, syn
}

func newTestServerWithStore(t *testing.T) (*api.Server, *matrixtest.Synapse, *memStore) {
	t.Helper()
	return newTestServerWith(t, func(*matrix.Bot) {})
}

// newTestServerWith is newTestServerWithStore, with the bot changed by
// configure first.
func newTestServerWith(t *testing.T, configure func(*matrix.Bot)) (*api.Server, *matrixtest.Synapse, *memStore) {
	t.Helper()
	db := newMemStore()
	syn := matrixtest.New(t, "test-secret")
	bot, err := matrix.NewBot(context.Background(), matrix.NewClient(syn.URL, "test-secret"), "hyggrbot")
	if err != nil {
		t.Fatal(err)
	}
	configure(bot)
	cfg := config.Config{ServerName: matrixtest.ServerName, PublicURL: "https://hyggr.example"}
	return api.New(cfg, db, bot, &push.Gateway{}), syn, db
}

func post(s *api.Server, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	s.ServeHTTP(rec, req)
	return rec
}

// signUp creates an account with a password, as the Register page does.
func signUp(t *testing.T, s *api.Server, username string) matrix.Session {
	t.Helper()
	rec := post(s, "/api/users", fmt.Sprintf(`{"username": %q, "password": "password1"}`, username))
	if rec.Code != http.StatusCreated {
		t.Fatalf("signing up %s: status = %d, body %s", username, rec.Code, rec.Body)
	}
	var session matrix.Session
	if err := json.NewDecoder(rec.Body).Decode(&session); err != nil {
		t.Fatal(err)
	}
	return session
}

// event is a created event and its organiser's access token.
type event struct {
	api.CreateEventResponse
	AccessToken string
}

// newEvent signs up an organiser (username) and creates an event as them.
func newEvent(t *testing.T, s *api.Server, title, username string) event {
	t.Helper()
	organizer := signUp(t, s, username)
	rec := postAs(s, organizer.AccessToken, "/api/events", fmt.Sprintf(`{"title": %q}`, title))
	if rec.Code != http.StatusCreated {
		t.Fatalf("creating %s: status = %d, body %s", title, rec.Code, rec.Body)
	}
	var res api.CreateEventResponse
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatal(err)
	}
	return event{res, organizer.AccessToken}
}

func TestCreateEvent(t *testing.T) {
	s, syn, db := newTestServerWithStore(t)
	alex := signUp(t, s, "alex")
	users := len(syn.Users)

	rec := postAs(s, alex.AccessToken, "/api/events",
		`{"title": " Movie night ", "date": "2026-12-12T18:00:00.000Z", "location": " Kino ", "encrypted": true}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
	}
	var res api.CreateEventResponse
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatal(err)
	}

	// The event is Alex's, with no new account...
	if res.UserID != alex.UserID {
		t.Errorf("organiser = %s, want %s", res.UserID, alex.UserID)
	}
	if len(syn.Users) != users {
		t.Errorf("an account was created: %d users, want %d", len(syn.Users), users)
	}
	// ...and the bot created their room, with the trimmed title.
	if len(syn.Rooms) != 1 || syn.Rooms[0].ID != res.RoomID || syn.Rooms[0].Creator != "@hyggrbot:"+matrixtest.ServerName {
		t.Fatalf("rooms = %+v", syn.Rooms)
	}
	if name := syn.State(res.RoomID, "m.room.name", ""); !reflect.DeepEqual(name, map[string]any{"name": "Movie night"}) {
		t.Errorf("room name = %v", name)
	}
	// It starts with its date and place, so they're no change to anyone.
	details, _ := json.Marshal(syn.State(res.RoomID, "hyggr.event", ""))
	var d matrix.EventContent
	if err := json.Unmarshal(details, &d); err != nil || d.Date == nil || *d.Date != "2026-12-12T18:00:00.000Z" ||
		d.Location == nil || *d.Location != "Kino" {
		t.Errorf("details = %s", details)
	}
	// The invite link's token leads to the new room.
	token, ok := strings.CutPrefix(res.InviteLink, "https://hyggr.example/invitation?token=")
	if !ok || token == "" {
		t.Fatalf("invite link = %q", res.InviteLink)
	}
	if roomID, err := db.LookupInvite(context.Background(), token); err != nil || roomID != res.RoomID {
		t.Errorf("invite token leads to %q, %v; want %q", roomID, err, res.RoomID)
	}
	// ...and the link isn't put in the room.
	for _, e := range syn.Rooms[0].Body["initial_state"].([]any) {
		if e := e.(map[string]any); e["type"] == "hyggr.invite" {
			t.Errorf("room has an invite link: %v", e["content"])
		}
	}
	if invite := syn.Rooms[0].Body["invite"].([]any); len(invite) != 1 || invite[0] != alex.UserID {
		t.Errorf("invite = %v, want the organiser", invite)
	}
}

func TestCreateEventValidation(t *testing.T) {
	s, syn := newTestServer(t)
	alex := signUp(t, s, "alex")
	for _, body := range []string{
		`{}`,
		`{"title": "   "}`,
		`{"title": "` + strings.Repeat("x", 121) + `"}`,
		`{"title": "Movie night", "description": "` + strings.Repeat("x", 2001) + `"}`,
		`{"title": "Movie night", "date": "next Friday"}`,
		`{"title": "Movie night", "location": "` + strings.Repeat("x", 201) + `"}`,
		// Events used to be made with a name instead of an account.
		`{"title": "Movie night", "displayName": "Alex"}`,
		`not json`,
	} {
		if rec := postAs(s, alex.AccessToken, "/api/events", body); rec.Code != http.StatusBadRequest {
			t.Errorf("%.40s: status = %d, want 400", body, rec.Code)
		}
	}
	if len(syn.Rooms) != 0 {
		t.Errorf("rooms were created: %+v", syn.Rooms)
	}
}

// requestAs sends a request with token as the Matrix access token, as a
// signed-in web app sends it, or none if it's empty. A body is sent as JSON.
func requestAs(s *api.Server, method, path, token, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	s.ServeHTTP(rec, req)
	return rec
}

// postAs is post with a Matrix access token.
func postAs(s *api.Server, token, path, body string) *httptest.ResponseRecorder {
	return requestAs(s, http.MethodPost, path, token, body)
}

func TestCreateEventNeedsAccount(t *testing.T) {
	s, syn := newTestServer(t)
	if rec := post(s, "/api/events", `{"title": "Movie night"}`); rec.Code != http.StatusUnauthorized {
		t.Errorf("not signed in: status = %d, want 401", rec.Code)
	}
	if rec := postAs(s, "not-a-token", "/api/events", `{"title": "Movie night"}`); rec.Code != http.StatusUnauthorized {
		t.Errorf("unknown token: status = %d, want 401", rec.Code)
	}
	rooms := len(syn.Rooms)

	// A guest on a participant list can't organise, although Synapse knows them.
	movie := newEvent(t, s, "Movie night", "alex")
	rooms++
	anna := addGuest(t, s, movie, "Anna")
	login := pickName(t, s, movie, anna.UserID, "")
	if rec := postAs(s, login.AccessToken, "/api/events", `{"title": "Anna's party"}`); rec.Code != http.StatusForbidden {
		t.Errorf("guest: status = %d, want 403", rec.Code)
	}
	if len(syn.Rooms) != rooms {
		t.Errorf("rooms were created: %+v", syn.Rooms[rooms:])
	}
}

// deleteAs asks to delete an event, with token as the Matrix access token.
func deleteAs(s *api.Server, token, roomID string) *httptest.ResponseRecorder {
	return requestAs(s, http.MethodDelete, "/api/events/"+url.PathEscape(roomID), token, "")
}

func TestDeleteEvent(t *testing.T) {
	s, syn := newTestServer(t)
	e := newEvent(t, s, "Movie night", "alex")
	_, token, _ := strings.Cut(e.InviteLink, "token=")

	if rec := deleteAs(s, e.AccessToken, e.RoomID); rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204, body %s", rec.Code, rec.Body)
	}
	if syn.State(e.RoomID, "hyggr.event", "") != nil {
		t.Error("the room still has its details")
	}
	if rec := get(s, "/api/invites/"+token); rec.Code != http.StatusNotFound {
		t.Errorf("invite link after deleting: status = %d, want 404", rec.Code)
	}
}

func TestDeleteEventOnlyItsOrganiser(t *testing.T) {
	s, syn := newTestServer(t)
	movie := newEvent(t, s, "Movie night", "alex")
	picnic := newEvent(t, s, "Picnic", "sam")
	// An organiser the creator made can edit the event, but not delete it.
	syn.SetState(movie.RoomID, "m.room.power_levels", "", map[string]any{
		"users": map[string]int{movie.UserID: matrix.CreatorLevel, picnic.UserID: matrix.OrganizerLevel},
	})

	for name, tc := range map[string]struct {
		token, roomID string
		want          int
	}{
		"another organiser": {picnic.AccessToken, movie.RoomID, http.StatusForbidden},
		"not signed in":     {"", movie.RoomID, http.StatusUnauthorized},
		"unknown token":     {"nope", movie.RoomID, http.StatusUnauthorized},
		"unknown room":      {movie.AccessToken, "!unknown:test.local", http.StatusNotFound},
	} {
		if rec := deleteAs(s, tc.token, tc.roomID); rec.Code != tc.want {
			t.Errorf("%s: status = %d, want %d", name, rec.Code, tc.want)
		}
	}
	if syn.State(movie.RoomID, "hyggr.event", "") == nil {
		t.Error("the event was deleted")
	}
}
