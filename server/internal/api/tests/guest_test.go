package api_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Hyggr/Hyggr/server/internal/api"
	"github.com/Hyggr/Hyggr/server/internal/store"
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
// forwardedFor is the X-Forwarded-For Caddy would add, or "" for none.
func pickName(t *testing.T, s *api.Server, e event, userID, forwardedFor string) api.GuestLogin {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, inviteGuestsPath(t, e)+"/join",
		strings.NewReader(fmt.Sprintf(`{"userId": %q}`, userID)))
	req.Header.Set("Content-Type", "application/json")
	if forwardedFor != "" {
		req.Header.Set("X-Forwarded-For", forwardedFor)
	}
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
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
	return requestAs(s, http.MethodGet, guestsPath(roomID), token, "")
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

	// Whoever has the link sees the names.
	rec := get(s, inviteGuestsPath(t, movie))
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
	login := pickName(t, s, movie, anna.UserID, "")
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
	second := pickName(t, s, movie, anna.UserID, "203.0.113.7")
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
	s, _, db := newTestServerWithStore(t)
	movie := newEvent(t, s, "Movie night", "alex")
	token := inviteToken(t, movie)
	// A link that outlived its event, with a name still on its list.
	ctx := context.Background()
	if err := db.CreateInvite(ctx, "!deleted:test.local", "stale"); err != nil {
		t.Fatal(err)
	}
	if err := db.SaveGuest(ctx, store.Guest{RoomID: "!deleted:test.local", Name: "Ann", UserID: "@ann:test.local"}); err != nil {
		t.Fatal(err)
	}
	if rec := post(s, "/api/invites/stale/guests/join", `{"userId": "@ann:test.local"}`); rec.Code != http.StatusNotFound {
		t.Errorf("deleted event: status = %d, want 404", rec.Code)
	}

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

// inviteGuestsPath is the participant list behind an invite link: GET lists it,
// POST adds your own name.
func inviteGuestsPath(t *testing.T, e event) string {
	t.Helper()
	return "/api/invites/" + inviteToken(t, e) + "/guests"
}

