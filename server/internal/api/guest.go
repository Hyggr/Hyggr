package api

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/Hyggr/Hyggr/server/internal/matrix"
	"github.com/Hyggr/Hyggr/server/internal/store"
)

// registerGuestRoutes adds the routes for an event's participant list.
//
// The organiser's web app makes a Matrix guest account for each name on the
// list; the server only keeps the logins, so whoever picks a name from the
// invite link can sign in as it on any device.
func (s *Server) registerGuestRoutes() {
	s.mux.HandleFunc("POST /api/events/{roomId}/guests", s.saveGuest)
}

// SaveGuestResponse is the participant that was added to the list.
type SaveGuestResponse struct {
	Name   string `json:"name"`
	UserID string `json:"userId"`
}

// saveGuest stores a guest account's login for a name on an event's
// participant list. Only organisers may, so the caller sends their Matrix
// access token ("Authorization: Bearer ..."). The guest's access token is
// checked with Synapse, so only a working login for userId is stored.
func (s *Server) saveGuest(w http.ResponseWriter, r *http.Request) {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || token == "" {
		writeError(w, http.StatusUnauthorized, "sign in to add participants")
		return
	}
	var in struct {
		Name        string `json:"name"`
		UserID      string `json:"userId"`
		AccessToken string `json:"accessToken"`
		DeviceID    string `json:"deviceId"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	name, ok := requireText(w, in.Name, "name", 80)
	if !ok {
		return
	}
	for field, value := range map[string]string{"userId": in.UserID, "accessToken": in.AccessToken, "deviceId": in.DeviceID} {
		if strings.TrimSpace(value) == "" {
			writeError(w, http.StatusBadRequest, field+" is required")
			return
		}
	}

	organizer, err := s.bot.WhoAmI(r.Context(), token)
	switch {
	case matrix.HasCode(err, "M_UNKNOWN_TOKEN"):
		writeError(w, http.StatusUnauthorized, "your sign-in isn't valid any more")
		return
	case err != nil:
		slog.Error("checking the organiser's access token", "err", err)
		writeError(w, http.StatusBadGateway, "couldn't reach the homeserver")
		return
	}

	roomID := r.PathValue("roomId")
	level, err := s.bot.PowerLevel(r.Context(), roomID, organizer)
	switch {
	// The bot is in every event room, so a room it can't read isn't an event.
	case matrix.HasCode(err, "M_FORBIDDEN"), matrix.HasCode(err, "M_NOT_FOUND"):
		writeError(w, http.StatusNotFound, "this event doesn't exist")
		return
	case err != nil:
		slog.Error("reading an event's power levels", "room_id", roomID, "err", err)
		writeError(w, http.StatusBadGateway, "couldn't reach the homeserver")
		return
	case level < matrix.OrganizerLevel:
		writeError(w, http.StatusForbidden, "only organisers can add participants")
		return
	}

	// Only keep a login that works, and is for the account it says it is.
	guestID, err := s.bot.WhoAmI(r.Context(), in.AccessToken)
	switch {
	case matrix.HasCode(err, "M_UNKNOWN_TOKEN") || (err == nil && guestID != in.UserID):
		writeError(w, http.StatusBadRequest, "the guest account's login isn't valid")
		return
	case err != nil:
		slog.Error("checking a guest's access token", "err", err)
		writeError(w, http.StatusBadGateway, "couldn't reach the homeserver")
		return
	}

	err = s.store.SaveGuest(r.Context(), store.Guest{
		RoomID:      roomID,
		Name:        name,
		UserID:      in.UserID,
		AccessToken: in.AccessToken,
		DeviceID:    in.DeviceID,
	})
	switch {
	case errors.Is(err, store.ErrExists):
		writeError(w, http.StatusConflict, name+" is already on the participant list")
		return
	case err != nil:
		slog.Error("saving a guest", "room_id", roomID, "err", err)
		writeError(w, http.StatusInternalServerError, "couldn't save the participant")
		return
	}
	writeJSON(w, http.StatusCreated, SaveGuestResponse{Name: name, UserID: in.UserID})
}
