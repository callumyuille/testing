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
