package authorizer

import (
	"time"
	"example.com/go64/policy"
)

func Expire(store *policy.Store, cutoff time.Time) int { return store.DeleteBefore(cutoff) }
