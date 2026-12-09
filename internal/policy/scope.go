package policy

import "strings"

func IsAllowed(target string, allowlist []string) bool {
	t := strings.ToLower(strings.TrimSpace(target))
	for _, entry := range allowlist {
		if t == strings.ToLower(strings.TrimSpace(entry)) {
			return true
		}
	}
	return false
}
