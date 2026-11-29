package api_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Hyggr/Hyggr/server/internal/api"
)

func guestsPath(roomID string) string {
	return "/api/events/" + url.PathEscape(roomID) + "/guests"
}

// addGuest puts a name on an event's participant list as its organiser.
func addGuest(t *testing.T, s *api.Server, e event, name string) api.Participant {
	t.Helper()
	rec := postAs(s, e.AccessToken, guestsPath(e.RoomID), fmt.Sprintf(`{"name": %q}`, name))
	if rec.Code != http.StatusCreated {
		t.Fatalf("adding %s: status = %d, body %s", name, rec.Code, rec.Body)
	}
	var p api.Participant
	if err := json.NewDecoder(rec.Body).Decode(&p); err != nil {
		t.Fatal(err)
	}
	return p
}

// inviteToken is the token at the end of an event's invite link.
func inviteToken(t *testing.T, e event) string {
	t.Helper()
	u, err := url.Parse(e.InviteLink)
	if err != nil || u.Query().Get("token") == "" {
		t.Fatalf("invite link %q has no token", e.InviteLink)
	}
	return u.Query().Get("token")
}

// pickName picks a name from the participant list through the invite link.
func pickName(t *testing.T, s *api.Server, e event, userID string) api.GuestLogin {
	t.Helper()
	rec := post(s, "/api/invites/"+inviteToken(t, e)+"/guests/join", fmt.Sprintf(`{"userId": %q}`, userID))
	if rec.Code != http.StatusOK {
		t.Fatalf("picking %s: status = %d, body %s", userID, rec.Code, rec.Body)
	}
	var login api.GuestLogin
	if err := json.NewDecoder(rec.Body).Decode(&login); err != nil {
		t.Fatal(err)
	}
	return login
}

func TestAddGuest(t *testing.T) {
	s, syn, db := newTestServerWithStore(t)
	movie := newEvent(t, s, "Movie night", "alex")
	logouts := syn.Logouts

	anna := addGuest(t, s, movie, " Anna ")
	// The server made Anna an account, named after her.
	if anna.Name != "Anna" || !strings.HasPrefix(anna.UserID, "@anna-") {
		t.Errorf("participant = %+v", anna)
	}
	if u := syn.User(anna.UserID); u == nil || u.DisplayName != "Anna" || u.Admin {
		t.Errorf("Anna's account = %+v", u)
	}
	// Registering logs in; that login is dropped, as nobody uses it.
	if syn.Logouts != logouts+1 {
		t.Errorf("logouts = %d, want %d", syn.Logouts, logouts+1)
	}
	db.mu.Lock()
	saved := db.guests
	db.mu.Unlock()
	if len(saved) != 1 || saved[0].RoomID != movie.RoomID || saved[0].Name != "Anna" || saved[0].UserID != anna.UserID {
		t.Errorf("saved = %+v", saved)
	}

	// The same name twice on one list, in any case, and no account is made for it.
	users := len(syn.Users)
	if rec := postAs(s, movie.AccessToken, guestsPath(movie.RoomID), `{"name": "anna"}`); rec.Code != http.StatusConflict {
		t.Errorf("same name: status = %d, want 409", rec.Code)
	}
	if len(syn.Users) != users {
		t.Errorf("an account was made for a taken name")
	}
}

func TestAddGuestOnlyOrganisers(t *testing.T) {
	s, syn := newTestServer(t)
	movie := newEvent(t, s, "Movie night", "alex")
	picnic := newEvent(t, s, "Picnic", "sam")
	users := len(syn.Users)

	for name, tc := range map[string]struct {
		token, roomID, body string
		want                int
	}{
		"not an organiser": {picnic.AccessToken, movie.RoomID, `{"name": "Anna"}`, http.StatusForbidden},
		"not signed in":    {"", movie.RoomID, `{"name": "Anna"}`, http.StatusUnauthorized},
		"unknown token":    {"nope", movie.RoomID, `{"name": "Anna"}`, http.StatusUnauthorized},
		"unknown room":     {movie.AccessToken, "!unknown:test.local", `{"name": "Anna"}`, http.StatusNotFound},
		"empty name":       {movie.AccessToken, movie.RoomID, `{"name": "  "}`, http.StatusBadRequest},
		"long name":        {movie.AccessToken, movie.RoomID, `{"name": "` + strings.Repeat("x", 81) + `"}`, http.StatusBadRequest},
		"extra fields":     {movie.AccessToken, movie.RoomID, `{"name": "Anna", "accessToken": "x"}`, http.StatusBadRequest},
	} {
		var rec *httptest.ResponseRecorder
		if tc.token == "" {
			rec = post(s, guestsPath(tc.roomID), tc.body)
		} else {
			rec = postAs(s, tc.token, guestsPath(tc.roomID), tc.body)
		}
		if rec.Code != tc.want {
			t.Errorf("%s: status = %d, want %d", name, rec.Code, tc.want)
		}
	}
	if len(syn.Users) != users {
		t.Errorf("accounts were made: %d users, want %d", len(syn.Users), users)
	}
}

