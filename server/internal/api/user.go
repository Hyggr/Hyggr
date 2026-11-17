package api

import (
	"log/slog"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/Hyggr/Hyggr/server/internal/matrix"
)

// registerUserRoutes adds the sign-up route to the server's mux.
//
// Synapse has normal sign-up turned off (enable_registration in
// synapse/homeserver.yaml), so users are made by the server through the
// shared-secret admin API. They are Synapse users (its users table); the server
// keeps no users of its own. After that the web app signs in to Synapse directly.
func (s *Server) registerUserRoutes() {
	s.mux.HandleFunc("POST /api/users", s.createUser)
}

const minPasswordLength = 8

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
	if utf8.RuneCountInString(in.Password) < minPasswordLength {
		writeError(w, http.StatusBadRequest, "password must be at least 8 characters")
		return
	}
	displayName := strings.TrimSpace(in.DisplayName)
	if displayName == "" {
		displayName = username
	} else if utf8.RuneCountInString(displayName) > 80 {
		writeError(w, http.StatusBadRequest, "displayName is too long")
		return
	}

	session, err := s.bot.Register(r.Context(), username, in.Password, displayName, false)
	switch {
	case matrix.HasCode(err, "M_USER_IN_USE"):
		writeError(w, http.StatusConflict, "that username is taken")
		return
	case matrix.HasCode(err, "M_INVALID_USERNAME"):
		writeError(w, http.StatusBadRequest, "that username isn't allowed")
		return
	case err != nil:
		slog.Error("creating a user", "err", err)
		writeError(w, http.StatusBadGateway, "couldn't create your account on the homeserver")
		return
	}
	writeJSON(w, http.StatusCreated, session)
}

// checkUsername returns why username can't be a Matrix user ID's localpart, or
// "" if it can. Matrix allows a-z, 0-9 and . _ = - / +; Synapse also refuses a
// leading underscore, which it keeps for bridges and other services.
func checkUsername(username string) string {
	switch {
	case username == "":
		return "username is required"
	case len(username) > 64:
		return "username is too long"
	case strings.HasPrefix(username, "_"):
		return "username can't start with _"
	}
	for _, c := range username {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || strings.ContainsRune("._=-/+", c)) {
			return "username can only contain letters a-z, digits and . _ = - / +"
		}
	}
	return ""
}
