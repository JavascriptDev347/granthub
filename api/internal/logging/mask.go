package logging

import "strings"

// MaskEmail emailni logga xavfsiz ko'rinishga keltiradi:
// ali@mail.uz -> a***@mail.uz
func MaskEmail(email string) string {
	local, domain, found := strings.Cut(email, "@")
	if !found || local == "" || domain == "" {
		return "***"
	}
	return local[:1] + "***@" + domain
}
