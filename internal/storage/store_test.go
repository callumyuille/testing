package storage

import (
	"errors"
	"testing"
)

func TestMemoryStoreSaveAndGet(t *testing.T) {
	s := NewMemoryStore()

	if err := s.Save("abc1234", "https://example.com"); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	got, err := s.Get("abc1234")
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if got != "https://example.com" {
		t.Errorf("Get = %q, want %q", got, "https://example.com")
	}
}

func TestMemoryStoreGetMissing(t *testing.T) {
	s := NewMemoryStore()

	_, err := s.Get("missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestMemoryStoreHits(t *testing.T) {
	s := NewMemoryStore()
	if err := s.Save("abc1234", "https://example.com"); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	hits, err := s.Hits("abc1234")
	if err != nil {
		t.Fatalf("Hits returned error: %v", err)
	}
	if hits != 0 {
		t.Errorf("initial Hits = %d, want 0", hits)
	}

	for i := 0; i < 3; i++ {
		if err := s.IncrHits("abc1234"); err != nil {
			t.Fatalf("IncrHits returned error: %v", err)
		}
	}

	hits, err = s.Hits("abc1234")
	if err != nil {
		t.Fatalf("Hits returned error: %v", err)
	}
	if hits != 3 {
		t.Errorf("Hits = %d, want 3", hits)
	}
}

func TestMemoryStoreHitsMissing(t *testing.T) {
	s := NewMemoryStore()

	if err := s.IncrHits("missing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("IncrHits: expected ErrNotFound, got %v", err)
	}
	if _, err := s.Hits("missing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Hits: expected ErrNotFound, got %v", err)
	}
}
