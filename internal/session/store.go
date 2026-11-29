package session

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
)

type Store struct {
	mu sync.RWMutex
	m  map[string]int // token -> userID
}

func NewStore() *Store {
	return &Store{m: make(map[string]int)}
}

func (s *Store) Create(userID int) string {
	token := newToken()
	s.mu.Lock()
	s.m[token] = userID
	s.mu.Unlock()
	return token
}

func (s *Store) UserID(token string) (int, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	id, ok := s.m[token]
	return id, ok
}

func newToken() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
