package storage

import (
	"errors"
	"sync"
)

// ErrNotFound is returned when a short code has no stored URL.
var ErrNotFound = errors.New("not found")

// Store persists short code to URL mappings.
type Store interface {
	Save(code, url string) error
	Get(code string) (string, error)
}

// MemoryStore is a thread-safe in-memory Store implementation.
type MemoryStore struct {
	mu   sync.RWMutex
	urls map[string]string
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{urls: make(map[string]string)}
}

func (s *MemoryStore) Save(code, url string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.urls[code] = url
	return nil
}

func (s *MemoryStore) Get(code string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	url, ok := s.urls[code]
	if !ok {
		return "", ErrNotFound
	}
	return url, nil
}
