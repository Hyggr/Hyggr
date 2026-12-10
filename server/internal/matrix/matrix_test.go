package matrix_test

import (
	"context"
	"strings"
	"testing"

	"github.com/Hyggr/Hyggr/server/internal/config"
	"github.com/Hyggr/Hyggr/server/internal/matrix"
	"github.com/Hyggr/Hyggr/server/internal/matrix/matrixtest"
)

const secret = "test-secret"

func TestRegister(t *testing.T) {
	syn := matrixtest.New(t, secret)
	c := matrix.NewClient(syn.URL, secret)

	s, err := c.Register(context.Background(), "alex", "pw", "Alex", false)
	if err != nil {
		t.Fatal(err)
	}
	if s.UserID != "@alex:test.local" || s.AccessToken == "" || s.DeviceID == "" {
		t.Errorf("session = %+v", s)
	}
	if u := syn.User("@alex:test.local"); u == nil || u.DisplayName != "Alex" || u.Admin {
		t.Errorf("user = %+v", u)
	}
}

func TestRegisterWrongSecret(t *testing.T) {
	syn := matrixtest.New(t, secret)
	c := matrix.NewClient(syn.URL, "not-the-secret")

	_, err := c.Register(context.Background(), "alex", "pw", "Alex", false)
	if !matrix.HasCode(err, "M_FORBIDDEN") {
		t.Fatalf("err = %v, want M_FORBIDDEN", err)
	}
}

func TestRegisterGuest(t *testing.T) {
	syn := matrixtest.New(t, secret)
	c := matrix.NewClient(syn.URL, secret)

	userID, err := c.RegisterGuest(context.Background(), "Søren Ærø")
	if err != nil {
		t.Fatal(err)
	}
	// @soeren-aeroe-xxxx:test.local, with four hex digits.
	local := strings.TrimSuffix(strings.TrimPrefix(userID, "@"), ":test.local")
	base, suffix, _ := strings.Cut(local, "-aeroe-")
	if base != "soeren" || len(suffix) != 4 {
		t.Errorf("user ID = %s", userID)
	}
	u := syn.User(userID)
	if u == nil || u.DisplayName != "Søren Ærø" {
		t.Fatalf("user = %+v", u)
	}
	// The password isn't stored anywhere, nor guessable without the secret.
	if len(u.Password) < 32 {
		t.Errorf("password = %q, want a long derived one", u.Password)
	}
	if syn.Logouts != 1 {
		t.Errorf("logouts = %d, want 1 (the registration's login)", syn.Logouts)
	}

	// Each login is a new device, and works.
	first, err := c.LoginGuest(context.Background(), userID, "")
	if err != nil {
		t.Fatal(err)
	}
	second, err := c.LoginGuest(context.Background(), userID, "")
	if err != nil {
		t.Fatal(err)
	}
	if first.UserID != userID || syn.TokenOwner(first.AccessToken) != userID || first.DeviceID == second.DeviceID {
		t.Errorf("logins = %+v, %+v", first, second)
	}

	// Another instance's secret can't log in.
	other := matrix.NewClient(syn.URL, "another-secret")
	if _, err := other.LoginGuest(context.Background(), userID, ""); !matrix.HasCode(err, "M_FORBIDDEN") {
		t.Errorf("other secret: err = %v, want M_FORBIDDEN", err)
	}
}

func TestRegisterGuestRetriesTakenIDs(t *testing.T) {
	syn := matrixtest.New(t, secret)
	c := matrix.NewClient(syn.URL, secret)
	// Every short suffix is taken, so it has to switch to a long one.
	for i := range 1 << 16 {
		syn.TakenUsernames["alex-"+hex4(i)] = true
	}

	userID, err := c.RegisterGuest(context.Background(), "Alex")
	if err != nil {
		t.Fatal(err)
	}
	local := strings.TrimSuffix(strings.TrimPrefix(userID, "@alex-"), ":test.local")
	if len(local) != 8 {
		t.Errorf("user ID = %s, want an 8-digit suffix", userID)
	}
}

func hex4(i int) string {
	const digits = "0123456789abcdef"
	return string([]byte{digits[i>>12&15], digits[i>>8&15], digits[i>>4&15], digits[i&15]})
}

