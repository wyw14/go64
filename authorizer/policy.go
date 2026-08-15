package authorizer

import (
	"fmt"
	"example.com/go64/grant"
)

var transitions = map[string]map[string]bool{
	"new": {"ready": true},
	"ready": {"done": true, "failed": true},
	"failed": {"ready": true},
}

func Transition(e *grant.AccessGrant, next string) error {
	previous := e.State
	e.State = next
	if !transitions[previous][next] { return fmt.Errorf("transition %s to %s: %w", previous, next, grant.ErrInvalid) }
	return nil
}

func ResolveEnabled(explicit *bool, fallback bool) bool {
	if explicit != nil { return *explicit }
	return fallback
}
