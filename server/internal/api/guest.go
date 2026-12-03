package api

import (
	"context"
	"errors"
	"log/slog"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/Hyggr/Hyggr/server/internal/matrix"
	"github.com/Hyggr/Hyggr/server/internal/store"
)

// registerGuestRoutes adds the routes for an event's participant list.
//
// The server makes an account for each name an organiser puts on the list, or
// that an invitee who isn't on it adds themselves. Whoever picks a name from
// the invite link gets a fresh login for it, on any device: the invite link is
// all they need, as organisers only share it with people they trust.
func (s *Server) registerGuestRoutes() {
	s.mux.HandleFunc("POST /api/events/{roomId}/guests", s.addGuest)
	s.mux.HandleFunc("GET /api/events/{roomId}/guests", s.listGuests)
	s.mux.HandleFunc("GET /api/invites/{token}/guests", s.inviteGuests)
	s.mux.HandleFunc("POST /api/invites/{token}/guests", s.addSelfAsGuest)
	s.mux.HandleFunc("POST /api/invites/{token}/guests/join", s.joinAsGuest)
	s.mux.HandleFunc("POST /api/invites/{token}/guests/claim", s.claimGuest)
}

// Participant is a name on an event's participant list and its account.
type Participant struct {
	Name   string `json:"name"`
	UserID string `json:"userId"`
}