func TestSlugify(t *testing.T) {
	for name, want := range map[string]string{
		"Alex":                        "alex",
		"Søren Ærø":                   "soeren-aeroe",
		"Åse   O'Brien!":              "aase-o-brien",
		"  --Mia--  ":                 "mia",
		"🎉🎉":                          "",
		"A very long name indeed yes": "a-very-long-name-ind",
		"Ends with dash at twenty-x":  "ends-with-dash-at-tw",
	} {
		if got := matrix.Slugify(name); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestNewBotFirstStart(t *testing.T) {
	syn := matrixtest.New(t, secret)
	c := matrix.NewClient(syn.URL, secret)

	bot, err := matrix.NewBot(context.Background(), c, "hyggrbot")
	if err != nil {
		t.Fatal(err)
	}
	u := syn.User("@hyggrbot:test.local")
	if u == nil || !u.Admin {
		t.Fatalf("bot account = %+v, want an admin", u)
	}
	if bot.DeviceID != "HYGGR_SERVER" || syn.TokenOwner(bot.AccessToken) != u.ID {
		t.Errorf("bot session = %+v", bot.Session)
	}
	if syn.Logouts != 1 {
		t.Errorf("logouts = %d, want 1 (the registration's device)", syn.Logouts)
	}
	if len(syn.RateLimitLifted) != 1 || syn.RateLimitLifted[0] != u.ID {
		t.Errorf("rate limits lifted for %v", syn.RateLimitLifted)
	}
}

func TestNewBotLaterStart(t *testing.T) {
	syn := matrixtest.New(t, secret)
	c := matrix.NewClient(syn.URL, secret)
	first, err := matrix.NewBot(context.Background(), c, "hyggrbot")
	if err != nil {
		t.Fatal(err)
	}

	// A restart: the account exists, so it logs in on the same device.
	second, err := matrix.NewBot(context.Background(), c, "hyggrbot")
	if err != nil {
		t.Fatal(err)
	}
	if second.UserID != first.UserID || second.DeviceID != "HYGGR_SERVER" {
		t.Errorf("second session = %+v", second.Session)
	}
	if n := len(syn.User(first.UserID).Devices); n != 2 {
		// The registration's device (logged out) and HYGGR_SERVER.
		t.Errorf("bot has %d devices, want 2", n)
	}
}

func TestCreateEventRoom(t *testing.T) {
	syn := matrixtest.New(t, secret)
	c := matrix.NewClient(syn.URL, secret)
	bot, err := matrix.NewBot(context.Background(), c, "hyggrbot")
	if err != nil {
		t.Fatal(err)
	}

	roomID, err := bot.CreateEventRoom(context.Background(), config.Event{Title: "Movie night", Description: "Bring snacks"}, "@alex:test.local", true)
	if err != nil {
		t.Fatal(err)
	}
	if len(syn.Rooms) != 1 || syn.Rooms[0].ID != roomID || syn.Rooms[0].Creator != bot.UserID {
		t.Fatalf("rooms = %+v", syn.Rooms)
	}
	body := syn.Rooms[0].Body
	if body["room_version"] != "12" || body["name"] != "Movie night" || body["topic"] != "Bring snacks" {
		t.Errorf("room_version = %v, name = %v, topic = %v", body["room_version"], body["name"], body["topic"])
	}
	if invite := body["invite"].([]any); len(invite) != 1 || invite[0] != "@alex:test.local" {
		t.Errorf("invite = %v", invite)
	}

	state := map[string]map[string]any{}
	for _, e := range body["initial_state"].([]any) {
		e := e.(map[string]any)
		state[e["type"].(string)] = e["content"].(map[string]any)
	}
	if ev := state["hyggr.event"]; ev["title"] != nil || ev["organizer"] != "@alex:test.local" || ev["date"] != nil {
		t.Errorf("hyggr.event = %v", ev)
	}
	// The invite link is kept in the server's database, not in the room.
	if _, ok := state["hyggr.invite"]; ok {
		t.Errorf("hyggr.invite = %v, want no invite link in the room", state["hyggr.invite"])
	}
	if state["m.room.encryption"]["algorithm"] != "m.megolm.v1.aes-sha2" {
		t.Errorf("m.room.encryption = %v", state["m.room.encryption"])
	}

	pl := body["power_level_content_override"].(map[string]any)
	if users := pl["users"].(map[string]any); users["@alex:test.local"] != float64(100) || users[bot.UserID] != nil {
		t.Errorf("users = %v (the creator must not be listed in room v12)", users)
	}
	if events := pl["events"].(map[string]any); events["hyggr.event"] != float64(50) || events["hyggr.rsvp"] != float64(0) {
		t.Errorf("events = %v", events)
	}
}

func TestCreateEventRoomUnencrypted(t *testing.T) {
	syn := matrixtest.New(t, secret)
	bot, err := matrix.NewBot(context.Background(), matrix.NewClient(syn.URL, secret), "hyggrbot")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bot.CreateEventRoom(context.Background(), config.Event{Title: "Picnic"}, "@alex:test.local", false); err != nil {
		t.Fatal(err)
	}
	for _, e := range syn.Rooms[0].Body["initial_state"].([]any) {
		if e.(map[string]any)["type"] == "m.room.encryption" {
			t.Error("unencrypted event has m.room.encryption")
		}
	}
}
