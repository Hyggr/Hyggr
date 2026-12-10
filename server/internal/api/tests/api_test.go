package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Hyggr/Hyggr/server/internal/api"
	"github.com/Hyggr/Hyggr/server/internal/config"
	"github.com/Hyggr/Hyggr/server/internal/push"
)

func TestConfig(t *testing.T) {
	s := api.New(
		config.Config{
			ServerName:     "example.org",
			PublicURL:      "https://example.org",
			PushGatewayURL: "https://example.org/_matrix/push/v1/notify",
		},
		nil,
		nil,
		&push.Gateway{PublicKey: "BPublic"},
	)
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/config", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body struct {
		ServerName string `json:"serverName"`
		Push       struct {
			AppID, PublicKey, GatewayURL string
		} `json:"push"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.ServerName != "example.org" {
		t.Errorf("serverName = %q, want example.org", body.ServerName)
	}
	if body.Push.AppID != push.AppID || body.Push.PublicKey != "BPublic" || body.Push.GatewayURL != "https://example.org/_matrix/push/v1/notify" {
		t.Errorf("push = %+v", body.Push)
	}
}

// The push gateway is served next to the API, for homeservers to post to.
func TestPushGatewayRoute(t *testing.T) {
	s := api.New(config.Config{ServerName: "example.org"}, nil, nil, &push.Gateway{})
	rec := httptest.NewRecorder()
	body := strings.NewReader(`{"notification":{"devices":[]}}`)
	s.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, push.Path, body))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"rejected":[]`) {
		t.Fatalf("got %d %s, want 200 with no rejected pushkeys", rec.Code, rec.Body)
	}
}

func TestUnknownRoute(t *testing.T) {
	s := api.New(config.Config{ServerName: "example.org"}, nil, nil, nil)
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/nope", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}
