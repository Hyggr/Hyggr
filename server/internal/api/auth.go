package api

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/Hyggr/Hyggr/server/internal/matrix"
)

// caller is the user whose Matrix access token the request carries
// ("Authorization: Bearer ..."). Synapse checks the token, so the Hyggr server
// never keeps one. Without a token it writes a 401 with signIn as the message;
// with one Synapse doesn't know, a 401 too. It returns false if it wrote an
// error.
func (s *Server) caller(w http.ResponseWriter, r *http.Request, signIn string) (string, bool) {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || token == "" {
		writeError(w, http.StatusUnauthorized, signIn)
		return "", false
	}
	userID, err := s.bot.WhoAmI(r.Context(), token)
	switch {
	case matrix.HasCode(err, "M_UNKNOWN_TOKEN"):
		writeError(w, http.StatusUnauthorized, "your sign-in isn't valid any more")
		return "", false
	case err != nil:
		slog.Error("checking an access token", "err", err)
		writeError(w, http.StatusBadGateway, "couldn't reach the homeserver")
		return "", false
	}
	return userID, true
}

// eventLevel is userID's power level in an event's room. A room that isn't an
// event gives a 404, and it returns false if it wrote an error.
func (s *Server) eventLevel(w http.ResponseWriter, r *http.Request, roomID, userID string) (int, bool) {
	// The bot is in every event room, but it can also read rooms that aren't
	// events (world-readable ones), so only a room with event details counts.
	_, err := s.bot.EventDetails(r.Context(), roomID)
	level := 0
	if err == nil {
		level, err = s.bot.PowerLevel(r.Context(), roomID, userID)
	}
	switch {
	case matrix.HasCode(err, "M_FORBIDDEN"), matrix.HasCode(err, "M_NOT_FOUND"):
		writeError(w, http.StatusNotFound, "this event doesn't exist")
		return 0, false
	case err != nil:
		slog.Error("reading an event's power levels", "room_id", roomID, "err", err)
		writeError(w, http.StatusBadGateway, "couldn't reach the homeserver")
		return 0, false
	}
	return level, true
}
