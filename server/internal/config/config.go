// Package config reads the server's settings from environment variables.
package config

import (
	"cmp"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Hyggr/Hyggr/server/internal/push"
)

type Event struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	// Date (RFC 3339) and Location are nil while not decided.
	Date     *string `json:"date"`
	Location *string `json:"location"`
}

type Config struct {
	// Addr is where the HTTP server listens, loopback by default: the public
	// origin is Vite's dev proxy or Caddy in production.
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
	// SMTP is the mail server for emails about changes to events. With no
	// host, none are sent.
	SMTP SMTP
	// TimeZone is the time zone dates are written in in emails.
	TimeZone *time.Location
	// PushGatewayURL is where the homeserver posts push notifications for
	// pushers the web app registers: this server's push gateway.
	PushGatewayURL string
	// PushGatewayAddr is an extra address that serves only the push gateway,
	// or "" for none. For a homeserver that can't reach Addr, like Synapse in
	// a container in development.
	PushGatewayAddr string
}

// SMTP is a mail server, reached with STARTTLS when it offers it.
type SMTP struct {
	Host           string
	Port           int
	User, Password string
	// From is the sender address, which the server must be allowed to send for.
	From string
}

func FromEnv() (Config, error) {
	c := Config{
		Addr:          env("HYGGR_ADDR", "127.0.0.1:3000"),
		ServerName:    env("HYGGR_SERVER_NAME", "localhost"),
		PublicURL:     env("HYGGR_PUBLIC_URL", "http://localhost:5173"),
		HomeserverURL: env("HYGGR_HOMESERVER_URL", "http://127.0.0.1:8008"),
		DatabaseURL:   env("HYGGR_DATABASE_URL", "postgres://hyggr:hyggr@127.0.0.1:5432/hyggr?sslmode=disable"),
		// The same development value as synapse/dev.yaml.
		SharedSecret: env("HYGGR_SHARED_SECRET", "hyggr-dev-secret"),
		BotUsername:  env("HYGGR_BOT_USERNAME", "hyggrbot"),
		SMTP: SMTP{
			Host:     env("HYGGR_SMTP_HOST", ""),
			User:     env("HYGGR_SMTP_USER", ""),
			Password: env("HYGGR_SMTP_PASSWORD", ""),
			From:     env("HYGGR_SMTP_FROM", ""),
		},
	}
	port, err := strconv.Atoi(env("HYGGR_SMTP_PORT", "587"))
	if err != nil {
		return c, fmt.Errorf("HYGGR_SMTP_PORT: %w", err)
	}
	c.SMTP.Port = port
	if c.SMTP.Host != "" && c.SMTP.From == "" {
		return c, fmt.Errorf("HYGGR_SMTP_FROM must be set with HYGGR_SMTP_HOST")
	}
	c.TimeZone, err = time.LoadLocation(env("HYGGR_TIME_ZONE", "Europe/Copenhagen"))
	if err != nil {
		return c, fmt.Errorf("HYGGR_TIME_ZONE: %w", err)
	}
	// Links are made by appending a path.
	c.PublicURL = strings.TrimRight(c.PublicURL, "/")
	// Empty counts as unset: compose passes an unset variable on as empty.
	c.PushGatewayURL = cmp.Or(os.Getenv("HYGGR_PUSH_GATEWAY_URL"), c.PublicURL+push.Path)
	c.PushGatewayAddr = env("HYGGR_PUSH_GATEWAY_ADDR", "")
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

func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}
