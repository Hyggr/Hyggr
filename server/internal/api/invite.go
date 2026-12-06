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

func (s *Server) registerInviteRoutes() {
	s.mux.HandleFunc("GET /api/invites/{token}", s.lookupInvite)
	s.mux.HandleFunc("GET /api/invites/{token}/picture", s.invitePicture)
	s.mux.HandleFunc("POST /api/invites/{token}/join", s.joinInvite)
	s.mux.HandleFunc("POST /api/invites/{token}/join/openid", s.joinWithOpenID)
	s.mux.HandleFunc("GET /api/events/{roomId}/invite", s.roomInvite)
}

// InviteResponse is what an invite link's token leads to: the event's room and
// what the invitation page shows. The bot reads it from the room, because the
// person with the link usually isn't in it (or signed in) yet.
type InviteResponse struct {
	RoomID  string              `json:"roomId"`
	Details matrix.EventDetails `json:"details"`
	// OrganizerName is the organiser's name in the event, or "" if unknown.
	OrganizerName string `json:"organizerName"`
	// HasPicture says whether GET /api/invites/{token}/picture has a picture.
	HasPicture bool `json:"hasPicture"`
	// Full says the event has reached its participant limit, so nobody new
	// can join.
	Full bool `json:"full"`
}

// inviteRoom returns the room an invite link's token leads to. If it can't, it
// writes the error response and returns false: a revoked or unknown token is a
// 404.
func (s *Server) inviteRoom(w http.ResponseWriter, r *http.Request) (string, bool) {
	roomID, err := s.store.LookupInvite(r.Context(), r.PathValue("token"))
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "This invite link doesn't work.")
		return "", false
	case err != nil:
		slog.Error("looking up an invite", "err", err)
		writeError(w, http.StatusInternalServerError, "Couldn't load the invite. Try again in a moment.")
		return "", false
	}
	return roomID, true
}

