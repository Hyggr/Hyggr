package api_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/Hyggr/Hyggr/server/internal/api"
)

func participantPath(roomID, userID string) string {
	return "/api/events/" + url.PathEscape(roomID) + "/participants/" + url.PathEscape(userID)
}

func TestRemoveParticipant(t *testing.T) {
	s, syn := newTestServer(t)
	movie := newEvent(t, s, "Movie night", "alex")
	syn.Join(movie.UserID, movie.RoomID)
	anna := addGuest(t, s, movie, "Anna")
	annaLogin := pickName(t, s, movie, anna.UserID, "")
	syn.Join(anna.UserID, movie.RoomID)

	// Anna can't remove the organiser.
	if rec := requestAs(s, http.MethodDelete, participantPath(movie.RoomID, movie.UserID), annaLogin.AccessToken, ""); rec.Code != http.StatusForbidden {
		t.Errorf("guest removing the organiser: status = %d, want 403", rec.Code)
	}
	// Nor can the organiser remove themselves.
	if rec := requestAs(s, http.MethodDelete, participantPath(movie.RoomID, movie.UserID), movie.AccessToken, ""); rec.Code != http.StatusForbidden {
		t.Errorf("organiser removing themselves: status = %d, want 403", rec.Code)
	}

	if rec := requestAs(s, http.MethodDelete, participantPath(movie.RoomID, anna.UserID), movie.AccessToken, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
	}
	if m, _ := syn.State(movie.RoomID, "m.room.member", anna.UserID).(map[string]any); m["membership"] != "leave" {
		t.Errorf("Anna's membership = %v, want leave", m)
	}
	rec := get(s, inviteGuestsPath(t, movie))
	var list api.ListGuestsResponse
	if err := json.NewDecoder(rec.Body).Decode(&list); err != nil {
		t.Fatal(err)
	}
	if len(list.Guests) != 0 {
		t.Errorf("guests = %+v, want none", list.Guests)
	}
}

func TestParticipantLimit(t *testing.T) {
	s, syn := newTestServer(t)
	movie := newEvent(t, s, "Movie night", "alex")
	syn.Join(movie.UserID, movie.RoomID)
	anna := addGuest(t, s, movie, "Anna")
	two := 2
	syn.SetState(movie.RoomID, "hyggr.event", "", map[string]any{"title": "Movie night", "organizer": movie.UserID, "maxParticipants": two})

	lookupFull := func() bool {
		t.Helper()
		var inv api.InviteResponse
		if err := json.NewDecoder(get(s, "/api/invites/"+inviteToken(t, movie)).Body).Decode(&inv); err != nil {
			t.Fatal(err)
		}
		return inv.Full
	}

	// Alex and Anna make two.
	if !lookupFull() {
		t.Error("full = false with Alex and Anna, want true")
	}
	if rec := post(s, inviteGuestsPath(t, movie), `{"name": "Carl"}`); rec.Code != http.StatusConflict {
		t.Errorf("adding yourself when full: status = %d, want 409", rec.Code)
	}
	bo := signUp(t, s, "bo")
	joinPath := "/api/invites/" + inviteToken(t, movie) + "/join"
	if rec := postAs(s, bo.AccessToken, joinPath, ""); rec.Code != http.StatusConflict {
		t.Errorf("joining with an account when full: status = %d, want 409", rec.Code)
	}
	// Anna is already counted, so she can still sign in.
	pickName(t, s, movie, anna.UserID, "")

	// Someone who can't go still counts.
	syn.SetState(movie.RoomID, "hyggr.rsvp", anna.UserID, map[string]any{"status": "cant-go", "version": 0})
	if !lookupFull() {
		t.Error("full = false after Anna can't go, want true")
	}
	if rec := postAs(s, bo.AccessToken, joinPath, ""); rec.Code != http.StatusConflict {
		t.Errorf("joining after Anna can't go: status = %d, want 409", rec.Code)
	}
}
