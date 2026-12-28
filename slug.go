package fn

import "strings"

// Slug turns s into lower-case words joined by hyphens, made of only the
// characters a-z, 0-9 and '-'.
//
// A word is a run of ASCII letters and digits; upper-case letters are lowered.
// Everything else separates words: white space, punctuation (apostrophes and
// underscores included), symbols, control characters, invalid UTF-8 and every
// non-ASCII character. Non-ASCII characters are not transliterated, so "café"
// becomes "caf".
//
// A run of separators becomes a single hyphen, and separators at the start or
// end of s are dropped. The result is empty if s is empty or has no ASCII
// letter or digit.
func Slug(s string) string {
	var b strings.Builder
	separated := false
	for _, r := range s {
		switch {
		case 'a' <= r && r <= 'z', '0' <= r && r <= '9':
		case 'A' <= r && r <= 'Z':
			r += 'a' - 'A'
		default:
			separated = true
			continue
		}
		// The hyphen waits for the next word, so none can lead or trail.
		if separated && b.Len() > 0 {
			b.WriteByte('-')
		}
		separated = false
		b.WriteRune(r)
	}
	return b.String()
}
