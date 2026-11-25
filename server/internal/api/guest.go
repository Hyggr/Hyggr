package api

import (
	"errors"
	"log/slog"
	"net/http"
	"slices"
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
	s.mux.HandleFunc("GET /api/events/{roomId}/guests", s.listGuests)
	s.mux.HandleFunc("GET /api/invites/{token}/guests", s.inviteGuests)
	s.mux.HandleFunc("POST /api/invites/{token}/guests/join", s.joinAsGuest)
}

// Participant is a name on an event's participant list and its guest account.
// Its login is never in a response here.
type Participant struct {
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
	writeJSON(w, http.StatusCreated, Participant{Name: name, UserID: in.UserID})
}

// ListGuestsResponse is an event's participant list, oldest first.
type ListGuestsResponse struct {
	Guests []Participant `json:"guests"`
}

// listGuests returns the names on an event's participant list. Only people who
// have joined the event's room may see it, so the caller sends their Matrix
// access token ("Authorization: Bearer ...").
func (s *Server) listGuests(w http.ResponseWriter, r *http.Request) {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || token == "" {
		writeError(w, http.StatusUnauthorized, "sign in to see the participants")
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
		writeError(w, http.StatusForbidden, "only people in the event can see its participants")
		return
	}

	guests, err := s.store.RoomGuests(r.Context(), roomID)
	if err != nil {
		slog.Error("listing an event's guests", "room_id", roomID, "err", err)
		writeError(w, http.StatusInternalServerError, "couldn't look up the participants")
		return
	}
	writeJSON(w, http.StatusOK, participants(guests))
}

func participants(guests []store.Guest) ListGuestsResponse {
	res := ListGuestsResponse{Guests: make([]Participant, 0, len(guests))}
	for _, g := range guests {
		res.Guests = append(res.Guests, Participant{Name: g.Name, UserID: g.UserID})
	}
	return res
}

// inviteGuests returns the names on the participant list of the event an
// invite link leads to, so whoever has the link can pick who they are.
func (s *Server) inviteGuests(w http.ResponseWriter, r *http.Request) {
	roomID, ok := s.inviteRoom(w, r)
	if !ok {
		return
	}
	guests, err := s.store.RoomGuests(r.Context(), roomID)
	if err != nil {
		slog.Error("listing an invited event's guests", "room_id", roomID, "err", err)
		writeError(w, http.StatusInternalServerError, "couldn't look up the participants")
		return
	}
	writeJSON(w, http.StatusOK, participants(guests))
}

// GuestLogin is the login for a name on the participant list, and the room the
// guest is now invited to.
type GuestLogin struct {
	RoomID      string `json:"roomId"`
	UserID      string `json:"userId"`
	AccessToken string `json:"accessToken"`
	DeviceID    string `json:"deviceId"`
}

// joinAsGuest hands out the login of the name someone picked from the
// participant list. The invite link is all they need: organisers only share it
// with people they trust. The bot invites the guest to the room first, so the
// web app can join it straight after signing in.
func (s *Server) joinAsGuest(w http.ResponseWriter, r *http.Request) {
	var in struct {
		UserID string `json:"userId"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	roomID, ok := s.inviteRoom(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	guests, err := s.store.RoomGuests(ctx, roomID)
	if err != nil {
		slog.Error("listing an invited event's guests", "room_id", roomID, "err", err)
		writeError(w, http.StatusInternalServerError, "couldn't look up the participants")
		return
	}
	i := slices.IndexFunc(guests, func(g store.Guest) bool { return g.UserID == in.UserID })
	if i < 0 {
		writeError(w, http.StatusNotFound, "that name isn't on the participant list")
		return
	}
	guest := guests[i]

	if err := s.bot.AllowGuests(ctx, roomID); err != nil {
		slog.Error("letting guests join an event", "room_id", roomID, "err", err)
		writeError(w, http.StatusBadGateway, "couldn't reach the homeserver")
		return
	}
	if err := s.bot.Invite(ctx, roomID, guest.UserID); err != nil {
		slog.Error("inviting a guest", "room_id", roomID, "user_id", guest.UserID, "err", err)
		writeError(w, http.StatusBadGateway, "couldn't reach the homeserver")
		return
	}
	writeJSON(w, http.StatusOK, GuestLogin{
		RoomID:      roomID,
		UserID:      guest.UserID,
		AccessToken: guest.AccessToken,
		DeviceID:    guest.DeviceID,
	})
}