// lookupInvite returns the event an invite link leads to, with its details.
func (s *Server) lookupInvite(w http.ResponseWriter, r *http.Request) {
	roomID, ok := s.inviteRoom(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	details, err := s.bot.EventDetails(ctx, roomID)
	if err != nil {
		slog.Error("reading an invited event's details", "room_id", roomID, "err", err)
		writeError(w, http.StatusBadGateway, "Couldn't load the event. Try again in a moment.")
		return
	}
	picture, err := s.bot.RoomPicture(ctx, roomID)
	if err != nil {
		// The page can do without the picture.
		slog.Warn("reading an invited event's picture", "room_id", roomID, "err", err)
	}
	name, err := s.bot.MemberName(ctx, roomID, details.Organizer)
	if err != nil && !matrix.HasCode(err, "M_NOT_FOUND") {
		slog.Warn("reading an invited event's organiser", "room_id", roomID, "err", err)
	}
	full := false
	if details.MaxParticipants != nil {
		full, err = s.isFull(ctx, roomID, "")
		if err != nil {
			// Joining checks it again.
			slog.Warn("counting an invited event's participants", "room_id", roomID, "err", err)
		}
	}
	writeJSON(w, http.StatusOK, InviteResponse{
		RoomID:        roomID,
		Details:       details,
		OrganizerName: name,
		HasPicture:    picture != "",
		Full:          full,
	})
}

// invitePicture serves the picture of the event an invite link leads to, so
// the invitation page can show it before the person has signed in.
func (s *Server) invitePicture(w http.ResponseWriter, r *http.Request) {
	roomID, ok := s.inviteRoom(w, r)
	if !ok {
		return
	}
	mxc, err := s.bot.RoomPicture(r.Context(), roomID)
	if err != nil {
		slog.Error("reading an invited event's picture", "room_id", roomID, "err", err)
		writeError(w, http.StatusBadGateway, "Couldn't load the picture. Try again in a moment.")
		return
	}
	if mxc == "" {
		writeError(w, http.StatusNotFound, "This event has no picture.")
		return
	}
	img, contentType, err := s.bot.DownloadPicture(r.Context(), mxc, 800, 600)
	if err != nil {
		slog.Error("downloading an invited event's picture", "room_id", roomID, "err", err)
		writeError(w, http.StatusBadGateway, "Couldn't load the picture. Try again in a moment.")
		return
	}
	// Only ever serve an image from our own origin, whatever was uploaded.
	if !strings.HasPrefix(contentType, "image/") {
		writeError(w, http.StatusNotFound, "This event has no picture.")
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, max-age=300")
	w.Write(img)
}

// joinInvite lets the caller join the event an invite link leads to with the
// account they're signed in with: the bot invites them to its room, and their
// client then joins it. The caller sends their Matrix access token
// ("Authorization: Bearer ...").
func (s *Server) joinInvite(w http.ResponseWriter, r *http.Request) {
	userID, roomID, ok := s.linkCaller(w, r)
	if !ok {
		return
	}
	if s.admitAccount(w, r, roomID, userID) {
		writeJSON(w, http.StatusOK, map[string]string{"roomId": roomID})
	}
}

// JoinOpenIDResponse is the event someone with an account on another
// homeserver was invited to.
type JoinOpenIDResponse struct {
	RoomID string `json:"roomId"`
	// ServerName is ours, for their homeserver to join the room through.
	ServerName string `json:"serverName"`
}

// joinWithOpenID lets someone with an account on any homeserver join the event
// an invite link leads to. Instead of an access token, which would give us
// their whole account, they send an OpenID token from their homeserver, which
// only says who they are: the bot invites that account, and their homeserver
// joins the room over federation.
func (s *Server) joinWithOpenID(w http.ResponseWriter, r *http.Request) {
	var in struct {
		OpenIDToken string `json:"openIdToken"`
		ServerName  string `json:"serverName"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	if in.OpenIDToken == "" || in.ServerName == "" {
		writeError(w, http.StatusBadRequest, "openIdToken and serverName are required.")
		return
	}
	roomID, ok := s.inviteRoom(w, r)
	if !ok || !s.requireEvent(w, r, roomID) {
		return
	}
	userID, err := s.bot.VerifyOpenID(r.Context(), in.ServerName, in.OpenIDToken)
	var mxErr *matrix.Error
	switch {
	case errors.Is(err, matrix.ErrBadServerName):
		writeError(w, http.StatusBadRequest, "That isn't a Matrix server name.")
		return
	case errors.As(err, &mxErr) && mxErr.Status == http.StatusUnauthorized:
		writeError(w, http.StatusUnauthorized, "Your Matrix server didn't confirm who you are. Try again.")
		return
	case err != nil:
		slog.Warn("checking an OpenID token", "server_name", in.ServerName, "err", err)
		writeError(w, http.StatusBadGateway, "Couldn't reach your Matrix server to confirm who you are.")
		return
	}
	if s.admitAccount(w, r, roomID, userID) {
		writeJSON(w, http.StatusOK, JoinOpenIDResponse{RoomID: roomID, ServerName: s.cfg.ServerName})
	}
}

// admitAccount has the bot invite userID's own account to an event, if it may
// join it and there's room. If not, it writes the error and returns false.
func (s *Server) admitAccount(w http.ResponseWriter, r *http.Request, roomID, userID string) bool {
	// A guest's account belongs to a name on one event's participant list, and
	// anyone with that event's link can sign in as it, so it mustn't be let
	// into other events.
	allowed, err := s.mayJoinWithAccount(r, roomID, userID)
	if err != nil {
		slog.Error("checking whether someone joining is a guest", "room_id", roomID, "err", err)
		writeError(w, http.StatusInternalServerError, "Couldn't check your account. Try again in a moment.")
		return false
	}
	if !allowed {
		writeError(w, http.StatusForbidden, "Pick your name from the participant list instead.")
		return false
	}
	unlock, ok := s.admit(w, r, roomID, userID)
	if !ok {
		return false
	}
	defer unlock()
	return s.inviteCaller(w, r, roomID, userID)
}

// linkCaller returns who is calling (from their Matrix access token) and the
// event their invite link leads to. If it can't, it writes the error and
// returns false.
func (s *Server) linkCaller(w http.ResponseWriter, r *http.Request) (userID, roomID string, ok bool) {
	userID, ok = s.caller(w, r, "Sign in to join with your account.")
	if !ok {
		return "", "", false
	}
	roomID, ok = s.inviteRoom(w, r)
	if !ok {
		return "", "", false
	}
	// A deleted event's link can outlive it.
	if !s.requireEvent(w, r, roomID) {
		return "", "", false
	}
	return userID, roomID, true
}

// inviteCaller has the bot invite userID to an event's room, so their client
// can join it. If it can't, it writes the error and returns false.
func (s *Server) inviteCaller(w http.ResponseWriter, r *http.Request, roomID, userID string) bool {
	err := s.bot.Invite(r.Context(), roomID, userID)
	if matrix.HasCode(err, "M_FORBIDDEN") {
		// E.g. they were banned from the event.
		writeError(w, http.StatusForbidden, "You can't join this event.")
		return false
	}
	if err != nil {
		slog.Error("inviting someone with an invite link", "room_id", roomID, "user_id", userID, "err", err)
		writeError(w, http.StatusBadGateway, msgServerProblem)
		return false
	}
	return true
}

// mayJoinWithAccount reports whether userID may join an event with its own
// account: any account with a password, but a guest only into its own event.
func (s *Server) mayJoinWithAccount(r *http.Request, roomID, userID string) (bool, error) {
	isGuest, err := s.store.IsGuest(r.Context(), userID)
	if err != nil {
		return false, err
	}
	if !isGuest {
		return true, nil
	}
	guests, err := s.store.RoomGuests(r.Context(), roomID)
	if err != nil {
		return false, err
	}
	return slices.ContainsFunc(guests, func(g store.Guest) bool { return g.UserID == userID }), nil
}

// roomInvite returns an event's invite link, from the database. Only people
// who have joined the event's room may see it, so the caller sends their
// Matrix access token ("Authorization: Bearer ..."). An event without an
// active link is a 404.
func (s *Server) roomInvite(w http.ResponseWriter, r *http.Request) {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || token == "" {
		writeError(w, http.StatusUnauthorized, "Sign in to see the invite link.")
		return
	}
	roomID := r.PathValue("roomId")
	inRoom, err := s.bot.InRoom(r.Context(), token, roomID)
	switch {
	case matrix.HasCode(err, "M_UNKNOWN_TOKEN"):
		writeError(w, http.StatusUnauthorized, msgSignedOut)
		return
	case err != nil:
		slog.Error("checking the caller's rooms", "err", err)
		writeError(w, http.StatusBadGateway, msgServerProblem)
		return
	case !inRoom:
		writeError(w, http.StatusForbidden, "Only people in the event can see its invite link.")
		return
	}

	inviteToken, err := s.store.RoomInvite(r.Context(), roomID)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "This event has no invite link.")
		return
	case err != nil:
		slog.Error("looking up an event's invite link", "room_id", roomID, "err", err)
		writeError(w, http.StatusInternalServerError, "Couldn't load the invite link. Try again in a moment.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"inviteLink": s.inviteLink(inviteToken)})
}

// inviteLink is the link people join an event with, for an invite token.
func (s *Server) inviteLink(token string) string {
	return s.cfg.PublicURL + "/invitation?token=" + token
}
