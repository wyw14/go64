package grant

import "errors"

var ErrInvalid = errors.New("invalid scopeguard value")

func Validate(e AccessGrant) error {
	if e.ID == "" { return ErrInvalid }
	if e.Priority < 0 { return ErrInvalid }
	return nil
}
