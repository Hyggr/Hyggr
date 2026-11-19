package api

import (
	"crypto/rand"
	"log/slog"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/Hyggr/Hyggr/server/internal/config"
	"github.com/Hyggr/Hyggr/server/internal/matrix"
)

// registerEventRoutes adds the event routes to the server's mux.
//
// An event is a Matrix room. The server only creates it: reading and changing
// the details, chatting and answering go from the web app to Synapse directly.
func (s *Server) registerEventRoutes() {
	s.mux.HandleFunc("POST /api/events", s.createEvent)
}

// CreateEventResponse is the new room and its organiser, plus a Matrix login
// when the server made the organiser an account, and the event's invite link. The web app joins the room (the
// organiser is invited) and talks to Synapse from then on.
type CreateEventResponse struct {
	UserID      string `json:"userId"`
	AccessToken string `json:"accessToken,omitempty"`
	DeviceID    string `json:"deviceId,omitempty"`
	RoomID      string `json:"roomId"`
	// InviteLink is left out if the link couldn't be saved. The event exists
	// anyway, so the request still succeeds.
	InviteLink string `json:"inviteLink,omitempty"`
}

// createEvent creates a room for the event, with the bot as the room's
// creator and the organiser invited.
//
// Someone signed in to Matrix sends their access token
// ("Authorization: Bearer ...") and organises the event as themselves.
// Without one, the server makes a name-only account from displayName.
func (s *Server) createEvent(w http.ResponseWriter, r *http.Request) {
	var in struct {
		config.Event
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
	in.Title = title
	// The description is optional, so it can be empty.
	in.Description = strings.TrimSpace(in.Description)
	if utf8.RuneCountInString(in.Description) > 2000 {
		writeError(w, http.StatusBadRequest, "description must be at most 2000 characters")
		return
	}

	var res CreateEventResponse
	if token, signedIn := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); signedIn {
		userID, err := s.bot.WhoAmI(r.Context(), token)
		switch {
		case matrix.HasCode(err, "M_UNKNOWN_TOKEN"):
			writeError(w, http.StatusUnauthorized, "your sign-in isn't valid any more")
			return
		case err != nil:
			slog.Error("checking the organiser's access token", "err", err)
			writeError(w, http.StatusBadGateway, "couldn't reach the homeserver")
			return
		}
		res.UserID = userID
	} else {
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
		res.UserID, res.AccessToken, res.DeviceID = organizer.UserID, organizer.AccessToken, organizer.DeviceID
	}

	roomID, err := s.bot.CreateEventRoom(r.Context(), in.Event, res.UserID, in.Encrypted)
	if err != nil {
		slog.Error("creating an event room", "err", err)
		writeError(w, http.StatusBadGateway, "couldn't create the event on the homeserver")
		return
	}
	res.RoomID = roomID

	if link, err := s.createInviteLink(r, roomID); err != nil {
		slog.Error("creating an event's invite link", "room_id", roomID, "err", err)
	} else {
		res.InviteLink = link
	}
	writeJSON(w, http.StatusCreated, res)
}

// createInviteLink saves a new random invite token for the room and returns
// the web app's link for it.
func (s *Server) createInviteLink(r *http.Request, roomID string) (string, error) {
	token := rand.Text()
	if err := s.store.CreateInvite(r.Context(), roomID, token); err != nil {
		return "", err
	}
	return strings.TrimRight(s.cfg.PublicURL, "/") + "/invitation?token=" + token, nil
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
