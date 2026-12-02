package api_test

import (
	"context"
	"slices"
	"sync"

	"github.com/Hyggr/Hyggr/server/internal/store"
)

// memStore is an in-memory api.Store for tests.
type memStore struct {
	mu      sync.Mutex
	invites map[string]string // token → room ID
	guests  []store.Guest
}

func newMemStore() *memStore {
	return &memStore{invites: map[string]string{}}
}

func (m *memStore) CreateInvite(_ context.Context, roomID, token string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.invites[token] = roomID
	return nil
}

// RoomInvite returns one of the room's tokens. Tests give a room at most one.
func (m *memStore) RoomInvite(_ context.Context, roomID string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for token, room := range m.invites {
		if room == roomID {
			return token, nil
		}
	}
	return "", store.ErrNotFound
}

func (m *memStore) LookupInvite(_ context.Context, token string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	roomID, ok := m.invites[token]
	if !ok {
		return "", store.ErrNotFound
	}
	return roomID, nil
}

func (m *memStore) RevokeInvites(_ context.Context, roomID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for token, room := range m.invites {
		if room == roomID {
			delete(m.invites, token)
		}
	}
	return nil
}

func (m *memStore) SaveGuest(_ context.Context, g store.Guest) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, other := range m.guests {
		if (other.RoomID == g.RoomID && other.Name == g.Name) || other.UserID == g.UserID {
			return store.ErrExists
		}
	}
	m.guests = append(m.guests, g)
	return nil
}

func (m *memStore) RoomGuests(_ context.Context, roomID string) ([]store.Guest, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	guests := []store.Guest{}
	for _, g := range m.guests {
		if g.RoomID == roomID {
			guests = append(guests, g)
		}
	}
	return guests, nil
}

func (m *memStore) DeleteGuest(_ context.Context, roomID, userID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, g := range m.guests {
		if g.RoomID == roomID && g.UserID == userID {
			m.guests = slices.Delete(m.guests, i, i+1)
			return nil
		}
	}
	return store.ErrNotFound
}

func (m *memStore) DeleteGuestAccount(_ context.Context, userID string) (store.Guest, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, g := range m.guests {
		if g.UserID == userID {
			m.guests = slices.Delete(m.guests, i, i+1)
			return g, nil
		}
	}
	return store.Guest{}, store.ErrNotFound
}

func (m *memStore) IsGuest(_ context.Context, userID string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, g := range m.guests {
		if g.UserID == userID {
			return true, nil
		}
	}
	return false, nil
}