func TestAddSelfAsGuest(t *testing.T) {
	s, syn := newTestServer(t)
	movie := newEvent(t, s, "Movie night", "alex")
	addGuest(t, s, movie, "Anna")

	// Someone not on the list types their own name and is signed in as it.
	rec := post(s, inviteGuestsPath(t, movie), `{"name": " Carl "}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
	}
	var login api.GuestLogin
	if err := json.NewDecoder(rec.Body).Decode(&login); err != nil {
		t.Fatal(err)
	}
	if login.RoomID != movie.RoomID || !strings.HasPrefix(login.UserID, "@carl-") || syn.TokenOwner(login.AccessToken) != login.UserID {
		t.Errorf("login = %+v", login)
	}
	if u := syn.User(login.UserID); u == nil || u.DisplayName != "Carl" || u.Admin {
		t.Errorf("Carl's account = %+v", u)
	}
	if m, _ := syn.State(movie.RoomID, "m.room.member", login.UserID).(map[string]any); m["membership"] != "invite" {
		t.Errorf("Carl's membership = %v, want invite", m)
	}

	// Carl is on the list now, so he can pick his name on another device.
	rec = get(s, inviteGuestsPath(t, movie))
	var list api.ListGuestsResponse
	if err := json.NewDecoder(rec.Body).Decode(&list); err != nil {
		t.Fatal(err)
	}
	if len(list.Guests) != 2 || list.Guests[1] != (api.Participant{Name: "Carl", UserID: login.UserID}) {
		t.Errorf("guests = %+v", list.Guests)
	}
	pickName(t, s, movie, login.UserID, "")
}

func TestAddSelfAsGuestRefuses(t *testing.T) {
	s, syn, db := newTestServerWithStore(t)
	movie := newEvent(t, s, "Movie night", "alex")
	addGuest(t, s, movie, "Anna")
	// A link that outlived its event, e.g. if revoking it failed when the event was deleted.
	if err := db.CreateInvite(context.Background(), "!deleted:test.local", "stale"); err != nil {
		t.Fatal(err)
	}
	users := len(syn.Users)

	for name, tc := range map[string]struct {
		path, body string
		want       int
	}{
		"name on the list": {inviteGuestsPath(t, movie), `{"name": "anna"}`, http.StatusConflict},
		"empty name":       {inviteGuestsPath(t, movie), `{"name": " "}`, http.StatusBadRequest},
		"long name":        {inviteGuestsPath(t, movie), `{"name": "` + strings.Repeat("x", 81) + `"}`, http.StatusBadRequest},
		"unknown link":     {"/api/invites/nope/guests", `{"name": "Carl"}`, http.StatusNotFound},
		"deleted event":    {"/api/invites/stale/guests", `{"name": "Carl"}`, http.StatusNotFound},
	} {
		if rec := post(s, tc.path, tc.body); rec.Code != tc.want {
			t.Errorf("%s: status = %d, want %d", name, rec.Code, tc.want)
		}
	}
	if len(syn.Users) != users {
		t.Errorf("accounts were made: %d users, want %d", len(syn.Users), users)
	}
}

func TestClaimGuest(t *testing.T) {
	s, syn := newTestServer(t)
	movie := newEvent(t, s, "Movie night", "alex")
	syn.Join(movie.UserID, movie.RoomID)
	alfredP := addGuest(t, s, movie, "Alfred P.")
	bo := addGuest(t, s, movie, "Bo")
	claim := func(token, userID string) *httptest.ResponseRecorder {
		return postAs(s, token, inviteGuestsPath(t, movie)+"/claim", fmt.Sprintf(`{"userId": %q}`, userID))
	}

	// Alfred, signed in with his own account, claims "Alfred P.": he's invited,
	// and told the name to go by.
	alfred := signUp(t, s, "alfred")
	rec := claim(alfred.AccessToken, alfredP.UserID)
	if rec.Code != http.StatusOK {
		t.Fatalf("claim: status = %d, body %s", rec.Code, rec.Body)
	}
	var res struct{ RoomID, Name string }
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil || res.RoomID != movie.RoomID || res.Name != "Alfred P." {
		t.Errorf("response = %+v, %v", res, err)
	}
	if m, _ := syn.State(movie.RoomID, "m.room.member", alfred.UserID).(map[string]any); m["membership"] != "invite" {
		t.Errorf("Alfred's membership = %v, want invite", m)
	}

	// The name is off the list, so it can't be picked or claimed again.
	rec = get(s, inviteGuestsPath(t, movie))
	var list api.ListGuestsResponse
	if err := json.NewDecoder(rec.Body).Decode(&list); err != nil {
		t.Fatal(err)
	}
	if len(list.Guests) != 1 || list.Guests[0] != bo {
		t.Errorf("names behind the link = %+v, want only Bo", list.Guests)
	}
	if rec := post(s, inviteGuestsPath(t, movie)+"/join", fmt.Sprintf(`{"userId": %q}`, alfredP.UserID)); rec.Code != http.StatusNotFound {
		t.Errorf("picking a claimed name: status = %d, want 404", rec.Code)
	}
	sam := signUp(t, s, "sam")
	if rec := claim(sam.AccessToken, alfredP.UserID); rec.Code != http.StatusNotFound {
		t.Errorf("claiming it again: status = %d, want 404", rec.Code)
	}

	// Once Alfred goes by the name in the room, it can't be added again.
	syn.Join(alfred.UserID, movie.RoomID)
	syn.SetState(movie.RoomID, "m.room.member", alfred.UserID, map[string]string{"membership": "join", "displayname": "Alfred P."})
	if rec := postAs(s, movie.AccessToken, guestsPath(movie.RoomID), `{"name": "alfred p."}`); rec.Code != http.StatusConflict {
		t.Errorf("adding the name again: status = %d, want 409", rec.Code)
	}

	// A guest account, an unknown name and a signed-out caller are refused.
	boLogin := pickName(t, s, movie, bo.UserID, "")
	if rec := claim(boLogin.AccessToken, bo.UserID); rec.Code != http.StatusForbidden {
		t.Errorf("guest account: status = %d, want 403", rec.Code)
	}
	if rec := claim(sam.AccessToken, "@nobody:test.local"); rec.Code != http.StatusNotFound {
		t.Errorf("not on the list: status = %d, want 404", rec.Code)
	}
	if rec := claim("", bo.UserID); rec.Code != http.StatusUnauthorized {
		t.Errorf("signed out: status = %d, want 401", rec.Code)
	}

	// A name someone has signed in as is taken, and someone in the event
	// can't claim another name.
	if rec := claim(sam.AccessToken, bo.UserID); rec.Code != http.StatusConflict {
		t.Errorf("name in use: status = %d, want 409", rec.Code)
	}
	cy := addGuest(t, s, movie, "Cy")
	if rec := claim(alfred.AccessToken, cy.UserID); rec.Code != http.StatusConflict {
		t.Errorf("already in the event: status = %d, want 409", rec.Code)
	}
	if rec := get(s, inviteGuestsPath(t, movie)); !strings.Contains(rec.Body.String(), cy.UserID) ||
		!strings.Contains(rec.Body.String(), bo.UserID) {
		t.Errorf("refused claims took names off the list: %s", rec.Body)
	}
}
