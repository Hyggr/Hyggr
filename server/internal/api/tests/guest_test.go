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

// newEvent creates an event with a name-only organiser and returns it.
func newEvent(t *testing.T, s *api.Server, title, organizer string) api.CreateEventResponse {
	t.Helper()
	rec := post(s, "/api/events", fmt.Sprintf(`{"title": %q, "displayName": %q}`, title, organizer))
	var event api.CreateEventResponse
	if err := json.NewDecoder(rec.Body).Decode(&event); err != nil {
		t.Fatal(err)
	}
	return event
}

func guestsPath(roomID string) string {
	return "/api/events/" + url.PathEscape(roomID) + "/guests"
}

func guestBody(name string, guest api.CreateEventResponse) string {
	return fmt.Sprintf(`{"name": %q, "userId": %q, "accessToken": %q, "deviceId": %q}`,
		name, guest.UserID, guest.AccessToken, guest.DeviceID)
}

func TestSaveGuest(t *testing.T) {
	s, _, db := newTestServerWithStore(t)
	event := newEvent(t, s, "Movie night", "Alex")
	// Any working login stands in for a guest account: the fake Synapse has no
	// guest sign-up.
	anna := newEvent(t, s, "Other", "Anna")

	rec := postAs(s, event.AccessToken, guestsPath(event.RoomID), guestBody(" Anna ", anna))
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
	}
	var res api.Participant
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatal(err)
	}
	if res.Name != "Anna" || res.UserID != anna.UserID {
		t.Errorf("response = %+v, want Anna, %s", res, anna.UserID)
	}
	db.mu.Lock()
	saved := db.guests
	db.mu.Unlock()
	if len(saved) != 1 || saved[0].RoomID != event.RoomID || saved[0].Name != "Anna" ||
		saved[0].AccessToken != anna.AccessToken || saved[0].DeviceID != anna.DeviceID {
		t.Errorf("saved = %+v", saved)
	}

	// The same name twice on one list.
	ben := newEvent(t, s, "Other", "Ben")
	if rec := postAs(s, event.AccessToken, guestsPath(event.RoomID), guestBody("Anna", ben)); rec.Code != http.StatusConflict {
		t.Errorf("same name: status = %d, want 409", rec.Code)
	}
}

func TestSaveGuestOnlyOrganisers(t *testing.T) {
	s, _ := newTestServer(t)
	event := newEvent(t, s, "Movie night", "Alex")
	sam := newEvent(t, s, "Picnic", "Sam")
	anna := newEvent(t, s, "Other", "Anna")

	if rec := postAs(s, sam.AccessToken, guestsPath(event.RoomID), guestBody("Anna", anna)); rec.Code != http.StatusForbidden {
		t.Errorf("not an organiser: status = %d, want 403", rec.Code)
	}
	if rec := post(s, guestsPath(event.RoomID), guestBody("Anna", anna)); rec.Code != http.StatusUnauthorized {
		t.Errorf("not signed in: status = %d, want 401", rec.Code)
	}
	if rec := postAs(s, "nope", guestsPath(event.RoomID), guestBody("Anna", anna)); rec.Code != http.StatusUnauthorized {
		t.Errorf("unknown token: status = %d, want 401", rec.Code)
	}
	if rec := postAs(s, event.AccessToken, guestsPath("!unknown:test.local"), guestBody("Anna", anna)); rec.Code != http.StatusNotFound {
		t.Errorf("unknown room: status = %d, want 404", rec.Code)
	}
}

