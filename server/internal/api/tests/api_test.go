package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Hyggr/Hyggr/server/internal/api"
	"github.com/Hyggr/Hyggr/server/internal/config"
)

func TestConfig(t *testing.T) {
	get := func(cfg config.Config) (body struct {
		ServerName      string    `json:"serverName"`
		DisabledPlugins *[]string `json:"disabledPlugins"`
	}) {
		t.Helper()
		rec := httptest.NewRecorder()
		api.New(cfg, nil, nil).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/config", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		return body
	}

	body := get(config.Config{ServerName: "example.org", PublicURL: "https://example.org"})
	if body.ServerName != "example.org" {
		t.Errorf("serverName = %q, want example.org", body.ServerName)
	}
	// An empty list, not null, so the web app can use it as it is.
	if body.DisabledPlugins == nil || len(*body.DisabledPlugins) != 0 {
		t.Errorf("disabledPlugins = %v, want []", body.DisabledPlugins)
	}

	body = get(config.Config{ServerName: "example.org", DisabledPlugins: []string{"wheel"}})
	if body.DisabledPlugins == nil || len(*body.DisabledPlugins) != 1 || (*body.DisabledPlugins)[0] != "wheel" {
		t.Errorf("disabledPlugins = %v, want [wheel]", body.DisabledPlugins)
	}
}

func TestUnknownRoute(t *testing.T) {
	s := api.New(config.Config{ServerName: "example.org"}, nil, nil)
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/nope", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}
