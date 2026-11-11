package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

type User struct {
	ID          uint64    `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"displayName"`
	CreatedAt   time.Time `json:"createdAt"`
}

// userHandlers serves /api/users. Users are kept in memory until there is a
// database layer, so they are lost when the server restarts.
type userHandlers struct {
	mu     sync.Mutex
	nextID uint64
	byID   map[uint64]User
}

// registerUserRoutes adds the user CRUD routes to the server's mux.
func (s *Server) registerUserRoutes() {
	h := &userHandlers{nextID: 1, byID: make(map[uint64]User)}
	s.mux.HandleFunc("POST /api/users", h.create)
	s.mux.HandleFunc("GET /api/users", h.list)
	s.mux.HandleFunc("GET /api/users/{username}", h.get)
	s.mux.HandleFunc("PATCH /api/users/{id}", h.update)
	s.mux.HandleFunc("DELETE /api/users/{id}", h.delete)
}

func (h *userHandlers) create(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Username    string `json:"username"`
		DisplayName string `json:"displayName"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	in.Username = strings.TrimSpace(in.Username)
	if in.Username == "" {
		writeError(w, http.StatusBadRequest, "username is required")
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	if h.usernameTaken(in.Username, 0) {
		writeError(w, http.StatusConflict, "username is already taken")
		return
	}
	u := User{
		ID:          h.nextID,
		Username:    in.Username,
		DisplayName: in.DisplayName,
		CreatedAt:   time.Now().UTC(),
	}
	h.byID[u.ID] = u
	h.nextID++
	writeJSON(w, http.StatusCreated, u)
}

func (h *userHandlers) list(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	defer h.mu.Unlock()
	// IDs are handed out in order, so walking them keeps the list sorted.
	users := make([]User, 0, len(h.byID))
	for id := uint64(1); id < h.nextID; id++ {
		if u, ok := h.byID[id]; ok {
			users = append(users, u)
		}
	}
	writeJSON(w, http.StatusOK, users)
}

func (h *userHandlers) get(w http.ResponseWriter, r *http.Request) {
	username, ok := pathUsername(w, r)
	if !ok {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	u, ok := h.byUsername(username)
	if !ok {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	writeJSON(w, http.StatusOK, u)
}

// byUsername finds a user by name, ignoring case like usernameTaken does.
// The caller must hold h.mu.
func (h *userHandlers) byUsername(name string) (User, bool) {
	for _, u := range h.byID {
		if strings.EqualFold(u.Username, name) {
			return u, true
		}
	}
	return User{}, false
}

// update applies a partial update: fields left out of the body are unchanged.
func (h *userHandlers) update(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in struct {
		Username    *string `json:"username"`
		DisplayName *string `json:"displayName"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	u, ok := h.byID[id]
	if !ok {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	if in.Username != nil {
		name := strings.TrimSpace(*in.Username)
		if name == "" {
			writeError(w, http.StatusBadRequest, "username must not be empty")
			return
		}
		if h.usernameTaken(name, id) {
			writeError(w, http.StatusConflict, "username is already taken")
			return
		}
		u.Username = name
	}
	if in.DisplayName != nil {
		u.DisplayName = *in.DisplayName
	}
	h.byID[id] = u
	writeJSON(w, http.StatusOK, u)
}

func (h *userHandlers) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.byID[id]; !ok {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	delete(h.byID, id)
	w.WriteHeader(http.StatusNoContent)
}

// usernameTaken reports whether a user other than exceptID has the name.
// The caller must hold h.mu.
func (h *userHandlers) usernameTaken(name string, exceptID uint64) bool {
	for _, u := range h.byID {
		if u.ID != exceptID && strings.EqualFold(u.Username, name) {
			return true
		}
	}
	return false
}

// pathID parses the {id} path value, writing a 400 if it is not a number.
func pathID(w http.ResponseWriter, r *http.Request) (uint64, bool) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil || id == 0 {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return 0, false
	}
	return id, true
}

func pathUsername(w http.ResponseWriter, r *http.Request) (string, bool) {
	username := r.PathValue("username")
	if username == "" {
		writeError(w, http.StatusBadRequest, "invalid username")
		return "", false
	}
	return username, true
}

// decodeJSON reads a JSON body of at most 1 MiB into dst, writing a 400 if it
// is malformed or has fields dst does not know.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return false
	}
	return true
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
