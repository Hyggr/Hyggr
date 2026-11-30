package api

import (
	"context"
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
// An event is a Matrix room. The server only creates and deletes it: reading
// and changing the details, chatting and answering go from the web app to
// Synapse directly.
func (s *Server) registerEventRoutes() {
	s.mux.HandleFunc("POST /api/events", s.createEvent)
	s.mux.HandleFunc("DELETE /api/events/{roomId}", s.deleteEvent)
}

// deleteEvent deletes an event's room for everyone in it, and revokes its
// invite links. Only the organiser who created the event may, so the caller
// sends their Matrix access token ("Authorization: Bearer ..."). Deleting a
// room takes the Synapse admin API, which only the bot may use.
func (s *Server) deleteEvent(w http.ResponseWriter, r *http.Request) {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || token == "" {
		writeError(w, http.StatusUnauthorized, "sign in to delete an event")
		return
	}
	ctx := r.Context()
	caller, err := s.bot.WhoAmI(ctx, token)
	switch {
	case matrix.HasCode(err, "M_UNKNOWN_TOKEN"):
		writeError(w, http.StatusUnauthorized, "your sign-in isn't valid any more")
		return
	case err != nil:
		slog.Error("checking the caller's access token", "err", err)
		writeError(w, http.StatusBadGateway, "couldn't reach the homeserver")
		return
	}

	roomID := r.PathValue("roomId")
	// The bot can read some rooms that aren't events (world-readable ones), and
	// the admin API deletes any room, so only a room with event details counts.
	level := 0
	_, err = s.bot.EventDetails(ctx, roomID)
	if err == nil {
		level, err = s.bot.PowerLevel(ctx, roomID, caller)
	}
	switch {
	// The bot is in every event room, so a room it can't read isn't an event.
	case matrix.HasCode(err, "M_FORBIDDEN"), matrix.HasCode(err, "M_NOT_FOUND"):
		writeError(w, http.StatusNotFound, "this event doesn't exist")
		return
	case err != nil:
		slog.Error("reading an event to delete", "room_id", roomID, "err", err)
		writeError(w, http.StatusBadGateway, "couldn't reach the homeserver")
		return
	case level < matrix.CreatorLevel:
		writeError(w, http.StatusForbidden, "only the event's organiser can delete it")
		return
	}

	// Once Synapse starts deleting it finishes, even if the caller goes away,
	// so the invite links are revoked regardless: a retry would find no room.
	ctx = context.WithoutCancel(ctx)
	if err := s.bot.DeleteRoom(ctx, roomID); err != nil {
		slog.Error("deleting an event room", "room_id", roomID, "err", err)
		writeError(w, http.StatusBadGateway, "couldn't delete the event on the homeserver")
		return
	}
	// The room is gone either way, so a failure here isn't the caller's
	// problem.
	if err := s.store.RevokeInvites(ctx, roomID); err != nil {
		slog.Error("revoking a deleted event's invite links", "room_id", roomID, "err", err)
	}
	w.WriteHeader(http.StatusNoContent)
}

// CreateEventResponse is the new room and its organiser, and the event's invite
// link. The web app joins the room (the organiser is invited) and talks to
// Synapse from then on.
type CreateEventResponse struct {
	UserID     string `json:"userId"`
	RoomID     string `json:"roomId"`
	InviteLink string `json:"inviteLink,omitempty"`
}

// createEvent creates a room for the event, with the bot as the room's
// creator and the organiser invited.
//
// Only people with an account (with a password) may organise events, so the
// caller sends their Matrix access token ("Authorization: Bearer ..."). Guests
// on a participant list have no password: Synapse knows them, but they can't
// organise.
func (s *Server) createEvent(w http.ResponseWriter, r *http.Request) {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || token == "" {
		writeError(w, http.StatusUnauthorized, "sign in to create an event")
		return
	}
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
	isGuest, err := s.store.IsGuest(r.Context(), organizer)
	switch {
	case err != nil:
		slog.Error("checking whether the organiser is a guest", "err", err)
		writeError(w, http.StatusInternalServerError, "couldn't check your account")
		return
	case isGuest:
		writeError(w, http.StatusForbidden, "only accounts with a password can create events")
		return
	}
	res := CreateEventResponse{UserID: organizer}

	roomID, err := s.bot.CreateEventRoom(r.Context(), in.Event, organizer, in.Encrypted)
	if err != nil {
		slog.Error("creating an event room", "err", err)
		writeError(w, http.StatusBadGateway, "couldn't create the event on the homeserver")
		return
	}
	res.RoomID = roomID

	// The invite link lives only in the server's database: its token leads to
	// the room.
	inviteToken := rand.Text()
	if err := s.store.CreateInvite(r.Context(), roomID, inviteToken); err != nil {
		// The event exists anyway, so still answer, just without a link.
		slog.Error("saving an event's invite link", "room_id", roomID, "err", err)
	} else {
		res.InviteLink = s.inviteLink(inviteToken)
	}
	writeJSON(w, http.StatusCreated, res)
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
