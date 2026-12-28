package fn

import (
	"math"
	"slices"
	"testing"
)

func TestWrap(t *testing.T) {
	tests := []struct {
		name  string
		in    string
		width int
		want  []string // nil means Wrap returns nil
	}{
		// Empty and blank input.
		{
			name:  "empty",
			in:    "",
			width: 10,
		},
		{
			name:  "spaces only",
			in:    "     ",
			width: 10,
		},
		{
			name:  "mixed whitespace only",
			in:    " \t\n\r\v\f ",
			width: 10,
		},
		{
			name:  "empty with zero width",
			in:    "",
			width: 0,
		},
		{
			name:  "blank with negative width",
			in:    " \n ",
			width: -1,
		},

		// Basic greedy wrapping.
		{
			name:  "single word",
			in:    "hello",
			width: 10,
			want:  []string{"hello"},
		},
		{
			name:  "everything fits",
			in:    "hello world",
			width: 80,
			want:  []string{"hello world"},
		},
		{
			name:  "exact fit",
			in:    "hello world",
			width: 11,
			want:  []string{"hello world"},
		},
		{
			name:  "one short of fitting",
			in:    "hello world",
			width: 10,
			want:  []string{"hello", "world"},
		},
		{
			name:  "space counts toward width",
			in:    "ab cd",
			width: 4,
			want:  []string{"ab", "cd"},
		},
		{
			name:  "greedy rather than balanced",
			in:    "aaa bb cc ddddd",
			width: 6,
			want:  []string{"aaa bb", "cc", "ddddd"},
		},
		{
			name:  "several full lines",
			in:    "aa bb cc dd ee ff",
			width: 5,
			want:  []string{"aa bb", "cc dd", "ee ff"},
		},
		{
			name:  "sentence",
			in:    "The quick brown fox jumps over the lazy dog.",
			width: 10,
			want: []string{
				"The quick",
				"brown fox",
				"jumps over",
				"the lazy",
				"dog.",
			},
		},
		{
			name:  "width one with single letters",
			in:    "a b c",
			width: 1,
			want:  []string{"a", "b", "c"},
		},
		{
			name:  "punctuation stays with its word",
			in:    "one, two - three!",
			width: 6,
			want:  []string{"one,", "two -", "three!"},
		},
		{
			name:  "hyphenated word is not broken at the hyphen",
			in:    "a well-known fact",
			width: 7,
			want:  []string{"a", "well-known", "fact"},
		},
		{
			name:  "largest width",
			in:    "a b c",
			width: math.MaxInt,
			want:  []string{"a b c"},
		},

		// Words longer than the width.
		{
			name:  "long word alone",
			in:    "extraordinary",
			width: 5,
			want:  []string{"extraordinary"},
		},
		{
			name:  "long word first",
			in:    "extraordinary is it",
			width: 5,
			want:  []string{"extraordinary", "is it"},
		},
		{
			name:  "long word in the middle",
			in:    "it is extraordinary to me",
			width: 5,
			want:  []string{"it is", "extraordinary", "to me"},
		},
		{
			name:  "long word last",
			in:    "it is extraordinary",
			width: 5,
			want:  []string{"it is", "extraordinary"},
		},
		{
			name:  "consecutive long words",
			in:    "alphabet soupbowl",
			width: 3,
			want:  []string{"alphabet", "soupbowl"},
		},
		{
			name:  "long URL is kept whole",
			in:    "see https://example.com/a/very/long/path now",
			width: 12,
			want:  []string{"see", "https://example.com/a/very/long/path", "now"},
		},

		// Zero and negative width.
		{
			name:  "zero width",
			in:    "a bb ccc",
			width: 0,
			want:  []string{"a", "bb", "ccc"},
		},
		{
			name:  "negative width",
			in:    "a bb ccc",
			width: -5,
			want:  []string{"a", "bb", "ccc"},
		},
		{
			name:  "smallest width",
			in:    "a b",
			width: math.MinInt,
			want:  []string{"a", "b"},
		},

		// Whitespace and newlines.
		{
			name:  "repeated spaces collapse",
			in:    "a    b     c",
			width: 10,
			want:  []string{"a b c"},
		},
		{
			name:  "leading and trailing spaces dropped",
			in:    "   a b   ",
			width: 10,
			want:  []string{"a b"},
		},
		{
			name:  "tabs separate words",
			in:    "a\tb\t\tc",
			width: 10,
			want:  []string{"a b c"},
		},
		{
			name:  "newline is a space",
			in:    "hello\nworld",
			width: 20,
			want:  []string{"hello world"},
		},
		{
			name:  "CRLF is a space",
			in:    "hello\r\nworld",
			width: 20,
			want:  []string{"hello world"},
		},
		{
			name:  "paragraph break is not preserved",
			in:    "one two\n\nthree four",
			width: 9,
			want:  []string{"one two", "three", "four"},
		},
		{
			name:  "trailing newline adds no line",
			in:    "a b\n",
			width: 3,
			want:  []string{"a b"},
		},
		{
			name:  "non-breaking space separates words",
			in:    "10\u00a0km",
			width: 2,
			want:  []string{"10", "km"},
		},
		{
			name:  "ideographic space separates words",
			in:    "世界\u3000平和",
			width: 2,
			want:  []string{"世界", "平和"},
		},
		{
			name:  "zero-width space does not separate words",
			in:    "ab\u200bcd",
			width: 2,
			want:  []string{"ab\u200bcd"},
		},

		// Width counts runes.
		{
			name:  "accented letters count once",
			in:    "éé éé",
			width: 5,
			want:  []string{"éé éé"},
		},
		{
			name:  "multibyte words wrap by runes",
			in:    "αβγ δεζ ηθι",
			width: 7,
			want:  []string{"αβγ δεζ", "ηθι"},
		},
		{
			name:  "wide characters count once",
			in:    "世界 你好",
			width: 5,
			want:  []string{"世界 你好"},
		},
		{
			name:  "emoji count once",
			in:    "🙂🙂 🙂🙂",
			width: 4,
			want:  []string{"🙂🙂", "🙂🙂"},
		},
		{
			name:  "combining accent counts separately",
			in:    "e\u0301 a",
			width: 3,
			want:  []string{"e\u0301", "a"},
		},
		{
			name:  "invalid UTF-8 bytes are kept and count once each",
			in:    "\xff\xfe ab",
			width: 5,
			want:  []string{"\xff\xfe ab"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Wrap(tt.in, tt.width)
			if !slices.Equal(got, tt.want) || (got == nil) != (tt.want == nil) {
				t.Errorf("Wrap(%q, %d) = %#v, want %#v", tt.in, tt.width, got, tt.want)
			}
		})
	}
}