func TestSaveGuestChecksLogin(t *testing.T) {
	s, _ := newTestServer(t)
	event := newEvent(t, s, "Movie night", "Alex")
	anna := newEvent(t, s, "Other", "Anna")

	wrongUser := anna
	wrongUser.UserID = event.UserID
	broken := anna
	broken.AccessToken = "not-a-token"
	missing := anna
	missing.DeviceID = ""
	for name, guest := range map[string]api.CreateEventResponse{
		"token for another user": wrongUser,
		"unknown token":          broken,
		"no device":              missing,
	} {
		if rec := postAs(s, event.AccessToken, guestsPath(event.RoomID), guestBody("Anna", guest)); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", name, rec.Code)
		}
	}
	if rec := postAs(s, event.AccessToken, guestsPath(event.RoomID), guestBody("  ", anna)); rec.Code != http.StatusBadRequest {
		t.Errorf("empty name: status = %d, want 400", rec.Code)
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
	event := newEvent(t, s, "Movie night", "Alex")
	anna := newEvent(t, s, "Other", "Anna")
	ben := newEvent(t, s, "Other", "Ben")
	for name, guest := range map[string]api.CreateEventResponse{"Anna": anna, "Ben": ben} {
		if rec := postAs(s, event.AccessToken, guestsPath(event.RoomID), guestBody(name, guest)); rec.Code != http.StatusCreated {
			t.Fatalf("adding %s: status = %d, body %s", name, rec.Code, rec.Body)
		}
	}

	// Only invited, Alex can't see the list yet.
	if rec := getGuests(s, event.AccessToken, event.RoomID); rec.Code != http.StatusForbidden {
		t.Errorf("before joining: status = %d, want 403", rec.Code)
	}
	if rec := getGuests(s, "", event.RoomID); rec.Code != http.StatusUnauthorized {
		t.Errorf("not signed in: status = %d, want 401", rec.Code)
	}

	syn.Join(event.UserID, event.RoomID)
	rec := getGuests(s, event.AccessToken, event.RoomID)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
	}
	if strings.Contains(rec.Body.String(), anna.AccessToken) {
		t.Error("the list includes a guest's access token")
	}
	var res api.ListGuestsResponse
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatal(err)
	}
	names := map[string]string{}
	for _, g := range res.Guests {
		names[g.Name] = g.UserID
	}
	if len(res.Guests) != 2 || names["Anna"] != anna.UserID || names["Ben"] != ben.UserID {
		t.Errorf("guests = %+v", res.Guests)
	}

	// A room without guests gives an empty list, not null.
	syn.Join(anna.UserID, anna.RoomID)
	rec = getGuests(s, anna.AccessToken, anna.RoomID)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"guests":[]`) {
		t.Errorf("no guests: status = %d, body %s", rec.Code, rec.Body)
	}
}

// inviteToken is the token at the end of an event's invite link.
func inviteToken(t *testing.T, event api.CreateEventResponse) string {
	t.Helper()
	u, err := url.Parse(event.InviteLink)
	if err != nil || u.Query().Get("token") == "" {
		t.Fatalf("invite link %q has no token", event.InviteLink)
	}
	return u.Query().Get("token")
}

func TestJoinAsGuest(t *testing.T) {
	s, syn := newTestServer(t)
	event := newEvent(t, s, "Movie night", "Alex")
	anna := newEvent(t, s, "Other", "Anna")
	if rec := postAs(s, event.AccessToken, guestsPath(event.RoomID), guestBody("Anna", anna)); rec.Code != http.StatusCreated {
		t.Fatalf("adding Anna: status = %d, body %s", rec.Code, rec.Body)
	}
	// Rooms made before guests were allowed don't let them join yet.
	syn.SetState(event.RoomID, "m.room.guest_access", "", map[string]any{"guest_access": "forbidden"})
	token := inviteToken(t, event)

	// Whoever has the link sees the names, without the logins.
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/invites/"+token+"/guests", nil))
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), anna.AccessToken) {
		t.Fatalf("list: status = %d, body %s", rec.Code, rec.Body)
	}
	var list api.ListGuestsResponse
	if err := json.NewDecoder(rec.Body).Decode(&list); err != nil {
		t.Fatal(err)
	}
	if len(list.Guests) != 1 || list.Guests[0].Name != "Anna" || list.Guests[0].UserID != anna.UserID {
		t.Errorf("guests = %+v", list.Guests)
	}

	// Picking Anna gives her login, and she's invited to the room.
	rec = post(s, "/api/invites/"+token+"/guests/join", fmt.Sprintf(`{"userId": %q}`, anna.UserID))
	if rec.Code != http.StatusOK {
		t.Fatalf("join: status = %d, body %s", rec.Code, rec.Body)
	}
	var login api.GuestLogin
	if err := json.NewDecoder(rec.Body).Decode(&login); err != nil {
		t.Fatal(err)
	}
	want := api.GuestLogin{RoomID: event.RoomID, UserID: anna.UserID, AccessToken: anna.AccessToken, DeviceID: anna.DeviceID}
	if login != want {
		t.Errorf("login = %+v, want %+v", login, want)
	}
	if m, _ := syn.State(event.RoomID, "m.room.member", anna.UserID).(map[string]any); m["membership"] != "invite" {
		t.Errorf("Anna's membership = %v, want invite", m)
	}
	if ga, _ := syn.State(event.RoomID, "m.room.guest_access", "").(map[string]any); ga["guest_access"] != "can_join" {
		t.Errorf("guest_access = %v, want can_join", ga)
	}

	// Picking her again, once she's in the room, still works.
	syn.Join(anna.UserID, event.RoomID)
	if rec := post(s, "/api/invites/"+token+"/guests/join", fmt.Sprintf(`{"userId": %q}`, anna.UserID)); rec.Code != http.StatusOK {
		t.Errorf("join again: status = %d, body %s", rec.Code, rec.Body)
	}
}

func TestJoinAsGuestRefuses(t *testing.T) {
	s, _ := newTestServer(t)
	event := newEvent(t, s, "Movie night", "Alex")
	token := inviteToken(t, event)

	// Someone not on the list, such as the organiser.
	if rec := post(s, "/api/invites/"+token+"/guests/join", fmt.Sprintf(`{"userId": %q}`, event.UserID)); rec.Code != http.StatusNotFound {
		t.Errorf("not on the list: status = %d, want 404", rec.Code)
	}
	if rec := post(s, "/api/invites/nope/guests/join", `{"userId": "@a:test.local"}`); rec.Code != http.StatusNotFound {
		t.Errorf("unknown link: status = %d, want 404", rec.Code)
	}
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/invites/nope/guests", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("list for unknown link: status = %d, want 404", rec.Code)
	}
}