// addGuest puts a name on an event's participant list and makes its account.
// Only organisers may.
func (s *Server) addGuest(w http.ResponseWriter, r *http.Request) {
	organizer, ok := s.caller(w, r, "Sign in to add participants.")
	if !ok {
		return
	}
	var in struct {
		Name string `json:"name"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	name, ok := requireText(w, in.Name, "name", 80)
	if !ok {
		return
	}

	roomID := r.PathValue("roomId")
	level, ok := s.eventLevel(w, r, roomID, organizer)
	if !ok {
		return
	}
	if level < matrix.OrganizerLevel {
		writeError(w, http.StatusForbidden, "Only organisers can add participants.")
		return
	}

	guest, ok := s.newGuest(w, r, roomID, name)
	if !ok {
		return
	}
	writeJSON(w, http.StatusCreated, Participant{Name: guest.Name, UserID: guest.UserID})
}

// newGuest puts a name on an event's participant list and makes its account,
// unless the name is on the list already, in any case. If it can't, it writes
// the error and returns false.
func (s *Server) newGuest(w http.ResponseWriter, r *http.Request, roomID, name string) (store.Guest, bool) {
	ctx := r.Context()
	// Checked before making the account, so a taken name doesn't leave one behind.
	guests, err := s.store.RoomGuests(ctx, roomID)
	if err != nil {
		slog.Error("listing an event's guests", "room_id", roomID, "err", err)
		writeError(w, http.StatusInternalServerError, "Couldn't add the participant. Try again in a moment.")
		return store.Guest{}, false
	}
	if slices.ContainsFunc(guests, func(g store.Guest) bool { return strings.EqualFold(g.Name, name) }) {
		writeError(w, http.StatusConflict, name+" is already on the participant list.")
		return store.Guest{}, false
	}
	// Someone who claimed a name is off the list, but goes by it in the room.
	members, err := s.bot.MemberNames(ctx, roomID)
	if err != nil {
		slog.Error("listing an event's members", "room_id", roomID, "err", err)
		writeError(w, http.StatusBadGateway, "Something went wrong on our side. Try again in a moment.")
		return store.Guest{}, false
	}
	if slices.ContainsFunc(members, func(m string) bool { return strings.EqualFold(m, name) }) {
		writeError(w, http.StatusConflict, name+" is already in the event.")
		return store.Guest{}, false
	}

	userID, err := s.bot.RegisterGuest(ctx, name)
	if err != nil {
		slog.Error("creating a guest's account", "room_id", roomID, "err", err)
		writeError(w, http.StatusBadGateway, "Couldn't add the participant. Try again in a moment.")
		return store.Guest{}, false
	}
	guest := store.Guest{RoomID: roomID, Name: name, UserID: userID}
	err = s.store.SaveGuest(ctx, guest)
	switch {
	case errors.Is(err, store.ErrExists):
		// Added at the same moment by someone else.
		slog.Warn("a guest's name was taken while making its account, which is left unused", "room_id", roomID, "user_id", userID)
		writeError(w, http.StatusConflict, name+" is already on the participant list.")
		return store.Guest{}, false
	case err != nil:
		slog.Error("saving a guest", "room_id", roomID, "user_id", userID, "err", err)
		writeError(w, http.StatusInternalServerError, "Couldn't add the participant. Try again in a moment.")
		return store.Guest{}, false
	}
	return guest, true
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
		writeError(w, http.StatusUnauthorized, "Sign in to see the participants.")
		return
	}
	roomID := r.PathValue("roomId")
	inRoom, err := s.bot.InRoom(r.Context(), token, roomID)
	switch {
	case matrix.HasCode(err, "M_UNKNOWN_TOKEN"):
		writeError(w, http.StatusUnauthorized, "You've been signed out. Sign in again.")
		return
	case err != nil:
		slog.Error("checking the caller's rooms", "err", err)
		writeError(w, http.StatusBadGateway, "Something went wrong on our side. Try again in a moment.")
		return
	case !inRoom:
		writeError(w, http.StatusForbidden, "Only people in the event can see who's taking part.")
		return
	}

	guests, err := s.store.RoomGuests(r.Context(), roomID)
	if err != nil {
		slog.Error("listing an event's guests", "room_id", roomID, "err", err)
		writeError(w, http.StatusInternalServerError, "Couldn't load the participants. Try again in a moment.")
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
		writeError(w, http.StatusInternalServerError, "Couldn't load the participants. Try again in a moment.")
		return
	}
	writeJSON(w, http.StatusOK, participants(guests))
}

// GuestLogin is a new login for a name on the participant list, and the room
// the guest is now invited to.
type GuestLogin struct {
	RoomID      string `json:"roomId"`
	UserID      string `json:"userId"`
	AccessToken string `json:"accessToken"`
	DeviceID    string `json:"deviceId"`
}

// joinAsGuest logs in to the account of the name someone picked from the
// participant list, on a new device, and hands out that login. The bot invites
// the guest to the room first, so the web app can join it straight after.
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
	// A deleted event's link can outlive it.
	if !s.requireEvent(w, r, roomID) {
		return
	}
	guest, ok := s.listedGuest(w, r, roomID, in.UserID)
	if !ok {
		return
	}
	s.signInGuest(w, r, guest)
}

// listedGuest returns the name on a room's participant list whose account is
// userID. If it can't, it writes the error and returns false: a name not on
// the list is a 404.
func (s *Server) listedGuest(w http.ResponseWriter, r *http.Request, roomID, userID string) (store.Guest, bool) {
	guests, err := s.store.RoomGuests(r.Context(), roomID)
	if err != nil {
		slog.Error("listing an invited event's guests", "room_id", roomID, "err", err)
		writeError(w, http.StatusInternalServerError, "Couldn't load the participants. Try again in a moment.")
		return store.Guest{}, false
	}
	i := slices.IndexFunc(guests, func(g store.Guest) bool { return g.UserID == userID })
	if i < 0 {
		writeError(w, http.StatusNotFound, "That name isn't on the participant list.")
		return store.Guest{}, false
	}
	return guests[i], true
}

// membership is userID's membership of a room, or "" if they never had one.
// If it can't be read, it writes the error and returns false.
func (s *Server) membership(w http.ResponseWriter, r *http.Request, roomID, userID string) (string, bool) {
	m, err := s.bot.Membership(r.Context(), roomID, userID)
	if err != nil {
		slog.Error("reading a membership", "room_id", roomID, "user_id", userID, "err", err)
		writeError(w, http.StatusBadGateway, "Something went wrong on our side. Try again in a moment.")
		return "", false
	}
	return m, true
}

// addSelfAsGuest is for an invitee who isn't on the participant list: it puts
// the name they typed on it, as an organiser would, and signs them in as that
// name, like joinAsGuest.
func (s *Server) addSelfAsGuest(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	name, ok := requireText(w, in.Name, "name", 80)
	if !ok {
		return
	}
	roomID, ok := s.inviteRoom(w, r)
	if !ok {
		return
	}
	// A deleted event's link can outlive it, so check the event is still there
	// (admit does) before making an account for it. On the participant list,
	// the new name counts towards the limit.
	unlock, ok := s.admit(w, r, roomID, "")
	if !ok {
		return
	}
	guest, ok := s.newGuest(w, r, roomID, name)
	unlock()
	if !ok {
		return
	}
	s.signInGuest(w, r, guest)
}

// signInGuest invites a guest to their event's room and hands out a new login
// for them on a new device, so the web app can join the room straight after.
func (s *Server) signInGuest(w http.ResponseWriter, r *http.Request, guest store.Guest) {
	ctx := r.Context()
	roomID := guest.RoomID
	if err := s.bot.Invite(ctx, roomID, guest.UserID); err != nil {
		slog.Error("inviting a guest", "room_id", roomID, "user_id", guest.UserID, "err", err)
		writeError(w, http.StatusBadGateway, "Something went wrong on our side. Try again in a moment.")
		return
	}
	login, err := s.bot.LoginGuest(ctx, guest.UserID, clientIP(r))
	var mxErr *matrix.Error
	if errors.As(err, &mxErr) && mxErr.Code == "M_LIMIT_EXCEEDED" {
		slog.Warn("Synapse is limiting guest logins", "room_id", roomID, "user_id", guest.UserID, "retry_in", mxErr.RetryAfter)
		if mxErr.RetryAfter > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(mxErr.RetryAfter.Seconds()))))
		}
		writeError(w, http.StatusTooManyRequests, "Too many sign-ins. Try again in a few minutes.")
		return
	}
	if err != nil {
		slog.Error("logging in as a guest", "room_id", roomID, "user_id", guest.UserID, "err", err)
		writeError(w, http.StatusBadGateway, "Couldn't sign you in. Try again in a moment.")
		return
	}
	writeJSON(w, http.StatusOK, GuestLogin{
		RoomID:      roomID,
		UserID:      login.UserID,
		AccessToken: login.AccessToken,
		DeviceID:    login.DeviceID,
	})
}

// claimGuest lets someone signed in with their own account claim a name on the
// participant list of the event an invite link leads to: the name comes off
// the list, and they join with their account, which then goes by that name in
// the event (their client sets it). The response has the room and the name. The
// caller sends their Matrix access token ("Authorization: Bearer ...").
func (s *Server) claimGuest(w http.ResponseWriter, r *http.Request) {
	var in struct {
		UserID string `json:"userId"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	userID, roomID, ok := s.linkCaller(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	isGuest, err := s.store.IsGuest(ctx, userID)
	if err != nil {
		slog.Error("checking whether someone claiming a name is a guest", "room_id", roomID, "err", err)
		writeError(w, http.StatusInternalServerError, "Couldn't check your account. Try again in a moment.")
		return
	}
	if isGuest {
		writeError(w, http.StatusForbidden, "Only accounts with a password can claim a name.")
		return
	}
	guest, ok := s.listedGuest(w, r, roomID, in.UserID)
	if !ok {
		return
	}
	// Someone has signed in as the name already, so it's taken: claiming it
	// would show it twice, and stop them signing in as it again.
	used, ok := s.membership(w, r, roomID, guest.UserID)
	if !ok {
		return
	}
	if used != "" {
		writeError(w, http.StatusConflict, "Someone has already joined with that name.")
		return
	}
	// The app sends people in the event straight to it; this stops a direct
	// request taking more names off the list.
	mine, ok := s.membership(w, r, roomID, userID)
	if !ok {
		return
	}
	if mine == "join" {
		writeError(w, http.StatusConflict, "You're already in this event.")
		return
	}
	// Taking the name off first means only one person can claim it.
	err = s.store.DeleteGuest(ctx, roomID, guest.UserID)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusConflict, "Someone has already taken that name.")
		return
	case err != nil:
		slog.Error("taking a claimed name off the list", "room_id", roomID, "guest", guest.UserID, "err", err)
		writeError(w, http.StatusInternalServerError, "Couldn't save your name. Try again in a moment.")
		return
	}
	if !s.inviteCaller(w, r, roomID, userID) {
		// They can't join, so the name goes back on the list, even if the
		// request was cancelled.
		if err := s.store.SaveGuest(context.WithoutCancel(ctx), guest); err != nil {
			slog.Error("putting a name back on the list", "room_id", roomID, "guest", guest.UserID, "err", err)
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"roomId": roomID, "name": guest.Name})
}