// getGuests asks for an event's participant list, with token as the Matrix
// access token, or none if it's empty.
func getGuests(s *api.Server, token, roomID string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, guestsPath(roomID), nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	s.ServeHTTP(rec, req)
	return rec
}

func TestListGuests(t *testing.T) {
	s, syn := newTestServer(t)
	movie := newEvent(t, s, "Movie night", "alex")
	anna := addGuest(t, s, movie, "Anna")
	ben := addGuest(t, s, movie, "Ben")

	// Only invited, Alex can't see the list yet.
	if rec := getGuests(s, movie.AccessToken, movie.RoomID); rec.Code != http.StatusForbidden {
		t.Errorf("before joining: status = %d, want 403", rec.Code)
	}
	if rec := getGuests(s, "", movie.RoomID); rec.Code != http.StatusUnauthorized {
		t.Errorf("not signed in: status = %d, want 401", rec.Code)
	}

	syn.Join(movie.UserID, movie.RoomID)
	rec := getGuests(s, movie.AccessToken, movie.RoomID)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
	}
	var res api.ListGuestsResponse
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatal(err)
	}
	if len(res.Guests) != 2 || res.Guests[0] != anna || res.Guests[1] != ben {
		t.Errorf("guests = %+v, want Anna and Ben", res.Guests)
	}

	// A room without guests gives an empty list, not null.
	picnic := newEvent(t, s, "Picnic", "sam")
	syn.Join(picnic.UserID, picnic.RoomID)
	rec = getGuests(s, picnic.AccessToken, picnic.RoomID)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"guests":[]`) {
		t.Errorf("no guests: status = %d, body %s", rec.Code, rec.Body)
	}
}

func TestJoinAsGuest(t *testing.T) {
	s, syn := newTestServer(t)
	movie := newEvent(t, s, "Movie night", "alex")
	anna := addGuest(t, s, movie, "Anna")
	token := inviteToken(t, movie)

	// Whoever has the link sees the names.
	rec := get(s, "/api/invites/"+token+"/guests")
	if rec.Code != http.StatusOK {
		t.Fatalf("list: status = %d, body %s", rec.Code, rec.Body)
	}
	var list api.ListGuestsResponse
	if err := json.NewDecoder(rec.Body).Decode(&list); err != nil {
		t.Fatal(err)
	}
	if len(list.Guests) != 1 || list.Guests[0] != anna {
		t.Errorf("guests = %+v", list.Guests)
	}

	// Picking Anna gives a working login for her, and she's invited to the room.
	login := pickName(t, s, movie, anna.UserID)
	if login.RoomID != movie.RoomID || login.UserID != anna.UserID || syn.TokenOwner(login.AccessToken) != anna.UserID {
		t.Errorf("login = %+v", login)
	}
	if m, _ := syn.State(movie.RoomID, "m.room.member", anna.UserID).(map[string]any); m["membership"] != "invite" {
		t.Errorf("Anna's membership = %v, want invite", m)
	}
	// Synapse limits logins per address, so it's told the guest's, not ours.
	if got := syn.LoginAddresses[len(syn.LoginAddresses)-1]; got != "192.0.2.1" {
		t.Errorf("login address = %q, want the request's", got)
	}

	// Another device picking her, once she's in the room, gets a login of its own.
	// This one comes through Caddy, which names the client in X-Forwarded-For.
	syn.Join(anna.UserID, movie.RoomID)
	req := httptest.NewRequest(http.MethodPost, "/api/invites/"+inviteToken(t, movie)+"/guests/join",
		strings.NewReader(fmt.Sprintf(`{"userId": %q}`, anna.UserID)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Forwarded-For", "203.0.113.7")
	rec = httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	var second api.GuestLogin
	if err := json.NewDecoder(rec.Body).Decode(&second); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("second pick: status = %d, err %v", rec.Code, err)
	}
	if got := syn.LoginAddresses[len(syn.LoginAddresses)-1]; got != "203.0.113.7" {
		t.Errorf("login address through Caddy = %q, want 203.0.113.7", got)
	}
	if second.AccessToken == login.AccessToken || second.DeviceID == login.DeviceID {
		t.Errorf("second login = %+v, same as the first", second)
	}
	if syn.TokenOwner(login.AccessToken) != anna.UserID {
		t.Error("the first device was signed out")
	}
}

func TestJoinAsGuestRefuses(t *testing.T) {
	s, _ := newTestServer(t)
	movie := newEvent(t, s, "Movie night", "alex")
	token := inviteToken(t, movie)

	// Someone not on the list, such as the organiser.
	if rec := post(s, "/api/invites/"+token+"/guests/join", fmt.Sprintf(`{"userId": %q}`, movie.UserID)); rec.Code != http.StatusNotFound {
		t.Errorf("not on the list: status = %d, want 404", rec.Code)
	}
	if rec := post(s, "/api/invites/nope/guests/join", `{"userId": "@a:test.local"}`); rec.Code != http.StatusNotFound {
		t.Errorf("unknown link: status = %d, want 404", rec.Code)
	}
	if rec := get(s, "/api/invites/nope/guests"); rec.Code != http.StatusNotFound {
		t.Errorf("list for unknown link: status = %d, want 404", rec.Code)
	}
}
