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
	s := api.New(
		config.Config{
			ServerName: "example.org",
			PublicURL:  "https://example.org",
		},
		nil,
		nil,
	)
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/config", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body["serverName"] != "example.org" {
		t.Errorf("serverName = %q, want example.org", body["serverName"])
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
