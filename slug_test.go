package fn

import (
	"strings"
	"testing"
)

func TestSlug(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		// Empty input and input without any word.
		{name: "empty", in: "", want: ""},
		{name: "one space", in: " ", want: ""},
		{name: "many spaces", in: "     ", want: ""},
		{name: "one hyphen", in: "-", want: ""},
		{name: "many hyphens", in: "-----", want: ""},
		{name: "one underscore", in: "_", want: ""},
		{name: "punctuation only", in: "!?.,;:", want: ""},
		{name: "symbols only", in: "@#$%^&*+=", want: ""},
		{name: "brackets only", in: "()[]{}<>", want: ""},
		{name: "white space only", in: " \t\r\n\v\f", want: ""},
		{name: "non-ASCII only", in: "日本語", want: ""},
		{name: "emoji only", in: "🎉🚀", want: ""},

		// Single words and letter case.
		{name: "one lower letter", in: "a", want: "a"},
		{name: "one upper letter", in: "A", want: "a"},
		{name: "lower word", in: "hello", want: "hello"},
		{name: "upper word", in: "HELLO", want: "hello"},
		{name: "title word", in: "Hello", want: "hello"},
		{name: "mixed case word", in: "hELLo", want: "hello"},
		{name: "camel case is one word", in: "helloWorld", want: "helloworld"},
		{
			name: "whole lower alphabet",
			in:   "abcdefghijklmnopqrstuvwxyz",
			want: "abcdefghijklmnopqrstuvwxyz",
		},
		{
			name: "whole upper alphabet",
			in:   "ABCDEFGHIJKLMNOPQRSTUVWXYZ",
			want: "abcdefghijklmnopqrstuvwxyz",
		},

		// Digits belong to words.
		{name: "one digit", in: "7", want: "7"},
		{name: "all digits", in: "0123456789", want: "0123456789"},
		{name: "letters then digits", in: "go123", want: "go123"},
		{name: "digits then letters", in: "3D", want: "3d"},
		{name: "digits between words", in: "top 10 tips", want: "top-10-tips"},
		{name: "version number", in: "v1.2.3", want: "v1-2-3"},
		{name: "date", in: "2026-12-28", want: "2026-12-28"},
		{name: "decimal number", in: "3.14", want: "3-14"},
		{name: "thousands separator", in: "1,000", want: "1-000"},
		{name: "negative number", in: "-5", want: "5"},

		// The characters next to the accepted ASCII ranges.
		{name: "slash before zero", in: "a/b", want: "a-b"},
		{name: "colon after nine", in: "a:b", want: "a-b"},
		{name: "at before upper A", in: "a@b", want: "a-b"},
		{name: "bracket after upper Z", in: "a[b", want: "a-b"},
		{name: "backquote before lower a", in: "a`b", want: "a-b"},
		{name: "brace after lower z", in: "a{b", want: "a-b"},

		// Separators between words.
		{name: "space", in: "hello world", want: "hello-world"},
		{name: "hyphen", in: "hello-world", want: "hello-world"},
		{name: "underscore", in: "hello_world", want: "hello-world"},
		{name: "dot", in: "hello.world", want: "hello-world"},
		{name: "comma", in: "hello,world", want: "hello-world"},
		{name: "slash", in: "hello/world", want: "hello-world"},
		{name: "backslash", in: `hello\world`, want: "hello-world"},
		{name: "plus", in: "hello+world", want: "hello-world"},
		{name: "equals sign", in: "hello=world", want: "hello-world"},
		{name: "pipe", in: "hello|world", want: "hello-world"},
		{name: "tilde", in: "hello~world", want: "hello-world"},
		{name: "semicolon", in: "hello;world", want: "hello-world"},
		{name: "number sign", in: "hello#world", want: "hello-world"},
		{name: "asterisk", in: "hello*world", want: "hello-world"},
		{name: "ampersand is not spelled out", in: "salt & pepper", want: "salt-pepper"},
		{name: "percent is not spelled out", in: "100% sure", want: "100-sure"},
		{name: "apostrophe splits", in: "don't stop", want: "don-t-stop"},
		{name: "double quotes", in: `say "hi" now`, want: "say-hi-now"},
		{name: "tab", in: "hello\tworld", want: "hello-world"},
		{name: "newline", in: "hello\nworld", want: "hello-world"},
		{name: "windows newline", in: "hello\r\nworld", want: "hello-world"},
		{name: "NUL byte", in: "hello\x00world", want: "hello-world"},
		{name: "delete character", in: "hello\x7fworld", want: "hello-world"},

		// Repeated separators collapse into one hyphen.
		{name: "two spaces", in: "hello  world", want: "hello-world"},
		{name: "two hyphens", in: "hello--world", want: "hello-world"},
		{name: "spaced hyphen", in: "hello - world", want: "hello-world"},
		{name: "mixed run", in: "hello -_.,!? world", want: "hello-world"},
		{name: "several runs", in: "a  b--c__d..e", want: "a-b-c-d-e"},

		// Leading and trailing separators are dropped.
		{name: "leading space", in: " hello", want: "hello"},
		{name: "trailing space", in: "hello ", want: "hello"},
		{name: "surrounding spaces", in: "  hello  ", want: "hello"},
		{name: "leading hyphens", in: "--hello", want: "hello"},
		{name: "trailing hyphens", in: "hello--", want: "hello"},
		{name: "surrounding punctuation", in: "...hello, world!!!", want: "hello-world"},
		{name: "surrounding newlines", in: "\nhello\n", want: "hello"},
		{name: "parenthesised", in: "(draft)", want: "draft"},

		// Non-ASCII characters separate words and are not transliterated.
		{name: "trailing accent", in: "café", want: "caf"},
		{name: "leading accent", in: "Émile", want: "mile"},
		{name: "inner accent", in: "naïve", want: "na-ve"},
		{name: "combining accent", in: "cafe\u0301 ole", want: "cafe-ole"},
		{name: "sharp s", in: "straße", want: "stra-e"},
		{name: "ligature", in: "\ufb01le", want: "le"},
		{name: "Greek between words", in: "alpha αβγ beta", want: "alpha-beta"},
		{name: "Cyrillic before word", in: "Привет world", want: "world"},
		{name: "CJK between letters", in: "a中b", want: "a-b"},
		{name: "emoji between words", in: "go🚀fast", want: "go-fast"},
		{name: "en dash", in: "1999–2000", want: "1999-2000"},
		{name: "em dash", in: "wait—what", want: "wait-what"},
		{name: "curly apostrophe", in: "it’s", want: "it-s"},
		{name: "non-breaking space", in: "a\u00a0b", want: "a-b"},
		{name: "zero width space", in: "a\u200bb", want: "a-b"},
		{name: "byte order mark", in: "\ufeffhello", want: "hello"},
		{name: "full-width letters", in: "ＡＢＣ abc", want: "abc"},
		{name: "full-width digits", in: "１２３ 456", want: "456"},
		{name: "Arabic-Indic digits", in: "١٢٣ 456", want: "456"},
		// Unicode lower-casing would turn these two into ASCII letters.
		{name: "Kelvin sign", in: "5\u212a run", want: "5-run"},
		{name: "dotted capital I", in: "İstanbul", want: "stanbul"},

		// Invalid UTF-8 separates words like any other non-ASCII input.
		{name: "lone invalid byte", in: "\xff", want: ""},
		{name: "invalid byte between letters", in: "a\xffb", want: "a-b"},
		{name: "several invalid bytes", in: "a\xff\xfe\xfdb", want: "a-b"},
		{name: "truncated rune", in: "abc\xe6\x97", want: "abc"},

		// Realistic titles.
		{name: "greeting", in: "Hello, World!", want: "hello-world"},
		{
			name: "article title",
			in:   "10 Things You Didn't Know About Go",
			want: "10-things-you-didn-t-know-about-go",
		},
		{name: "file name", in: "My Report (final).PDF", want: "my-report-final-pdf"},
		{name: "path", in: "/var/log/app.log", want: "var-log-app-log"},
		{name: "email address", in: "Jane.Doe@example.com", want: "jane-doe-example-com"},
		{name: "URL", in: "https://example.com/a?b=1", want: "https-example-com-a-b-1"},
		{name: "HTML", in: "<b>Bold</b>", want: "b-bold-b"},
		{name: "already a slug", in: "already-a-slug-2", want: "already-a-slug-2"},

		// Long input is not truncated.
		{
			name: "long word",
			in:   strings.Repeat("A", 1000),
			want: strings.Repeat("a", 1000),
		},
		{
			name: "many words",
			in:   strings.Repeat("Go! ", 500),
			want: strings.Repeat("go-", 499) + "go",
		},
		{name: "long separator run", in: "a" + strings.Repeat(" ", 1000) + "b", want: "a-b"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Slug(tt.in)
			if got != tt.want {
				t.Errorf("Slug(%q) = %q, want %q", tt.in, got, tt.want)
			}
			// A slug is its own slug.
			if again := Slug(got); again != got {
				t.Errorf("Slug(%q) = %q, want it unchanged", got, again)
			}
		})
	}
}
