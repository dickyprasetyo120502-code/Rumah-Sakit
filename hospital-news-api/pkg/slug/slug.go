package slug

import (
	"regexp"
	"strings"
)

var nonAlphanumericRegex = regexp.MustCompile(`[^a-z0-9]+`)

// Generate converts a title or name into a URL-friendly lowercase slug.
func Generate(input string) string {
	s := strings.ToLower(strings.TrimSpace(input))
	s = nonAlphanumericRegex.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}
