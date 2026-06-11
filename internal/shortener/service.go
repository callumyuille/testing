package shortener

import (
	"crypto/rand"
	"fmt"
	"net/url"

	"github.com/callum/urlshort/internal/storage"
)

const (
	codeAlphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	codeLength   = 7
)

// Service shortens URLs and resolves short codes.
type Service struct {
	store storage.Store
}

func NewService(store storage.Store) *Service {
	return &Service{store: store}
}

// Shorten validates the URL, generates a short code, and persists the mapping.
func (s *Service) Shorten(rawURL string) (string, error) {
	u, err := url.ParseRequestURI(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return "", fmt.Errorf("invalid url: %q", rawURL)
	}

	code, err := generateCode(codeLength)
	if err != nil {
		return "", fmt.Errorf("generating code: %w", err)
	}

	if err := s.store.Save(code, rawURL); err != nil {
		return "", fmt.Errorf("saving mapping: %w", err)
	}
	return code, nil
}

// Resolve returns the original URL for a short code.
func (s *Service) Resolve(code string) (string, error) {
	return s.store.Get(code)
}

func generateCode(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	for i, b := range buf {
		buf[i] = codeAlphabet[int(b)%len(codeAlphabet)]
	}
	return string(buf), nil
}
