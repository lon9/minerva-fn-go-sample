package fn

import (
	"math"
	"testing"
	"time"
)

func TestHumanize(t *testing.T) {
	const (
		ns  = time.Nanosecond
		us  = time.Microsecond
		ms  = time.Millisecond
		s   = time.Second
		m   = time.Minute
		h   = time.Hour
		day = 24 * time.Hour
	)
	tests := []struct {
		d    time.Duration
		want string
	}{
		// Zero and sub-second.
		{0, "0s"},
		{ns, "0s"},
		{999 * ns, "0s"},
		{us, "0s"},
		{ms, "0s"},
		{500 * ms, "0s"},
		{999 * ms, "0s"},
		{s - ns, "0s"},
		{-ns, "0s"},
		{-us, "0s"},
		{-ms, "0s"},
		{-500 * ms, "0s"},
		{-s + ns, "0s"},

		// Seconds.
		{s, "1s"},
		{2 * s, "2s"},
		{9 * s, "9s"},
		{10 * s, "10s"},
		{30 * s, "30s"},
		{45 * s, "45s"},
		{59 * s, "59s"},

		// Fractions of a second are dropped, never rounded up.
		{s + ns, "1s"},
		{s + 500*ms, "1s"},
		{s + 999*ms, "1s"},
		{2*s - ns, "1s"},
		{59*s + 999*ms, "59s"},
		{m - ns, "59s"},
		{m + 999*ms, "1m"},
		{h - ns, "59m 59s"},
		{h + ms, "1h"},
		{day - ns, "23h 59m 59s"},
		{day + 999*us, "1d"},

		// Minutes.
		{m, "1m"},
		{m + s, "1m 1s"},
		{m + 30*s, "1m 30s"},
		{m + 59*s, "1m 59s"},
		{2 * m, "2m"},
		{5 * m, "5m"},
		{10*m + 10*s, "10m 10s"},
		{15 * m, "15m"},
		{30 * m, "30m"},
		{45*m + 15*s, "45m 15s"},
		{59 * m, "59m"},
		{59*m + 59*s, "59m 59s"},
		{60 * s, "1m"},
		{61 * s, "1m 1s"},
		{90 * s, "1m 30s"},
		{119 * s, "1m 59s"},
		{120 * s, "2m"},

		// Hours.
		{h, "1h"},
		{h + s, "1h 1s"},
		{h + 59*s, "1h 59s"},
		{h + m, "1h 1m"},
		{h + m + s, "1h 1m 1s"},
		{h + 30*m, "1h 30m"},
		{2 * h, "2h"},
		{2*h + 5*m, "2h 5m"},
		{2*h + 5*s, "2h 5s"},
		{2*h + 5*m + 9*s, "2h 5m 9s"},
		{3*h + 45*m, "3h 45m"},
		{10 * h, "10h"},
		{12*h + 34*m + 56*s, "12h 34m 56s"},
		{20*h + 20*m + 20*s, "20h 20m 20s"},
		{23 * h, "23h"},
		{23*h + 59*m, "23h 59m"},
		{23*h + 59*m + 59*s, "23h 59m 59s"},
		{60 * m, "1h"},
		{90 * m, "1h 30m"},
		{125 * m, "2h 5m"},
		{3600 * s, "1h"},
		{3601 * s, "1h 1s"},
		{3661 * s, "1h 1m 1s"},

		// Days, including every combination of zero and non-zero units.
		{day, "1d"},
		{day + s, "1d 1s"},
		{day + m, "1d 1m"},
		{day + m + s, "1d 1m 1s"},
		{day + h, "1d 1h"},
		{day + h + s, "1d 1h 1s"},
		{day + h + m, "1d 1h 1m"},
		{day + h + m + s, "1d 1h 1m 1s"},
		{day + 23*h + 59*m + 59*s, "1d 23h 59m 59s"},
		{2 * day, "2d"},
		{2*day + 12*h, "2d 12h"},
		{3*day + 4*h + 5*m + 6*s, "3d 4h 5m 6s"},
		{7 * day, "7d"},
		{10*day + 10*m, "10d 10m"},
		{30 * day, "30d"},
		{100*day + 100*s, "100d 1m 40s"},
		{365 * day, "365d"},
		{366 * day, "366d"},
		{1000 * day, "1000d"},
		{36500*day + 23*h, "36500d 23h"},
		{24 * h, "1d"},
		{25 * h, "1d 1h"},
		{48 * h, "2d"},
		{100 * h, "4d 4h"},
		{1440 * m, "1d"},
		{86400 * s, "1d"},
		{86401 * s, "1d 1s"},
		{90061 * s, "1d 1h 1m 1s"},

		// Each side of a unit boundary, and larger mixed values.
		{3 * s, "3s"},
		{58 * s, "58s"},
		{m + 2*s, "1m 2s"},
		{3 * m, "3m"},
		{58*m + 1*s, "58m 1s"},
		{h - s, "59m 59s"},
		{h - m, "59m"},
		{h + 2*m, "1h 2m"},
		{11*h + 11*s, "11h 11s"},
		{day - s, "23h 59m 59s"},
		{day - m, "23h 59m"},
		{day - h, "23h"},
		{2*day - s, "1d 23h 59m 59s"},
		{2*day + s, "2d 1s"},
		{5*day + 5*h, "5d 5h"},
		{6*day + 7*m + 8*s, "6d 7m 8s"},
		{14*day + 3*h + 2*s, "14d 3h 2s"},
		{99*day + 23*h + 59*m + 59*s, "99d 23h 59m 59s"},
		{90*m + 90*s, "1h 31m 30s"},
		{36*h + 90*m, "1d 13h 30m"},
		{-3 * s, "-3s"},
		{-60 * s, "-1m"},
		{-90 * m, "-1h 30m"},
		{-h - 999*ms, "-1h"},
		{-day + s, "-23h 59m 59s"},
		{-2*day - 2*s, "-2d 2s"},
		{-100 * h, "-4d 4h"},

		// Negative durations.
		{-s, "-1s"},
		{-s - ns, "-1s"},
		{-s - 999*ms, "-1s"},
		{-2 * s, "-2s"},
		{-59 * s, "-59s"},
		{-m, "-1m"},
		{-m - 30*s, "-1m 30s"},
		{-59*m - 59*s, "-59m 59s"},
		{-h, "-1h"},
		{-h - s, "-1h 1s"},
		{-2*h - 5*m, "-2h 5m"},
		{-2*h - 5*m - 9*s, "-2h 5m 9s"},
		{-23*h - 59*m - 59*s, "-23h 59m 59s"},
		{-day, "-1d"},
		{-day - m, "-1d 1m"},
		{-day - h - m - s, "-1d 1h 1m 1s"},
		{-365 * day, "-365d"},

		// The limits of time.Duration, about 292 years each way.
		{math.MaxInt64, "106751d 23h 47m 16s"},
		{math.MaxInt64 - time.Duration(s), "106751d 23h 47m 15s"},
		{math.MinInt64, "-106751d 23h 47m 16s"},
		{math.MinInt64 + 1, "-106751d 23h 47m 16s"},
		{math.MinInt64 + time.Duration(s), "-106751d 23h 47m 15s"},

		// Values as parsed from text.
		{1500 * ms, "1s"},
		{2500 * ms, "2s"},
		{61000 * ms, "1m 1s"},
		{1000000 * us, "1s"},
		{1000000000 * ns, "1s"},
		{1000000 * s, "11d 13h 46m 40s"},
		{123456 * s, "1d 10h 17m 36s"},
		{1000000000 * s, "11574d 1h 46m 40s"},
	}
	for _, tt := range tests {
		if got := Humanize(tt.d); got != tt.want {
			t.Errorf("Humanize(%d ns) = %q, want %q", int64(tt.d), got, tt.want)
		}
	}
}
