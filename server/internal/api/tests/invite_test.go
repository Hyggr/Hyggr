package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/Hyggr/Hyggr/server/internal/api"
)

// getRoomInvite asks for a room's invite link, with token as the Matrix access
// token, or none if it's empty.
func getRoomInvite(s *api.Server, token, roomID string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/events/"+url.PathEscape(roomID)+"/invite", nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	s.ServeHTTP(rec, req)
	return rec
}

func TestRoomInvite(t *testing.T) {
	s, syn, db := newTestServerWithStore(t)
	rec := post(s, "/api/events", `{"title": "Movie night", "displayName": "Alex"}`)
	var event api.CreateEventResponse
	if err := json.NewDecoder(rec.Body).Decode(&event); err != nil {
		t.Fatal(err)
	}

	// Only invited, Alex can't see the link yet.
	if rec := getRoomInvite(s, event.AccessToken, event.RoomID); rec.Code != http.StatusForbidden {
		t.Errorf("before joining: status = %d, want 403", rec.Code)
	}

	// Once Alex has joined, the link comes from the database.
	syn.Join(event.UserID, event.RoomID)
	rec = getRoomInvite(s, event.AccessToken, event.RoomID)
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
	other := post(s, "/api/events", `{"title": "Picnic", "displayName": "Sam"}`)
	var picnic api.CreateEventResponse
	if err := json.NewDecoder(other.Body).Decode(&picnic); err != nil {
		t.Fatal(err)
	}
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
