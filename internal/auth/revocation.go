package auth

import (
	"context"
	"sync"
	"time"
)

// SessionRevocationStore persists session revocations shared by token validators.
type SessionRevocationStore interface {
	RevokeSession(ctx context.Context, sessionID string, expiresAt time.Time) error
	IsSessionRevoked(ctx context.Context, sessionID string) (bool, error)
}

// MemorySessionRevocationStore is used where a persistent store is not required,
// such as isolated tests.
type MemorySessionRevocationStore struct {
	mu      sync.Mutex
	revoked map[string]time.Time
}

func NewMemorySessionRevocationStore() *MemorySessionRevocationStore {
	return &MemorySessionRevocationStore{
		revoked: make(map[string]time.Time),
	}
}

func (s *MemorySessionRevocationStore) RevokeSession(_ context.Context, sessionID string, expiresAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.revoked[sessionID] = expiresAt
	return nil
}

func (s *MemorySessionRevocationStore) IsSessionRevoked(_ context.Context, sessionID string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	expiresAt, exists := s.revoked[sessionID]
	if !exists {
		return false, nil
	}
	if !time.Now().Before(expiresAt) {
		delete(s.revoked, sessionID)
		return false, nil
	}
	return true, nil
}
