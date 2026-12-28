package fn

import (
	"fmt"
	"strings"
)

// romanSymbols holds the numeral symbols and subtractive pairs, largest first.
var romanSymbols = []struct {
	value  int
	symbol string
}{
	{1000, "M"}, {900, "CM"}, {500, "D"}, {400, "CD"},
	{100, "C"}, {90, "XC"}, {50, "L"}, {40, "XL"},
	{10, "X"}, {9, "IX"}, {5, "V"}, {4, "IV"}, {1, "I"},
}

// Roman returns n as an upper case Roman numeral. It returns an error if n is
// not in the range 1 to 3999.
func Roman(n int) (string, error) {
	if n < 1 || n > 3999 {
		return "", fmt.Errorf("roman: %d is not in the range 1 to 3999", n)
	}
	var b strings.Builder
	for _, s := range romanSymbols {
		for n >= s.value {
			b.WriteString(s.symbol)
			n -= s.value
		}
	}
	return b.String(), nil
}

// ParseRoman returns the value of the Roman numeral s, from 1 to 3999.
//
// Only the canonical form, as written by Roman, is accepted. Non-canonical
// forms such as "IIII" or "IM", lower or mixed case, surrounding white space
// and the empty string are errors.
func ParseRoman(s string) (int, error) {
	n, rest := 0, s
	for _, sym := range romanSymbols {
		for strings.HasPrefix(rest, sym.symbol) {
			n += sym.value
			rest = rest[len(sym.symbol):]
		}
	}
	// Writing n again rejects repetitions that the loop above lets through.
	if canonical, err := Roman(n); err != nil || canonical != s {
		return 0, fmt.Errorf("roman: %q is not a canonical numeral from I to MMMCMXCIX", s)
	}
	return n, nil
}
