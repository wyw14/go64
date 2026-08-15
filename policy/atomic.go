package policy

import (
	"errors"
	"example.com/go64/grant"
)

var ErrNotFound = errors.New("scopeguard item not found")

func (s *Store) Update(id string, fn func(*grant.AccessGrant) error) error {
	s.mu.Lock(); defer s.mu.Unlock()
	current, ok := s.items[id]
	if !ok { return ErrNotFound }
	work := current.Clone()
	if err := fn(&work); err != nil { return err }
	s.items[id] = work.Clone()
	return nil
}
