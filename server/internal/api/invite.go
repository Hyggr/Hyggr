package api

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/Hyggr/Hyggr/server/internal/store"
)

func (s *Server) registerInviteRoutes() {
	s.mux.HandleFunc("GET /api/invites/{token}", s.lookupInvite)
}

// lookupInvite returns the room an invite link's token leads to. A revoked or
// unknown token is a 404.
func (s *Server) lookupInvite(w http.ResponseWriter, r *http.Request) {
	roomID, err := s.store.LookupInvite(r.Context(), r.PathValue("token"))
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "this invite link isn't valid")
		return
	case err != nil:
		slog.Error("looking up an invite", "err", err)
		writeError(w, http.StatusInternalServerError, "couldn't look up the invite")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"roomId": roomID})
}
