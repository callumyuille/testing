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

func TestMemoryStoreHitsAndStats(t *testing.T) {
	s := NewMemoryStore()
	if err := s.Save("abc1234", "https://example.com"); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}
	if err := s.Save("xyz7890", "https://example.org"); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	if err := s.IncrementHits("abc1234"); err != nil {
		t.Fatalf("IncrementHits returned error: %v", err)
	}
	if err := s.IncrementHits("abc1234"); err != nil {
		t.Fatalf("IncrementHits returned error: %v", err)
	}

	stats, err := s.Stats()
	if err != nil {
		t.Fatalf("Stats returned error: %v", err)
	}
	if stats.TotalURLs != 2 {
		t.Errorf("TotalURLs = %d, want 2", stats.TotalURLs)
	}
	if stats.TotalHits != 2 {
		t.Errorf("TotalHits = %d, want 2", stats.TotalHits)
	}
}

func TestMemoryStoreIncrementHitsMissing(t *testing.T) {
	s := NewMemoryStore()

	if err := s.IncrementHits("missing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}
