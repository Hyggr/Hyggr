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
	userID, _, ok := s.callerDevice(w, r, signIn)
	return userID, ok
}

// callerDevice is caller, plus the device the access token is for.
func (s *Server) callerDevice(w http.ResponseWriter, r *http.Request, signIn string) (userID, deviceID string, ok bool) {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || token == "" {
		writeError(w, http.StatusUnauthorized, signIn)
		return "", "", false
	}
	userID, deviceID, err := s.bot.WhoAmI(r.Context(), token)
	switch {
	case matrix.HasCode(err, "M_UNKNOWN_TOKEN"):
		writeError(w, http.StatusUnauthorized, "You've been signed out. Sign in again.")
		return "", "", false
	case err != nil:
		slog.Error("checking an access token", "err", err)
		writeError(w, http.StatusBadGateway, "Something went wrong on our side. Try again in a moment.")
		return "", "", false
	}
	return userID, deviceID, true
}

// eventLevel is userID's power level in an event's room. A room that isn't an
// event gives a 404, and it returns false if it wrote an error.
func (s *Server) eventLevel(w http.ResponseWriter, r *http.Request, roomID, userID string) (int, bool) {
	if !s.requireEvent(w, r, roomID) {
		return 0, false
	}
	level, err := s.bot.PowerLevel(r.Context(), roomID, userID)
	return level, s.eventError(w, roomID, "reading an event's power levels", err)
}

// requireEvent checks that a room is an event, writing a 404 if it isn't (or
// was deleted). It returns false if it wrote an error.
func (s *Server) requireEvent(w http.ResponseWriter, r *http.Request, roomID string) bool {
	// The bot is in every event room, but it can also read rooms that aren't
	// events (world-readable ones), so only a room with event details counts.
	_, err := s.bot.EventDetails(r.Context(), roomID)
	return s.eventError(w, roomID, "reading an event's details", err)
}

// eventError writes the error for a failed read of an event's room, if any,
// and returns whether there was none.
func (s *Server) eventError(w http.ResponseWriter, roomID, doing string, err error) bool {
	switch {
	case matrix.HasCode(err, "M_FORBIDDEN"), matrix.HasCode(err, "M_NOT_FOUND"):
		writeError(w, http.StatusNotFound, "This event doesn't exist.")
		return false
	case err != nil:
		slog.Error(doing, "room_id", roomID, "err", err)
		writeError(w, http.StatusBadGateway, "Something went wrong on our side. Try again in a moment.")
		return false
	}
	return true
}
