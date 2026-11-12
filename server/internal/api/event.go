package api

import (
	"net/http"
	"strconv"
	"strings"
	"sync"
)

// TODO: add photos
// TODO: tie user and events together
// TODO: add participants
type Event struct {
	ID          uint64 `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	StartTime   string `json:"startTime"`
	EndTime     string `json:"endTime"`
}

// eventHandlers serves /api/events. Events are kept in memory until there is a
// database layer, so they are lost when the server restarts.
type eventHandlers struct {
	mu     sync.Mutex
	nextID uint64
	byID   map[uint64]Event
}

// registerEventRoutes adds the event routes to the server's mux.
func (s *Server) registerEventRoutes() {
	h := &eventHandlers{nextID: 1, byID: make(map[uint64]Event)}
	s.mux.HandleFunc("POST /api/event", h.create)
	s.mux.HandleFunc("GET /api/event/{id}", h.get)
	s.mux.HandleFunc("PATCH /api/event/{id}", h.update)
	s.mux.HandleFunc("DELETE /api/event/{id}", h.delete)
}

func (h *eventHandlers) create(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		StartTime   string `json:"startTime"`
		EndTime     string `json:"endTime"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	e := Event{
		ID:          h.nextID,
		Title:       in.Title,
		Description: in.Description,
		StartTime:   in.StartTime,
		EndTime:     in.EndTime,
	}
	h.byID[e.ID] = e
	h.nextID++
	writeJSON(w, http.StatusCreated, e)
}

func (h *eventHandlers) get(w http.ResponseWriter, r *http.Request) {
	id, ok := eventPathID(w, r)
	if !ok {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	e, ok := h.byID[id]
	if !ok {
		writeError(w, http.StatusNotFound, "event not found")
		return
	}
	writeJSON(w, http.StatusOK, e)
}

// update applies a partial update: fields left out of the body are unchanged.
func (h *eventHandlers) update(w http.ResponseWriter, r *http.Request) {
	id, ok := eventPathID(w, r)
	if !ok {
		return
	}
	var in struct {
		Title       *string `json:"title"`
		Description *string `json:"description"`
		StartTime   *string `json:"startTime"`
		EndTime     *string `json:"endTime"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	e, ok := h.byID[id]
	if !ok {
		writeError(w, http.StatusNotFound, "event not found")
		return
	}
	if in.Title != nil {
		title := strings.TrimSpace(*in.Title)
		if title == "" {
			writeError(w, http.StatusBadRequest, "title must not be empty")
			return
		}
		e.Title = title
	}
	if in.Description != nil {
		e.Description = *in.Description
	}
	if in.StartTime != nil {
		e.StartTime = *in.StartTime
	}
	if in.EndTime != nil {
		e.EndTime = *in.EndTime
	}
	h.byID[id] = e
	writeJSON(w, http.StatusOK, e)
}

func (h *eventHandlers) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := eventPathID(w, r)
	if !ok {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.byID[id]; !ok {
		writeError(w, http.StatusNotFound, "event not found")
		return
	}
	delete(h.byID, id)
	w.WriteHeader(http.StatusNoContent)
}

// eventPathID is pathID with an event-specific error message.
func eventPathID(w http.ResponseWriter, r *http.Request) (uint64, bool) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil || id == 0 {
		writeError(w, http.StatusBadRequest, "invalid event id")
		return 0, false
	}
	return id, true
}
