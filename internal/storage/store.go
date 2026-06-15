package storage

import (
	"errors"
	"sync"
)

// ErrNotFound is returned when a short code has no stored URL.
var ErrNotFound = errors.New("not found")

// Stats summarizes the contents and usage of a Store.
type Stats struct {
	TotalURLs int `json:"total_urls"`
	TotalHits int `json:"total_hits"`
}

// Store persists short code to URL mappings.
type Store interface {
	Save(code, url string) error
	Get(code string) (string, error)
	IncrementHits(code string) error
	Stats() (Stats, error)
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

// IncrementHits records a resolution of the given code. It returns ErrNotFound
// if the code is unknown.
func (s *MemoryStore) IncrementHits(code string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.urls[code]; !ok {
		return ErrNotFound
	}
	s.hits[code]++
	return nil
}

// Stats returns the total number of stored URLs and the total number of hits
// across all codes.
func (s *MemoryStore) Stats() (Stats, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	total := 0
	for _, n := range s.hits {
		total += n
	}
	return Stats{TotalURLs: len(s.urls), TotalHits: total}, nil
}
