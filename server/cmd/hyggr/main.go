// Command hyggr runs the Hyggr server.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/Hyggr/Hyggr/server/internal/api"
	"github.com/Hyggr/Hyggr/server/internal/config"
	"github.com/Hyggr/Hyggr/server/internal/matrix"
	"github.com/Hyggr/Hyggr/server/internal/notify"
	"github.com/Hyggr/Hyggr/server/internal/push"
	"github.com/Hyggr/Hyggr/server/internal/store"

	// The time zones, for a server without them installed (e.g. the static
	// binary in a container).
	_ "time/tzdata"
)

func main() {
	if err := run(); err != nil {
		slog.Error("hyggr stopped", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.FromEnv()
	if err != nil {
		return err
	}

	// Cancelled on Ctrl-C or SIGTERM; background work should stop when it is.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	startupCtx, cancelStartup := context.WithTimeout(ctx, 30*time.Second)

	db, err := store.Open(startupCtx, cfg.DatabaseURL)
	if err != nil {
		cancelStartup()
		return err
	}
	defer db.Close()

	public, private, err := db.VAPIDKeys(startupCtx, push.GenerateKeys)
	cancelStartup()
	if err != nil {
		return err
	}
	gateway := &push.Gateway{PublicKey: public, PrivateKey: private, Contact: pushContact(cfg.PublicURL)}

	bot, err := startBot(ctx, cfg)
	if err != nil {
		return err
	}
	slog.Info("bot logged in", "user_id", bot.UserID)

	if cfg.SMTP.Host == "" {
		slog.Info("no emails about changes to events: HYGGR_SMTP_HOST is not set")
	} else {
		n := &notify.Notifier{
			Bot:       bot,
			Store:     db,
			Mail:      notify.SMTP(cfg.SMTP),
			PublicURL: cfg.PublicURL,
			Location:  cfg.TimeZone,
		}
		go n.Run(ctx)
	}

	servers := []*http.Server{{
		Addr:              cfg.Addr,
		Handler:           api.New(cfg, db, bot, gateway),
		ReadHeaderTimeout: 10 * time.Second,
	}}
	if cfg.PushGatewayAddr != "" {
		gatewayOnly := http.NewServeMux()
		gatewayOnly.Handle("POST "+push.Path, gateway)
		servers = append(servers, &http.Server{
			Addr:              cfg.PushGatewayAddr,
			Handler:           gatewayOnly,
			ReadHeaderTimeout: 10 * time.Second,
		})
	}

	errc := make(chan error, len(servers))
	for _, srv := range servers {
		go func() {
			slog.Info("hyggr listening", "addr", srv.Addr, "server_name", cfg.ServerName)
			if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				errc <- err
			}
		}()
	}
	slog.Info("push gateway", "url", cfg.PushGatewayURL)

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}

	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var errs []error
	for _, srv := range servers {
		errs = append(errs, srv.Shutdown(shutdownCtx))
	}
	return errors.Join(errs...)
}

// pushContact is how push services can reach whoever runs this instance: its
// address if that's https, otherwise an email address at its host name.
func pushContact(publicURL string) string {
	if strings.HasPrefix(publicURL, "https://") {
		return publicURL
	}
	host := "localhost"
	if u, err := url.Parse(publicURL); err == nil && u.Hostname() != "" {
		host = u.Hostname()
	}
	return "hyggr@" + host
}

// startBot logs the bot in. Synapse takes a few seconds to start after
// `mise run up`, so connection errors are retried for a while. If Synapse is
// limiting logins, it waits as long as Synapse asks.
func startBot(ctx context.Context, cfg config.Config) (*matrix.Bot, error) {
	client := matrix.NewClient(cfg.HomeserverURL, cfg.SharedSecret)
	deadline := time.Now().Add(60 * time.Second)
	for {
		bot, err := matrix.NewBot(ctx, client, cfg.BotUsername)
		var mxErr *matrix.Error
		wait := 2 * time.Second
		switch {
		case err == nil:
			return bot, nil
		case errors.As(err, &mxErr) && mxErr.Code == "M_LIMIT_EXCEEDED":
			wait = max(mxErr.RetryAfter, time.Second)
			slog.Warn("Synapse is limiting logins, waiting", "retry_in", wait.Round(time.Second))
			deadline = time.Now().Add(wait + 60*time.Second)
		case errors.As(err, &mxErr):
			// Synapse answered but refused, e.g. a wrong shared secret: waiting won't help.
			return nil, fmt.Errorf("logging in the bot: %w", err)
		case time.Now().After(deadline):
			return nil, fmt.Errorf("no answer from Synapse at %s (is it running? `mise run up`): %w", cfg.HomeserverURL, err)
		default:
			slog.Info("waiting for Synapse", "url", cfg.HomeserverURL, "err", err)
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(wait):
		}
	}
}
