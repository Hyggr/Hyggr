package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Hyggr/Hyggr/server/internal/api"
	"github.com/Hyggr/Hyggr/server/internal/matrix/matrixtest"
)

// getRoomInvite asks for a room's invite link, with token as the Matrix access
// token, or none if it's empty.
func getRoomInvite(s *api.Server, token, roomID string) *httptest.ResponseRecorder {
	return requestAs(s, http.MethodGet, "/api/events/"+url.PathEscape(roomID)+"/invite", token, "")
}

func TestRoomInvite(t *testing.T) {
	s, syn, db := newTestServerWithStore(t)
	event := newEvent(t, s, "Movie night", "alex")

	// Only invited, Alex can't see the link yet.
	if rec := getRoomInvite(s, event.AccessToken, event.RoomID); rec.Code != http.StatusForbidden {
		t.Errorf("before joining: status = %d, want 403", rec.Code)
	}

	// Once Alex has joined, the link comes from the database.
	syn.Join(event.UserID, event.RoomID)
	rec := getRoomInvite(s, event.AccessToken, event.RoomID)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
	}
	var res struct {
		InviteLink string `json:"inviteLink"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatal(err)
	}
	if res.InviteLink != event.InviteLink || res.InviteLink == "" {
		t.Errorf("invite link = %q, want %q", res.InviteLink, event.InviteLink)
	}

	// A room the caller is in, but with no link saved.
	picnic := newEvent(t, s, "Picnic", "sam")
	db.mu.Lock()
	for token, room := range db.invites {
		if room == picnic.RoomID {
			delete(db.invites, token)
		}
	}
	db.mu.Unlock()
	syn.Join(picnic.UserID, picnic.RoomID)
	if rec := getRoomInvite(s, picnic.AccessToken, picnic.RoomID); rec.Code != http.StatusNotFound {
		t.Errorf("no link: status = %d, want 404", rec.Code)
	}

	// Someone who isn't in the room can't see its link.
	if rec := getRoomInvite(s, picnic.AccessToken, event.RoomID); rec.Code != http.StatusForbidden {
		t.Errorf("other room: status = %d, want 403", rec.Code)
	}
}

func TestRoomInviteNeedsSignIn(t *testing.T) {
	s, _ := newTestServer(t)
	for _, token := range []string{"", "not-a-token"} {
		if rec := getRoomInvite(s, token, "!room1:test.local"); rec.Code != http.StatusUnauthorized {
			t.Errorf("token %q: status = %d, want 401", token, rec.Code)
		}
	}
}

func get(s *api.Server, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestLookupInvite(t *testing.T) {
	s, syn := newTestServer(t)
	alex := signUp(t, s, "alex")
	rec := postAs(s, alex.AccessToken, "/api/events", `{"title": "Movie night", "description": "Bring snacks"}`)
	var event api.CreateEventResponse
	if err := json.NewDecoder(rec.Body).Decode(&event); err != nil {
		t.Fatal(err)
	}
	token := strings.TrimPrefix(event.InviteLink, "https://hyggr.example/invitation?token=")
	syn.SetState(event.RoomID, "m.room.member", event.UserID, map[string]string{"membership": "join", "displayname": "Alex"})

	// Anyone with the link sees the event, without signing in.
	rec = get(s, "/api/invites/"+token)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
	}
	var res api.InviteResponse
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatal(err)
	}
	if res.RoomID != event.RoomID || res.Details.Title != "Movie night" || res.Details.Description != "Bring snacks" ||
		res.OrganizerName != "Alex" || res.HasPicture {
		t.Errorf("response = %+v", res)
	}
	if rec := get(s, "/api/invites/"+token+"/picture"); rec.Code != http.StatusNotFound {
		t.Errorf("no picture: status = %d, want 404", rec.Code)
	}

	// Once the organiser adds a picture, the link serves it.
	syn.Media["mxc://test.local/pic"] = matrixtest.Media{ContentType: "image/png", Data: []byte("png")}
	syn.SetState(event.RoomID, "m.room.avatar", "", map[string]string{"url": "mxc://test.local/pic"})
	rec = get(s, "/api/invites/"+token)
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil || !res.HasPicture {
		t.Errorf("hasPicture = %v, %v; want true", res.HasPicture, err)
	}
	rec = get(s, "/api/invites/"+token+"/picture")
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/png" || rec.Body.String() != "png" {
		t.Errorf("picture: status %d, type %q, body %q", rec.Code, rec.Header().Get("Content-Type"), rec.Body)
	}

	// Something that isn't an image is never served.
	syn.Media["mxc://test.local/pic"] = matrixtest.Media{ContentType: "text/html", Data: []byte("<script>")}
	if rec := get(s, "/api/invites/"+token+"/picture"); rec.Code != http.StatusNotFound {
		t.Errorf("html: status = %d, want 404", rec.Code)
	}

	for _, path := range []string{"/api/invites/nope", "/api/invites/nope/picture"} {
		if rec := get(s, path); rec.Code != http.StatusNotFound {
			t.Errorf("%s: status = %d, want 404", path, rec.Code)
		}
	}
}

func TestJoinInvite(t *testing.T) {
	s, syn, db := newTestServerWithStore(t)
	movie := newEvent(t, s, "Movie night", "alex")
	syn.Join(movie.UserID, movie.RoomID)
	path := "/api/invites/" + inviteToken(t, movie) + "/join"

	// Someone signed in with their own account is invited, so their client can join.
	sam := signUp(t, s, "sam")
	rec := postAs(s, sam.AccessToken, path, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
	}
	var res struct {
		RoomID string `json:"roomId"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil || res.RoomID != movie.RoomID {
		t.Errorf("roomId = %q, %v; want %q", res.RoomID, err, movie.RoomID)
	}
	if m, _ := syn.State(movie.RoomID, "m.room.member", sam.UserID).(map[string]any); m["membership"] != "invite" {
		t.Errorf("Sam's membership = %v, want invite", m)
	}

	// Asking again, once in the room, still works.
	syn.Join(sam.UserID, movie.RoomID)
	if rec := postAs(s, sam.AccessToken, path, ""); rec.Code != http.StatusOK {
		t.Errorf("already in: status = %d, body %s", rec.Code, rec.Body)
	}

	for _, token := range []string{"", "not-a-token"} {
		if rec := postAs(s, token, path, ""); rec.Code != http.StatusUnauthorized {
			t.Errorf("token %q: status = %d, want 401", token, rec.Code)
		}
	}
	if rec := postAs(s, sam.AccessToken, "/api/invites/nope/join", ""); rec.Code != http.StatusNotFound {
		t.Errorf("unknown link: status = %d, want 404", rec.Code)
	}
	// A link that outlived its event.
	if err := db.CreateInvite(context.Background(), "!deleted:test.local", "stale"); err != nil {
		t.Fatal(err)
	}
	if rec := postAs(s, sam.AccessToken, "/api/invites/stale/join", ""); rec.Code != http.StatusNotFound {
		t.Errorf("deleted event: status = %d, want 404", rec.Code)
	}

	// A guest of another event can't bring its account in: anyone with that
	// event's link can sign in as it.
	quiz := newEvent(t, s, "Quiz", "bea")
	gus := addGuest(t, s, quiz, "Gus")
	gusLogin := pickName(t, s, quiz, gus.UserID, "")
	if rec := postAs(s, gusLogin.AccessToken, path, ""); rec.Code != http.StatusForbidden {
		t.Errorf("guest of another event: status = %d, want 403", rec.Code)
	}
	if m, _ := syn.State(movie.RoomID, "m.room.member", gus.UserID).(map[string]any); m != nil {
		t.Errorf("guest of another event was invited: %v", m)
	}
	// But a guest of this event may.
	if rec := postAs(s, gusLogin.AccessToken, "/api/invites/"+inviteToken(t, quiz)+"/join", ""); rec.Code != http.StatusOK {
		t.Errorf("guest of this event: status = %d, body %s", rec.Code, rec.Body)
	}
}
