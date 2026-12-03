package api

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/Hyggr/Hyggr/server/internal/matrix"
	"github.com/Hyggr/Hyggr/server/internal/store"
)

// registerUserRoutes adds the sign-up routes to the server's mux.
//
// Synapse has normal sign-up turned off (enable_registration in
// synapse/homeserver.yaml), so users are made by the server through the
// shared-secret admin API. They are Synapse users (its users table); the server
// keeps no users of its own. After that the web app signs in to Synapse directly.
func (s *Server) registerUserRoutes() {
	s.mux.HandleFunc("POST /api/users", s.createUser)
	s.mux.HandleFunc("POST /api/users/upgrade", s.upgradeGuest)
}

const (
	minPasswordLength = 8
	maxUsernameLength = 64
	maxNameLength     = 80
)

// createUser creates a Matrix user with a password and returns a login for
// it, so the web app is signed in straight away.
func (s *Server) createUser(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Username    string `json:"username"`
		Password    string `json:"password"`
		DisplayName string `json:"displayName"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	// Synapse lowercases the username when signing in, so do the same here.
	username := strings.ToLower(strings.TrimSpace(in.Username))
	if msg := checkUsername(username); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	if !checkPassword(w, in.Password) {
		return
	}
	displayName := strings.TrimSpace(in.DisplayName)
	if displayName == "" {
		// As typed, so "Alfred" is shown as Alfred although the username is alfred.
		displayName = strings.TrimSpace(in.Username)
	} else if utf8.RuneCountInString(displayName) > maxNameLength {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("The display name can be at most %d characters.", maxNameLength))
		return
	}

	session, err := s.bot.Register(r.Context(), username, in.Password, displayName, false)
	switch {
	case matrix.HasCode(err, "M_USER_IN_USE"):
		writeError(w, http.StatusConflict, "That username is taken.")
		return
	case matrix.HasCode(err, "M_INVALID_USERNAME"):
		writeError(w, http.StatusBadRequest, "That username isn't allowed.")
		return
	case err != nil:
		slog.Error("creating a user", "err", err)
		writeError(w, http.StatusBadGateway, "Couldn't create your account. Try again in a moment.")
		return
	}
	writeJSON(w, http.StatusCreated, session)
}

// checkPassword writes a 400 and returns false if password is too short.
func checkPassword(w http.ResponseWriter, password string) bool {
	if utf8.RuneCountInString(password) < minPasswordLength {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("The password must be at least %d characters.", minPasswordLength))
		return false
	}
	return true
}

// upgradeGuest turns the caller's guest account into a normal one: it gets the
// password they chose and comes off the participant list, so the invite link
// no longer signs anyone in as it. The account keeps its user ID, which they
// sign in with from then on, and stays in its event. Every other device signed
// in as it is signed out, as those were signed in through the link. The caller
// sends their Matrix access token ("Authorization: Bearer ...").
func (s *Server) upgradeGuest(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &in) || !checkPassword(w, in.Password) {
		return
	}
	userID, deviceID, ok := s.callerDevice(w, r, "Sign in as a guest to create an account.")
	if !ok {
		return
	}
	ctx := r.Context()
	// Taking the name off first stops new sign-ins through the link.
	guest, err := s.store.DeleteGuestAccount(ctx, userID)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusConflict, "Your account has a password already.")
		return
	case err != nil:
		slog.Error("taking an upgraded guest off the list", "user_id", userID, "err", err)
		writeError(w, http.StatusInternalServerError, "Couldn't create your account. Try again in a moment.")
		return
	}
	// Not cancelled with the request: Synapse could set the password after
	// we've given up, and the name would go back on a list it can't sign in from.
	if err := s.bot.SetPassword(context.WithoutCancel(ctx), userID, in.Password); err != nil {
		slog.Error("setting an upgraded guest's password", "user_id", userID, "err", err)
		// They're still a guest, so the name goes back on the list, even if
		// the request was cancelled.
		if err := s.store.SaveGuest(context.WithoutCancel(ctx), guest); err != nil {
			slog.Error("putting a name back on the list", "room_id", guest.RoomID, "guest", userID, "err", err)
		}
		writeError(w, http.StatusBadGateway, "Couldn't create your account. Try again in a moment.")
		return
	}
	// The account has its password now, so this failing doesn't undo that.
	if err := s.bot.SignOutOtherDevices(context.WithoutCancel(ctx), userID, deviceID); err != nil {
		slog.Error("signing an upgraded guest's other devices out", "user_id", userID, "err", err)
	}
	w.WriteHeader(http.StatusNoContent)
}

// checkUsername returns why username can't be a Matrix user ID's localpart, or
// "" if it can. Matrix allows a-z, 0-9 and . _ = - / +; Synapse also refuses a
// leading underscore, which it keeps for bridges and other services.
func checkUsername(username string) string {
	switch {
	case username == "":
		return "Enter a username."
	case len(username) > maxUsernameLength:
		return fmt.Sprintf("The username can be at most %d characters.", maxUsernameLength)
	case strings.HasPrefix(username, "_"):
		return "The username can't start with _."
	}
	for _, c := range username {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || strings.ContainsRune("._=-/+", c)) {
			return "Use only lowercase letters a-z, digits and . _ = - / + in the username."
		}
	}
	return ""
}
