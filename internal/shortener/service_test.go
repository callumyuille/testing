package shortener

import (
	"testing"

	"github.com/callum/urlshort/internal/storage"
)

func TestShortenAndResolve(t *testing.T) {
	svc := NewService(storage.NewMemoryStore())

	code, err := svc.Shorten("https://example.com/some/long/path")
	if err != nil {
		t.Fatalf("Shorten returned error: %v", err)
	}
	if len(code) != codeLength {
		t.Errorf("expected code of length %d, got %q", codeLength, code)
	}

	got, err := svc.Resolve(code)
	if err != nil {
		t.Fatalf("Resolve returned error: %v", err)
	}
	if got != "https://example.com/some/long/path" {
		t.Errorf("Resolve = %q, want original URL", got)
	}
}

func TestShortenRejectsInvalidURLs(t *testing.T) {
	svc := NewService(storage.NewMemoryStore())

	for _, raw := range []string{"", "not-a-url", "ftp://example.com", "//missing-scheme"} {
		if _, err := svc.Shorten(raw); err == nil {
			t.Errorf("Shorten(%q) expected error, got nil", raw)
		}
	}
}

func TestResolveUnknownCode(t *testing.T) {
	svc := NewService(storage.NewMemoryStore())

	if _, err := svc.Resolve("nope123"); err == nil {
		t.Error("expected error for unknown code, got nil")
	}
}

func TestStatsTracksResolves(t *testing.T) {
	svc := NewService(storage.NewMemoryStore())

	code, err := svc.Shorten("https://example.com")
	if err != nil {
		t.Fatalf("Shorten returned error: %v", err)
	}

	for i := 0; i < 3; i++ {
		if _, err := svc.Resolve(code); err != nil {
			t.Fatalf("Resolve returned error: %v", err)
		}
	}

	stats, err := svc.Stats()
	if err != nil {
		t.Fatalf("Stats returned error: %v", err)
	}
	if stats.TotalURLs != 1 {
		t.Errorf("TotalURLs = %d, want 1", stats.TotalURLs)
	}
	if stats.TotalHits != 3 {
		t.Errorf("TotalHits = %d, want 3", stats.TotalHits)
	}
}
