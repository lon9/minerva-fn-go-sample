package fn

import "strconv"

// Ordinal returns n in decimal followed by its English ordinal suffix, such as
// "1st", "12th" or "-3rd".
//
// A number ending in 11, 12 or 13 takes "th". Otherwise a last digit of 1, 2
// or 3 takes "st", "nd" or "rd", and every other number, 0 included, takes
// "th". A negative number keeps its minus sign and takes the suffix of its
// absolute value.
func Ordinal(n int) string {
	// The remainder is taken before the sign is dropped, because -math.MinInt
	// overflows.
	last := n % 100
	if last < 0 {
		last = -last
	}

	suffix := "th"
	if last/10 != 1 {
		switch last % 10 {
		case 1:
			suffix = "st"
		case 2:
			suffix = "nd"
		case 3:
			suffix = "rd"
		}
	}
	return strconv.Itoa(n) + suffix
}
