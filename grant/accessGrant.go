package grant

import "time"

type AccessGrant struct {
	ID string
	State string
	Priority int
	Enabled bool
	Tags map[string]string
	UpdatedAt time.Time
}

func (e AccessGrant) Clone() AccessGrant {
	out := e
	out.Tags = e.Tags
	return out
}

func (e *AccessGrant) AddTag(key, value string) {
	if e.Tags == nil { e.Tags = make(map[string]string) }
	e.Tags[key] = value
}
