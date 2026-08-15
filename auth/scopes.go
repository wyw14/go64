package auth

func Allows(granted []string, need string) bool {
	for _, g := range granted {
		if g == "*" || g == need {
			return true
		}
	}
	return false
}
