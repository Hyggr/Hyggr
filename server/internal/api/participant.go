package api

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"sync"

	"github.com/Hyggr/Hyggr/server/internal/matrix"
	"github.com/Hyggr/Hyggr/server/internal/store"
)

// registerParticipantRoutes adds the routes for managing who takes part.
func (s *Server) registerParticipantRoutes() {
	s.mux.HandleFunc("DELETE /api/events/{roomId}/participants/{userId}", s.removeParticipant)
}

// removeParticipant takes someone out of an event: their name comes off the
// participant list, and the bot removes them from the room. Only organisers
// may, and not the organiser who created the event or anyone at their own
// level or above. They can come back through the invite link.
func (s *Server) removeParticipant(w http.ResponseWriter, r *http.Request) {
	caller, ok := s.caller(w, r, "Sign in to remove participants.")
	if !ok {
		return
	}
	roomID, target := r.PathValue("roomId"), r.PathValue("userId")
	level, ok := s.eventLevel(w, r, roomID, caller)
	if !ok {
		return
	}
	if level < matrix.OrganizerLevel {
		writeError(w, http.StatusForbidden, "Only organisers can remove participants.")
		return
	}
	ctx := r.Context()
	targetLevel, err := s.bot.PowerLevel(ctx, roomID, target)
	if !s.eventError(w, roomID, "reading an event's power levels", err) {
		return
	}
	// The bot, as the room's creator, is above every level but isn't listed in
	// the power levels, so it reads as level 0.
	if target == caller || target == s.bot.UserID || targetLevel >= level {
		writeError(w, http.StatusForbidden, "You can't remove that participant.")
		return
	}
	membership, ok := s.membership(w, r, roomID, target)
	if !ok {
		return
	}

	// Removed from both together, even if the caller goes away.
	ctx = context.WithoutCancel(ctx)
	if err := s.store.DeleteGuest(ctx, roomID, target); err != nil && !errors.Is(err, store.ErrNotFound) {
		slog.Error("taking a name off the list", "room_id", roomID, "user_id", target, "err", err)
		writeError(w, http.StatusInternalServerError, "Couldn't remove the participant. Try again in a moment.")
		return
	}
	if membership == "join" || membership == "invite" {
		if err := s.bot.Kick(ctx, roomID, target); err != nil {
			slog.Error("removing someone from an event", "room_id", roomID, "user_id", target, "err", err)
			writeError(w, http.StatusBadGateway, "Couldn't remove the participant. Try again in a moment.")
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

// admit checks that newcomer may join an event without going over its
// participant limit, and holds the event's join lock until the returned
// unlock is called, so two people joining at once can't both take the last
// place. If they may not, or it can't tell, it writes the error, releases the
// lock and returns ok false. It also writes a 404 for a deleted event.
func (s *Server) admit(w http.ResponseWriter, r *http.Request, roomID, newcomer string) (unlock func(), ok bool) {
	mu, _ := s.joinLocks.LoadOrStore(roomID, &sync.Mutex{})
	lock := mu.(*sync.Mutex)
	lock.Lock()
	full, err := s.isFull(r.Context(), roomID, newcomer)
	switch {
	case err != nil:
		lock.Unlock()
		s.eventError(w, roomID, "counting an event's participants", err)
		return nil, false
	case full:
		lock.Unlock()
		writeError(w, http.StatusConflict, "This event is full.")
		return nil, false
	}
	return lock.Unlock, true
}

// isFull reports whether an event has reached its participant limit, so
// newcomer can't join. Someone already taking part never makes it full; ""
// is nobody yet.
func (s *Server) isFull(ctx context.Context, roomID, newcomer string) (bool, error) {
	state, err := s.bot.AllState(ctx, roomID)
	if err != nil {
		return false, err
	}
	var details matrix.EventDetails
	if !slices.ContainsFunc(state, func(ev matrix.StateEvent) bool {
		return ev.Type == "hyggr.event" && ev.StateKey == "" && json.Unmarshal(ev.Content, &details) == nil
	}) {
		// As for a room the bot can't read: not an event.
		return false, &matrix.Error{Status: http.StatusNotFound, Code: "M_NOT_FOUND"}
	}
	if details.MaxParticipants == nil {
		return false, nil
	}
	taking, err := s.takingPart(ctx, roomID, state)
	if err != nil || taking[newcomer] {
		return false, err
	}
	return len(taking) >= *details.MaxParticipants, nil
}

// takingPart is who counts towards an event's participant limit, from its
// room state: everyone in the room or invited to it, and the names on the
// participant list, apart from those who answered "can't go". The bot doesn't
// take part.
func (s *Server) takingPart(ctx context.Context, roomID string, state []matrix.StateEvent) (map[string]bool, error) {
	guests, err := s.store.RoomGuests(ctx, roomID)
	if err != nil {
		return nil, err
	}
	taking := map[string]bool{}
	for _, g := range guests {
		taking[g.UserID] = true
	}
	var cantGo []string
	for _, ev := range state {
		switch ev.Type {
		case "m.room.member":
			var m struct {
				Membership string `json:"membership"`
			}
			if json.Unmarshal(ev.Content, &m) == nil && (m.Membership == "join" || m.Membership == "invite") {
				taking[ev.StateKey] = true
			}
		case "hyggr.rsvp":
			var a struct {
				Status string `json:"status"`
			}
			if json.Unmarshal(ev.Content, &a) == nil && a.Status == "cant-go" {
				cantGo = append(cantGo, ev.StateKey)
			}
		}
	}
	for _, id := range cantGo {
		delete(taking, id)
	}
	delete(taking, s.bot.UserID)
	return taking, nil
}
