// Package api is the Hyggr HTTP API that the web app calls under /api.
package api

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/Hyggr/Hyggr/server/internal/config"
	"github.com/Hyggr/Hyggr/server/internal/matrix"
	"github.com/Hyggr/Hyggr/server/internal/store"
)

type Server struct {
	cfg   config.Config
	mux   *http.ServeMux
	store *store.Store
	bot   *matrix.Bot
}

// New returns the API with all routes registered. bot is the logged-in bot
// that creates event rooms.
func New(cfg config.Config, db *store.Store, bot *matrix.Bot) *Server {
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
