package api

import (
	"log/slog"
	"net/http"
	"strings"
	"unicode/utf8"
)

// registerEventRoutes adds the event routes to the server's mux.
//
// An event is a Matrix room. The server only creates it: reading and changing
// the details, chatting and answering go from the web app to Synapse directly.
func (s *Server) registerEventRoutes() {
	s.mux.HandleFunc("POST /api/events", s.createEvent)
}

// createEventResponse is a Matrix login for the organiser plus their new room.
// The web app joins the room with it (the organiser is invited) and talks to
// Synapse from then on.
type createEventResponse struct {
	UserID      string `json:"userId"`
	AccessToken string `json:"accessToken"`
	DeviceID    string `json:"deviceId"`
	RoomID      string `json:"roomId"`
}

// createEvent makes a name-only account for the organiser and a room for the
// event, with the bot as the room's creator.
func (s *Server) createEvent(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Title       string `json:"title"`
		DisplayName string `json:"displayName"`
		// Encrypted turns on end-to-end encryption for the event's messages.
		// It can't be turned off later.
		Encrypted bool `json:"encrypted"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	title, ok := requireText(w, in.Title, "title", 120)
	if !ok {
		return
	}
	name, ok := requireText(w, in.DisplayName, "displayName", 80)
	if !ok {
		return
	}

	organizer, err := s.bot.RegisterGuest(r.Context(), name)
	if err != nil {
		slog.Error("creating the organiser's account", "err", err)
		writeError(w, http.StatusBadGateway, "couldn't create your account on the homeserver")
		return
	}
	roomID, err := s.bot.CreateEventRoom(r.Context(), title, organizer.UserID, in.Encrypted)
	if err != nil {
		slog.Error("creating an event room", "err", err)
		writeError(w, http.StatusBadGateway, "couldn't create the event on the homeserver")
		return
	}

	writeJSON(w, http.StatusCreated, createEventResponse{
		UserID:      organizer.UserID,
		AccessToken: organizer.AccessToken,
		DeviceID:    organizer.DeviceID,
		RoomID:      roomID,
	})
}

// requireText trims s and checks that it is not empty and at most max
// characters long, writing a 400 if it isn't.
func requireText(w http.ResponseWriter, s, field string, max int) (string, bool) {
	s = strings.TrimSpace(s)
	switch {
	case s == "":
		writeError(w, http.StatusBadRequest, field+" is required")
		return "", false
	case utf8.RuneCountInString(s) > max:
		writeError(w, http.StatusBadRequest, field+" is too long")
		return "", false
	}
	return s, true
}
