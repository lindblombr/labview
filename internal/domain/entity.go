package domain

import (
	"fmt"
	"strings"
	"unicode"
)

// Entity is a discovered network device identified by its normalized MAC address.
type Entity struct {
	MAC          string
	IP           string
	Hostname     string
	Availability string
}

// Key returns the stable entity identity.
func (e Entity) Key() (string, error) {
	return NormalizeMAC(e.MAC)
}

// NormalizeMAC returns a lowercase, colon-separated MAC address.
func NormalizeMAC(raw string) (string, error) {
	digits := make([]rune, 0, 12)
	for _, r := range raw {
		switch {
		case isHex(r):
			digits = append(digits, unicode.ToLower(r))
		case r == ':' || r == '-' || r == '.' || unicode.IsSpace(r):
			// Accepted separators and whitespace are ignored.
		default:
			return "", fmt.Errorf("invalid MAC address %q", raw)
		}
	}
	if len(digits) != 12 {
		return "", fmt.Errorf("invalid MAC address %q", raw)
	}
	pairs := make([]string, 0, 6)
	for i := 0; i < len(digits); i += 2 {
		pairs = append(pairs, string(digits[i:i+2]))
	}
	return strings.Join(pairs, ":"), nil
}

func isHex(r rune) bool {
	return (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')
}
