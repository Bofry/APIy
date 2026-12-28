package runtime

import (
	"strings"
	"testing"
	"time"
)

var (
	t_parseDurationTests = []struct {
		in   string
		want time.Duration
	}{
		// simple
		{"0", 0},
		{"5s", 5 * Second},
		{"30s", 30 * Second},
		{"1478s", 1478 * Second},
		// sign
		{"-5s", -5 * Second},
		{"+5s", 5 * Second},
		{"-0", 0},
		{"+0", 0},
		// decimal
		{"5.0s", 5 * Second},
		{"5.6s", 5*Second + 600*Millisecond},
		{"5.s", 5 * Second},
		{".5s", 500 * Millisecond},
		{"1.0s", 1 * Second},
		{"1.00s", 1 * Second},
		{"1.004s", 1*Second + 4*Millisecond},
		{"1.0040s", 1*Second + 4*Millisecond},
		{"100.00100s", 100*Second + 1*Millisecond},
		// different units
		{"10ns", 10 * Nanosecond},
		{"11us", 11 * Microsecond},
		{"12µs", 12 * Microsecond}, // U+00B5
		{"12μs", 12 * Microsecond}, // U+03BC
		{"13ms", 13 * Millisecond},
		{"14s", 14 * Second},
		{"15m", 15 * Minute},
		{"16h", 16 * Hour},
		// composite durations
		{"3h30m", 3*Hour + 30*Minute},
		{"10.5s4m", 4*Minute + 10*Second + 500*Millisecond},
		{"-2m3.4s", -(2*Minute + 3*Second + 400*Millisecond)},
		{"1h2m3s4ms5us6ns", 1*Hour + 2*Minute + 3*Second + 4*Millisecond + 5*Microsecond + 6*Nanosecond},
		{"39h9m14.425s", 39*Hour + 9*Minute + 14*Second + 425*Millisecond},
		// large value
		{"52763797000ns", 52763797000 * Nanosecond},
		// more than 9 digits after decimal point, see https://golang.org/issue/6617
		{"0.3333333333333333333h", 20 * Minute},
		// 9007199254740993 = 1<<53+1 cannot be stored precisely in a float64
		{"9007199254740993ns", (1<<53 + 1) * Nanosecond},
		// largest duration that can be represented by int64 in nanoseconds
		{"9223372036854775807ns", (1<<63 - 1) * Nanosecond},
		{"9223372036854775.807us", (1<<63 - 1) * Nanosecond},
		{"9223372036s854ms775us807ns", (1<<63 - 1) * Nanosecond},
		{"-9223372036854775808ns", -1 << 63 * Nanosecond},
		{"-9223372036854775.808us", -1 << 63 * Nanosecond},
		{"-9223372036s854ms775us808ns", -1 << 63 * Nanosecond},
		// largest negative value
		{"-9223372036854775808ns", -1 << 63 * Nanosecond},
		// largest negative round trip value, see https://golang.org/issue/48629
		{"-2562047h47m16.854775808s", -1 << 63 * Nanosecond},
		// huge string; issue 15011.
		{"0.100000000000000000000h", 6 * Minute},
		// This value tests the first overflow check in leadingFraction.
		{"0.830103483285477580700h", 49*Minute + 48*Second + 372539827*Nanosecond},
	}

	t_parseDurationErrorTests = []struct {
		in     string
		expect string
	}{
		// invalid
		{"", `""`},
		{"3", `"3"`},
		{"-", `"-"`},
		{"s", `"s"`},
		{".", `"."`},
		{"-.", `"-."`},
		{".s", `".s"`},
		{"+.s", `"+.s"`},
		// {"1d", `"1d"`},
		{"\x85\x85", `"\x85\x85"`},
		{"\xffff", `"\xffff"`},
		{"hello \xffff world", `"hello \xffff world"`},
		{"\uFFFD", `"\xef\xbf\xbd"`},                                             // utf8.RuneError
		{"\uFFFD hello \uFFFD world", `"\xef\xbf\xbd hello \xef\xbf\xbd world"`}, // utf8.RuneError
		// overflow
		{"9223372036854775810ns", `"9223372036854775810ns"`},
		{"9223372036854775808ns", `"9223372036854775808ns"`},
		{"-9223372036854775809ns", `"-9223372036854775809ns"`},
		{"9223372036854776us", `"9223372036854776us"`},
		{"3000000h", `"3000000h"`},
		{"9223372036854775.808us", `"9223372036854775.808us"`},
		{"9223372036854ms775us808ns", `"9223372036854ms775us808ns"`},
	}
)

func TestParseDuration(t *testing.T) {
	for i, tc := range t_parseDurationTests {

		t.Logf("testcase %d: %s", i, tc.in)

		d, err := parseDuration(tc.in)
		if err != nil || d != tc.want {
			t.Errorf("ParseDuration(%q) = %v, %v, want %v, nil", tc.in, d, err, tc.want)
		}
	}
}

func TestParseDurationErrors(t *testing.T) {
	for i, tc := range t_parseDurationErrorTests {

		t.Logf("testcase %d: %s", i, tc.in)

		// time.ParseDuration()
		_, err := parseDuration(tc.in)
		if err == nil {
			t.Errorf("ParseDuration(%q) = _, nil, want _, non-nil", tc.in)
		} else if !strings.Contains(err.Error(), tc.expect) {
			t.Errorf("ParseDuration(%q) = _, %q, error does not contain %q", tc.in, err, tc.expect)
		}
	}
}
