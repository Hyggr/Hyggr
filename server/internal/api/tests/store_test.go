package api_test

import (
	"context"
	"sync"

	"github.com/Hyggr/Hyggr/server/internal/store"
)

// memStore is an in-memory api.Store for tests.
type memStore struct {
	mu      sync.Mutex
	invites map[string]string // token → room ID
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

func (m *memStore) LookupInvite(_ context.Context, token string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	roomID, ok := m.invites[token]
	if !ok {
		return "", store.ErrNotFound
	}
	return roomID, nil
}
