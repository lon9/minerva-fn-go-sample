package fn

import (
	"strconv"
	"strings"
	"time"
)

// Humanize returns d as short text such as "2h 5m".
//
// The units are days ("d", always 24 hours), hours ("h"), minutes ("m") and
// seconds ("s"), written from the largest to the smallest and separated by
// single spaces. Days are the largest unit, so a year is "365d". Units whose
// value is zero are left out: one hour and five seconds is "1h 5s".
//
// Fractions of a second are dropped, not rounded: 1.9s is "1s". A duration
// shorter than one second in either direction, including zero, is "0s". Other
// negative durations have a single leading "-", as in "-2h 5m".
func Humanize(d time.Duration) string {
	// Dividing before negating avoids the overflow of -math.MinInt64.
	seconds := int64(d / time.Second)
	if seconds == 0 {
		return "0s"
	}
	sign := ""
	if seconds < 0 {
		sign, seconds = "-", -seconds
	}

	var parts []string
	for _, unit := range []struct {
		seconds int64
		suffix  string
	}{
		{24 * 60 * 60, "d"},
		{60 * 60, "h"},
		{60, "m"},
		{1, "s"},
	} {
		if n := seconds / unit.seconds; n > 0 {
			parts = append(parts, strconv.FormatInt(n, 10)+unit.suffix)
			seconds %= unit.seconds
		}
	}
	return sign + strings.Join(parts, " ")
}
