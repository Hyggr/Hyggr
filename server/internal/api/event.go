package api

import (
	"context"
	"crypto/rand"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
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
// invite links. Only the organiser who created the event may. Deleting a room
// takes the Synapse admin API, which only the bot may use.
func (s *Server) deleteEvent(w http.ResponseWriter, r *http.Request) {
	caller, ok := s.caller(w, r, "Sign in to delete an event.")
	if !ok {
		return
	}
	roomID := r.PathValue("roomId")
	level, ok := s.eventLevel(w, r, roomID, caller)
	if !ok {
		return
	}
	if level < matrix.CreatorLevel {
		writeError(w, http.StatusForbidden, "Only the event's organiser can delete it.")
		return
	}

	// Once Synapse starts deleting it finishes, even if the caller goes away,
	// so the invite links are revoked regardless: a retry would find no room.
	ctx := context.WithoutCancel(r.Context())
	if err := s.bot.DeleteRoom(ctx, roomID); err != nil {
		slog.Error("deleting an event room", "room_id", roomID, "err", err)
		writeError(w, http.StatusBadGateway, "Couldn't delete the event. Try again in a moment.")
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
// Only people with an account (with a password) may organise events. Guests on
// a participant list have no password: Synapse knows them, but they can't
// organise.
func (s *Server) createEvent(w http.ResponseWriter, r *http.Request) {
	organizer, ok := s.caller(w, r, "Sign in to create an event.")
	if !ok {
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
		writeError(w, http.StatusBadRequest, "The description can be at most 2000 characters.")
		return
	}
	if in.Date != nil {
		if _, err := time.Parse(time.RFC3339, *in.Date); err != nil {
			writeError(w, http.StatusBadRequest, "That date or time doesn't look right.")
			return
		}
	}
	if in.Location != nil {
		location := strings.TrimSpace(*in.Location)
		switch {
		case utf8.RuneCountInString(location) > 200:
			writeError(w, http.StatusBadRequest, "The place can be at most 200 characters.")
			return
		case location == "":
			in.Location = nil
		default:
			in.Location = &location
		}
	}

	isGuest, err := s.store.IsGuest(r.Context(), organizer)
	switch {
	case err != nil:
		slog.Error("checking whether the organiser is a guest", "err", err)
		writeError(w, http.StatusInternalServerError, "Couldn't check your account. Try again in a moment.")
		return
	case isGuest:
		writeError(w, http.StatusForbidden, "Only accounts with a password can create events.")
		return
	}
	res := CreateEventResponse{UserID: organizer}

	roomID, err := s.bot.CreateEventRoom(r.Context(), in.Event, organizer, in.Encrypted)
	if err != nil {
		slog.Error("creating an event room", "err", err)
		writeError(w, http.StatusBadGateway, "Couldn't create the event. Try again in a moment.")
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
		writeError(w, http.StatusBadRequest, "Enter a "+field+".")
		return "", false
	case utf8.RuneCountInString(s) > max:
		writeError(w, http.StatusBadRequest, fmt.Sprintf("The %s can be at most %d characters.", field, max))
		return "", false
	}
	return s, true
}
