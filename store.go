package main

import (
	"crypto/rand"
	"sync"
)

// Store keeps links in memory, so they are lost on restart.
type Store struct {
	mu    sync.RWMutex
	links map[string]string
}

func NewStore() *Store { return &Store{links: make(map[string]string)} }

// Add saves a URL and returns its new short code.
func (s *Store) Add(url string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	for {
		code := rand.Text()[:7]
		if _, taken := s.links[code]; !taken {
			s.links[code] = url
			return code
		}
	}
}

// Get returns the URL for a code.
func (s *Store) Get(code string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	url, ok := s.links[code]
	return url, ok
}
