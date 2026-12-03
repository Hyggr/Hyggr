// Package api is the Hyggr HTTP API that the web app calls under /api.
package api

import (
	"context"
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"

	"github.com/Hyggr/Hyggr/server/internal/config"
	"github.com/Hyggr/Hyggr/server/internal/matrix"
	"github.com/Hyggr/Hyggr/server/internal/store"
)

// Store is what the API keeps in Hyggr's database. *store.Store implements it;
// tests use an in-memory one.
type Store interface {
	CreateInvite(ctx context.Context, roomID, token string) error
	LookupInvite(ctx context.Context, token string) (string, error)
	RoomInvite(ctx context.Context, roomID string) (string, error)
	RevokeInvites(ctx context.Context, roomID string) error
	SaveGuest(ctx context.Context, g store.Guest) error
	RoomGuests(ctx context.Context, roomID string) ([]store.Guest, error)
	IsGuest(ctx context.Context, userID string) (bool, error)
	DeleteGuest(ctx context.Context, roomID, userID string) error
	DeleteGuestAccount(ctx context.Context, userID string) (store.Guest, error)
}

type Server struct {
	cfg   config.Config
	mux   *http.ServeMux
	store Store
	bot   *matrix.Bot
	// joinLocks holds a *sync.Mutex per event room, for admit.
	joinLocks sync.Map
}

// New returns the API with all routes registered. bot is the logged-in bot
// that creates event rooms.
func New(cfg config.Config, db Store, bot *matrix.Bot) *Server {
	s := &Server{
		cfg:   cfg,
		mux:   http.NewServeMux(),
		store: db,
		bot:   bot,
	}
	s.mux.HandleFunc("GET /api/health", s.health)
	s.mux.HandleFunc("GET /api/config", s.config)
	s.mux.HandleFunc("GET /api/{$}", s.root)
	s.registerUserRoutes()
	s.registerEventRoutes()
	s.registerInviteRoutes()
	s.registerGuestRoutes()
	s.registerParticipantRoutes()
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// config tells the web app which instance it is talking to.
func (s *Server) config(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"serverName": s.cfg.ServerName,
		"publicUrl":  s.cfg.PublicURL,
	})
}

func (s *Server) root(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"Message": "if you see this you should really watch rush hour",
	})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("writing response", "err", err)
	}
}

// decodeJSON reads a JSON body of at most 1 MiB into dst, writing a 400 if it
// is malformed or has fields dst does not know.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "Hyggr was just updated. Reload the page and try again.")
		return false
	}
	return true
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// clientIP is the address a request came from. Behind Caddy that's
// X-Forwarded-For, which Caddy sets to the client's address, replacing any the
// client sent.
func clientIP(r *http.Request) string {
	if ip := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); net.ParseIP(ip) != nil {
		return ip
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
