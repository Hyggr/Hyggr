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
