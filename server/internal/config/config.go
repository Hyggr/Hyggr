// Package config reads the server's settings from environment variables.
package config

import (
	"fmt"
	"os"
	"strings"
)

type Event struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type Config struct {
	// Addr is where the HTTP server listens. Loopback only: the public origin is
	// Vite's dev proxy or Caddy in production.
	Addr string
	// ServerName is the Matrix server name of this instance, e.g. "localhost".
	ServerName string
	// PublicURL is the origin people open the web app at.
	PublicURL string
	// HomeserverURL is where the server reaches Synapse directly.
	HomeserverURL string
	// DatabaseURL is the PostgreSQL connection string for the hyggr database.
	DatabaseURL string
	// SharedSecret is Synapse's registration_shared_secret. It lets the server
	// create accounts although sign-up is closed, so it must never reach a browser.
	SharedSecret string
	// BotUsername is the localpart of the bot that creates event rooms, e.g.
	// "hyggrbot" for @hyggrbot:localhost.
	BotUsername string
	// DisabledPlugins are the IDs of the web app's plugins this instance turns
	// off for every event, e.g. ["wheel"]. Empty: all plugins are available.
	DisabledPlugins []string
}

func FromEnv() (Config, error) {
	c := Config{
		Addr:          env("HYGGR_ADDR", "127.0.0.1:3000"),
		ServerName:    env("HYGGR_SERVER_NAME", "localhost"),
		PublicURL:     env("HYGGR_PUBLIC_URL", "http://localhost:5173"),
		HomeserverURL: env("HYGGR_HOMESERVER_URL", "http://127.0.0.1:8008"),
		DatabaseURL:   env("HYGGR_DATABASE_URL", "postgres://hyggr:hyggr@127.0.0.1:5432/hyggr?sslmode=disable"),
		// The same development value as synapse/homeserver.yaml.
		SharedSecret: env("HYGGR_SHARED_SECRET", "hyggr-dev-secret"),
		BotUsername:  env("HYGGR_BOT_USERNAME", "hyggrbot"),
		// Comma-separated, e.g. "wheel,movies".
		DisabledPlugins: list(env("HYGGR_DISABLED_PLUGINS", "")),
	}
	if c.ServerName == "" {
		return c, fmt.Errorf("HYGGR_SERVER_NAME must not be empty")
	}
	if strings.TrimSpace(c.DatabaseURL) == "" {
		return c, fmt.Errorf("HYGGR_DATABASE_URL must not be empty")
	}
	if c.SharedSecret == "" {
		return c, fmt.Errorf("HYGGR_SHARED_SECRET must not be empty")
	}
	if c.BotUsername == "" {
		return c, fmt.Errorf("HYGGR_BOT_USERNAME must not be empty")
	}
	return c, nil
}

// list splits a comma-separated value, leaving out empty entries.
func list(value string) []string {
	out := []string{}
	for _, item := range strings.Split(value, ",") {
		if item = strings.TrimSpace(item); item != "" {
			out = append(out, item)
		}
	}
	return out
}

func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}
