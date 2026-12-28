package fn

import (
	"math"
	"strings"
	"testing"
)

// romanPairs are checked in both directions.
var romanPairs = []struct {
	n int
	s string
}{
	// Lower limit and the first numbers.
	{1, "I"},
	{2, "II"},
	{3, "III"},
	{4, "IV"},
	{5, "V"},
	{6, "VI"},
	{7, "VII"},
	{8, "VIII"},
	{9, "IX"},
	{10, "X"},
	{11, "XI"},
	{12, "XII"},
	{13, "XIII"},
	{14, "XIV"},
	{15, "XV"},
	{16, "XVI"},
	{17, "XVII"},
	{18, "XVIII"},
	{19, "XIX"},
	{20, "XX"},
	{21, "XXI"},
	{24, "XXIV"},
	{29, "XXIX"},
	{30, "XXX"},
	{31, "XXXI"},
	// Around each subtractive pair and symbol.
	{39, "XXXIX"},
	{40, "XL"},
	{41, "XLI"},
	{44, "XLIV"},
	{45, "XLV"},
	{49, "XLIX"},
	{50, "L"},
	{51, "LI"},
	{60, "LX"},
	{70, "LXX"},
	{80, "LXXX"},
	{88, "LXXXVIII"},
	{89, "LXXXIX"},
	{90, "XC"},
	{91, "XCI"},
	{94, "XCIV"},
	{99, "XCIX"},
	{100, "C"},
	{101, "CI"},
	{104, "CIV"},
	{109, "CIX"},
	{140, "CXL"},
	{149, "CXLIX"},
	{190, "CXC"},
	{199, "CXCIX"},
	{200, "CC"},
	{300, "CCC"},
	{388, "CCCLXXXVIII"},
	{399, "CCCXCIX"},
	{400, "CD"},
	{401, "CDI"},
	{444, "CDXLIV"},
	{449, "CDXLIX"},
	{490, "CDXC"},
	{499, "CDXCIX"},
	{500, "D"},
	{501, "DI"},
	{600, "DC"},
	{700, "DCC"},
	{800, "DCCC"},
	{888, "DCCCLXXXVIII"},
	{890, "DCCCXC"},
	{899, "DCCCXCIX"},
	{900, "CM"},
	{901, "CMI"},
	{944, "CMXLIV"},
	{949, "CMXLIX"},
	{990, "CMXC"},
	{999, "CMXCIX"},
	// Thousands.
	{1000, "M"},
	{1001, "MI"},
	{1004, "MIV"},
	{1009, "MIX"},
	{1040, "MXL"},
	{1090, "MXC"},
	{1400, "MCD"},
	{1444, "MCDXLIV"},
	{1453, "MCDLIII"},
	{1492, "MCDXCII"},
	{1666, "MDCLXVI"},
	{1776, "MDCCLXXVI"},
	{1900, "MCM"},
	{1954, "MCMLIV"},
	{1984, "MCMLXXXIV"},
	{1990, "MCMXC"},
	{1999, "MCMXCIX"},
	{2000, "MM"},
	{2001, "MMI"},
	{2014, "MMXIV"},
	{2024, "MMXXIV"},
	{2026, "MMXXVI"},
	{2421, "MMCDXXI"},
	{2999, "MMCMXCIX"},
	{3000, "MMM"},
	{3001, "MMMI"},
	{3549, "MMMDXLIX"},
	// The longest numeral and the upper limit.
	{3888, "MMMDCCCLXXXVIII"},
	{3900, "MMMCM"},
	{3998, "MMMCMXCVIII"},
	{3999, "MMMCMXCIX"},
}

func TestRoman(t *testing.T) {
	for _, tc := range romanPairs {
		got, err := Roman(tc.n)
		if err != nil || got != tc.s {
			t.Errorf("Roman(%d) = %q, %v; want %q, nil", tc.n, got, err, tc.s)
		}
	}
}

func TestParseRoman(t *testing.T) {
	for _, tc := range romanPairs {
		got, err := ParseRoman(tc.s)
		if err != nil || got != tc.n {
			t.Errorf("ParseRoman(%q) = %d, %v; want %d, nil", tc.s, got, err, tc.n)
		}
	}
}

func TestRomanOutOfRange(t *testing.T) {
	tests := []struct {
		name string
		n    int
	}{
		{"zero", 0},
		{"minus one", -1},
		{"negative in range by magnitude", -3999},
		{"just above the limit", 4000},
		{"two above the limit", 4001},
		{"large", 10000},
		{"smallest int", math.MinInt},
		{"largest int", math.MaxInt},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Roman(tc.n)
			if err == nil || got != "" {
				t.Errorf("Roman(%d) = %q, %v; want \"\" and an error", tc.n, got, err)
			}
		})
	}
}

func TestParseRomanInvalid(t *testing.T) {
	tests := []struct {
		name string
		s    string
	}{
		{"empty", ""},
		{"space only", " "},
		{"leading space", " X"},
		{"trailing space", "X "},
		{"inner space", "X I"},
		{"trailing newline", "X\n"},
		{"lower case", "xiv"},
		{"lower case single", "i"},
		{"mixed case", "Xiv"},
		{"arabic digits", "14"},
		{"digit suffix", "X1"},
		{"unknown letter", "A"},
		{"unknown suffix", "XIZ"},
		{"unknown prefix", "ZXI"},
		{"sign", "-X"},
		{"unicode numeral", "Ⅻ"},
		{"invalid UTF-8", "X\xff"},
		{"four I", "IIII"},
		{"four X", "XXXX"},
		{"four C", "CCCC"},
		{"four M", "MMMM"},
		{"above the limit", "MMMMI"},
		{"repeated V", "VV"},
		{"repeated L", "LL"},
		{"repeated D", "DD"},
		{"I before L", "IL"},
		{"I before C", "IC"},
		{"I before M", "IM"},
		{"V before X", "VX"},
		{"X before D", "XD"},
		{"X before M", "XM"},
		{"L before C", "LC"},
		{"D before M", "DM"},
		{"two subtracted", "IIV"},
		{"repeated IV", "IVIV"},
		{"repeated IX", "IXIX"},
		{"repeated CM", "CMCM"},
		{"IV then I", "IVI"},
		{"IX then I", "IXI"},
		{"IX then V", "IXV"},
		{"XC then X", "XCX"},
		{"CM then C", "CMC"},
		{"V then IV", "VIV"},
		{"D then CD", "DCD"},
		{"ascending order", "IXC"},
		{"smaller before larger", "IIX"},
		{"very long", strings.Repeat("M", 10000)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseRoman(tc.s)
			if err == nil || got != 0 {
				t.Errorf("ParseRoman(%q) = %d, %v; want 0 and an error", tc.s, got, err)
			}
		})
	}
}

func TestRomanRoundTrip(t *testing.T) {
	for n := 1; n <= 3999; n++ {
		s, err := Roman(n)
		if err != nil {
			t.Fatalf("Roman(%d): %v", n, err)
		}
		got, err := ParseRoman(s)
		if err != nil || got != n {
			t.Fatalf("ParseRoman(%q) = %d, %v; want %d, nil", s, got, err, n)
		}
	}
}
