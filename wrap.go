package fn

import (
	"strings"
	"unicode/utf8"
)

// Wrap splits s into lines of at most width runes by greedy word wrapping: each
// line takes as many of the following words as fit, joined by single spaces.
//
//   - Width counts runes, not bytes or display columns: "é" written as one code
//     point counts 1, as "e" plus a combining accent it counts 2, and a wide
//     character such as "界" counts 1.
//   - A word is a run of non-space characters, as split by [strings.Fields].
//     Leading and trailing whitespace is dropped, and repeated whitespace is a
//     single separator. A non-breaking space (U+00A0) is whitespace here too.
//   - Newlines are ordinary whitespace, so line and paragraph breaks in s are
//     not preserved.
//   - A word longer than width is not split. It stands alone on its own line,
//     which is then longer than width.
//   - A width of zero or less is not an error: no two words fit together, so
//     each word stands on its own line.
//   - If s is empty or only whitespace, the result is nil.
func Wrap(s string, width int) []string {
	words := strings.Fields(s)
	if len(words) == 0 {
		return nil
	}

	var lines []string
	line, length := words[0], utf8.RuneCountInString(words[0])
	for _, word := range words[1:] {
		n := utf8.RuneCountInString(word)
		if length+1+n <= width {
			line += " " + word
			length += 1 + n
			continue
		}
		lines = append(lines, line)
		line, length = word, n
	}
	return append(lines, line)
}
