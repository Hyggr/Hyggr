package api

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/Hyggr/Hyggr/server/internal/matrix"
	"github.com/Hyggr/Hyggr/server/internal/store"
)

func (s *Server) registerInviteRoutes() {
	s.mux.HandleFunc("GET /api/invites/{token}", s.lookupInvite)
	s.mux.HandleFunc("GET /api/events/{roomId}/invite", s.roomInvite)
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

// roomInvite returns an event's invite link, from the database. Only people
// who have joined the event's room may see it, so the caller sends their
// Matrix access token ("Authorization: Bearer ..."). An event without an
// active link is a 404.
func (s *Server) roomInvite(w http.ResponseWriter, r *http.Request) {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || token == "" {
		writeError(w, http.StatusUnauthorized, "sign in to see the invite link")
		return
	}
	roomID := r.PathValue("roomId")
	inRoom, err := s.bot.InRoom(r.Context(), token, roomID)
	switch {
	case matrix.HasCode(err, "M_UNKNOWN_TOKEN"):
		writeError(w, http.StatusUnauthorized, "your sign-in isn't valid any more")
		return
	case err != nil:
		slog.Error("checking the caller's rooms", "err", err)
		writeError(w, http.StatusBadGateway, "couldn't reach the homeserver")
		return
	case !inRoom:
		writeError(w, http.StatusForbidden, "only people in the event can see its invite link")
		return
	}

	inviteToken, err := s.store.RoomInvite(r.Context(), roomID)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "this event has no invite link")
		return
	case err != nil:
		slog.Error("looking up an event's invite link", "room_id", roomID, "err", err)
		writeError(w, http.StatusInternalServerError, "couldn't look up the invite link")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"inviteLink": s.inviteLink(inviteToken)})
}

// inviteLink is the link people join an event with, for an invite token.
func (s *Server) inviteLink(token string) string {
	return strings.TrimRight(s.cfg.PublicURL, "/") + "/invitation?token=" + token
}
