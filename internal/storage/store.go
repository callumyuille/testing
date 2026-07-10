package storage

import (
	"errors"
	"sync"
)

// ErrNotFound is returned when a short code has no stored URL.
var ErrNotFound = errors.New("not found")

// Store persists short code to URL mappings and tracks visit counts.
type Store interface {
	Save(code, url string) error
	Get(code string) (string, error)
	IncrHits(code string) error
	Hits(code string) (int, error)
}

// MemoryStore is a thread-safe in-memory Store implementation.
type MemoryStore struct {
	mu   sync.RWMutex
	urls map[string]string
	hits map[string]int
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		urls: make(map[string]string),
		hits: make(map[string]int),
	}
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

// IncrHits increments the visit count for a stored code.
func (s *MemoryStore) IncrHits(code string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.urls[code]; !ok {
		return ErrNotFound
	}
	s.hits[code]++
	return nil
}

// Hits returns the visit count for a stored code.
func (s *MemoryStore) Hits(code string) (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if _, ok := s.urls[code]; !ok {
		return 0, ErrNotFound
	}
	return s.hits[code], nil
}
