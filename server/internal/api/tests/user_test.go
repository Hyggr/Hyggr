package api_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/Hyggr/Hyggr/server/internal/matrix"
	"github.com/Hyggr/Hyggr/server/internal/matrix/matrixtest"
)

func TestCreateUser(t *testing.T) {
	s, syn := newTestServer(t)

	rec := post(s, "/api/users", `{"username": " Alex ", "password": "hunter22", "displayName": " Alex P "}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
	}
	var res matrix.Session
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatal(err)
	}
	want := "@alex:" + matrixtest.ServerName
	if res.UserID != want || syn.TokenOwner(res.AccessToken) != want || res.DeviceID == "" {
		t.Errorf("response = %+v", res)
	}
	u := syn.User(want)
	if u == nil || u.Password != "hunter22" || u.DisplayName != "Alex P" || u.Admin {
		t.Errorf("user = %+v", u)
	}

	// The same username again is taken.
	if rec := post(s, "/api/users", `{"username": "alex", "password": "hunter22"}`); rec.Code != http.StatusConflict {
		t.Errorf("second sign-up: status = %d, want 409", rec.Code)
	}
}

func TestCreateUserDefaultsDisplayName(t *testing.T) {
	s, syn := newTestServer(t)
	if rec := post(s, "/api/users", `{"username": "sam", "password": "hunter22"}`); rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
	}
	if u := syn.User("@sam:" + matrixtest.ServerName); u == nil || u.DisplayName != "sam" {
		t.Errorf("user = %+v", u)
	}
}

func TestCreateUserValidation(t *testing.T) {
	s, syn := newTestServer(t)
	for _, body := range []string{
		`{"password": "hunter22"}`,
		`{"username": "  ", "password": "hunter22"}`,
		`{"username": "alex"}`,
		`{"username": "alex", "password": "short"}`,
		`{"username": "søren", "password": "hunter22"}`,
		`{"username": "alex smith", "password": "hunter22"}`,
		`{"username": "_bridge", "password": "hunter22"}`,
		`{"username": "` + strings.Repeat("a", 65) + `", "password": "hunter22"}`,
		`{"username": "alex", "password": "hunter22", "displayName": "` + strings.Repeat("x", 81) + `"}`,
		`{"username": "alex", "password": "hunter22", "admin": true}`,
		`not json`,
	} {
		if rec := post(s, "/api/users", body); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", body, rec.Code)
		}
	}
	// Only the bot exists.
	if len(syn.Users) != 1 {
		t.Errorf("users = %v", syn.Users)
	}
}

func TestUpgradeGuest(t *testing.T) {
	s, syn := newTestServer(t)
	movie := newEvent(t, s, "Movie night", "alex")
	anna := addGuest(t, s, movie, "Anna")
	phone := pickName(t, s, movie, anna.UserID, "")
	laptop := pickName(t, s, movie, anna.UserID, "")

	if rec := postAs(s, laptop.AccessToken, "/api/users/upgrade", `{"password": "hunter22"}`); rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
	}
	if u := syn.User(anna.UserID); u.Password != "hunter22" {
		t.Errorf("password = %q, want the chosen one", u.Password)
	}
	// The device that upgraded stays signed in; the others came in through the link.
	if syn.TokenOwner(laptop.AccessToken) != anna.UserID {
		t.Error("the upgrading device was signed out")
	}
	if syn.TokenOwner(phone.AccessToken) != "" {
		t.Error("another device is still signed in")
	}
	// Anna is off the list, so the link no longer signs anyone in as her.
	if rec := get(s, inviteGuestsPath(t, movie)); strings.Contains(rec.Body.String(), anna.UserID) {
		t.Errorf("Anna is still on the list: %s", rec.Body)
	}
	// And she's no longer a guest: she can organise.
	if rec := postAs(s, laptop.AccessToken, "/api/events", `{"title": "Picnic"}`); rec.Code != http.StatusCreated {
		t.Errorf("creating an event after upgrading: status = %d, body %s", rec.Code, rec.Body)
	}

	// Only once.
	if rec := postAs(s, laptop.AccessToken, "/api/users/upgrade", `{"password": "hunter23"}`); rec.Code != http.StatusConflict {
		t.Errorf("upgrading again: status = %d, want 409", rec.Code)
	}
}

func TestUpgradeGuestRefuses(t *testing.T) {
	s, syn := newTestServer(t)
	movie := newEvent(t, s, "Movie night", "alex")
	anna := addGuest(t, s, movie, "Anna")
	login := pickName(t, s, movie, anna.UserID, "")

	for _, c := range []struct {
		name, token, body string
		want              int
	}{
		{"short password", login.AccessToken, `{"password": "short"}`, http.StatusBadRequest},
		{"not signed in", "", `{"password": "hunter22"}`, http.StatusUnauthorized},
		{"unknown token", "nope", `{"password": "hunter22"}`, http.StatusUnauthorized},
		{"account with a password", movie.AccessToken, `{"password": "hunter22"}`, http.StatusConflict},
	} {
		if rec := postAs(s, c.token, "/api/users/upgrade", c.body); rec.Code != c.want {
			t.Errorf("%s: status = %d, want %d", c.name, rec.Code, c.want)
		}
	}
	if u := syn.User(movie.UserID); u.Password != "password1" {
		t.Errorf("the organiser's password changed to %q", u.Password)
	}
	// Anna is still a guest.
	pickName(t, s, movie, anna.UserID, "")
}
