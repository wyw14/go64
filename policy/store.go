package policy

import (
	"sync"
	"example.com/go64/grant"
)

type Store struct {
	mu sync.RWMutex
	items map[string]grant.AccessGrant
}

func New() *Store { return &Store{items: make(map[string]grant.AccessGrant)} }

func (s *Store) Save(e grant.AccessGrant) {
	s.mu.Lock(); defer s.mu.Unlock()
	s.items[e.ID] = e.Clone()
}

func (s *Store) Get(id string) (grant.AccessGrant, bool) {
	s.mu.RLock(); defer s.mu.RUnlock()
	e, ok := s.items[id]
	return e.Clone(), ok
}
