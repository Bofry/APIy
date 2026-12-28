package runtime

import (
	"errors"
	"time"
	"unicode/utf8"
)

const (
	minNanosecondInt  int64 = -1 << 63
	maxNanosecondInt  int64 = 1<<63 - 1
	minMicrosecondInt       = minNanosecondInt / int64(Microsecond)
	maxMicrosecondInt       = maxNanosecondInt / int64(Microsecond)
	minMillisecondInt       = minNanosecondInt / int64(Millisecond)
	maxMillisecondInt       = maxNanosecondInt / int64(Millisecond)
	minSecondInt            = minNanosecondInt / int64(Second)
	maxSecondInt            = maxNanosecondInt / int64(Second)
	minMinuteInt            = minNanosecondInt / int64(Minute)
	maxMinuteInt            = maxNanosecondInt / int64(Minute)
	minHourInt              = minNanosecondInt / int64(Hour)
	maxHourInt              = maxNanosecondInt / int64(Hour)
	minDayInt               = minNanosecondInt / int64(Day)
	maxDayInt               = maxNanosecondInt / int64(Day)
	minWeekInt              = minNanosecondInt / int64(Week)
	maxWeekInt              = maxNanosecondInt / int64(Week)

	minNanosecondFloat  float64 = -1 << 63
	maxNanosecondFloat  float64 = 1<<63 - 1
	minMicrosecondFloat         = minNanosecondFloat / float64(Microsecond)
	maxMicrosecondFloat         = maxNanosecondFloat / float64(Microsecond)
	minMillisecondFloat         = minNanosecondFloat / float64(Millisecond)
	maxMillisecondFloat         = maxNanosecondFloat / float64(Millisecond)
	minSecondFloat              = minNanosecondFloat / float64(Second)
	maxSecondFloat              = maxNanosecondFloat / float64(Second)
	minMinuteFloat              = minNanosecondFloat / float64(Minute)
	maxMinuteFloat              = maxNanosecondFloat / float64(Minute)
	minHourFloat                = minNanosecondFloat / float64(Hour)
	maxHourFloat                = maxNanosecondFloat / float64(Hour)
	minDayFloat                 = minNanosecondFloat / float64(Day)
	maxDayFloat                 = maxNanosecondFloat / float64(Day)
	minWeekFloat                = minNanosecondFloat / float64(Week)
	maxWeekFloat                = maxNanosecondFloat / float64(Week)
)

func int64ToDuration(v int64, prec time.Duration) (time.Duration, error) {
	switch prec {
	case Nanosecond:
		return time.Duration(v), nil
	case Microsecond:
		if v < minMicrosecondInt || v > maxMicrosecondInt {
			return 0, errors.New("out of range")
		}
		return time.Duration(v * int64(prec)), nil
	case Millisecond:
		if v < minMillisecondInt || v > maxMillisecondInt {
			return 0, errors.New("out of range")
		}
		return time.Duration(v * int64(prec)), nil
	case Second:
		if v < minSecondInt || v > maxSecondInt {
			return 0, errors.New("out of range")
		}
		return time.Duration(v * int64(prec)), nil
	case Minute:
		if v < minMinuteInt || v > maxMinuteInt {
			return 0, errors.New("out of range")
		}
		return time.Duration(v * int64(prec)), nil
	case Hour:
		if v < minHourInt || v > maxHourInt {
			return 0, errors.New("out of range")
		}
		return time.Duration(v * int64(prec)), nil
	case Day:
		if v < minDayInt || v > maxDayInt {
			return 0, errors.New("out of range")
		}
		return time.Duration(v * int64(prec)), nil
	case Week:
		if v < minWeekInt || v > maxWeekInt {
			return 0, errors.New("out of range")
		}
		return time.Duration(v * int64(prec)), nil
	}
	return 0, errors.New("invalid operation")
}

func uint64ToDuration(v uint64, prec time.Duration) (time.Duration, error) {
	switch prec {
	case Nanosecond:
		if v > uint64(maxNanosecondInt) {
			return 0, errors.New("out of range")
		}
		return time.Duration(v), nil
	case Microsecond:
		if v > uint64(maxMicrosecondInt) {
			return 0, errors.New("out of range")
		}
		return time.Duration(v * uint64(prec)), nil
	case Millisecond:
		if v > uint64(maxMillisecondInt) {
			return 0, errors.New("out of range")
		}
		return time.Duration(v * uint64(prec)), nil
	case Second:
		if v > uint64(maxSecondInt) {
			return 0, errors.New("out of range")
		}
		return time.Duration(v * uint64(prec)), nil
	case Minute:
		if v > uint64(maxMinuteInt) {
			return 0, errors.New("out of range")
		}
		return time.Duration(v * uint64(prec)), nil
	case Hour:
		if v > uint64(maxHourInt) {
			return 0, errors.New("out of range")
		}
		return time.Duration(v * uint64(prec)), nil
	case Day:
		if v > uint64(maxDayInt) {
			return 0, errors.New("out of range")
		}
		return time.Duration(v * uint64(prec)), nil
	case Week:
		if v > uint64(maxWeekInt) {
			return 0, errors.New("out of range")
		}
		return time.Duration(v * uint64(prec)), nil
	}
	return 0, errors.New("invalid operation")
}

func float64ToDuration(v float64, prec time.Duration) (time.Duration, error) {
	switch prec {
	case Nanosecond:
		if v < minNanosecondFloat || v > maxNanosecondFloat {
			return 0, errors.New("out of range")
		}
		return time.Duration(v), nil
	case Microsecond:
		if v < minMicrosecondFloat || v > maxMicrosecondFloat {
			return 0, errors.New("out of range")
		}
		return time.Duration(v * float64(prec)), nil
	case Millisecond:
		if v < minMillisecondFloat || v > maxMillisecondFloat {
			return 0, errors.New("out of range")
		}
		return time.Duration(v * float64(prec)), nil
	case Second:
		if v < minSecondFloat || v > maxSecondFloat {
			return 0, errors.New("out of range")
		}
		return time.Duration(v * float64(prec)), nil
	case Minute:
		if v < minMinuteFloat || v > maxMinuteFloat {
			return 0, errors.New("out of range")
		}
		return time.Duration(v * float64(prec)), nil
	case Hour:
		if v < minHourFloat || v > maxHourFloat {
			return 0, errors.New("out of range")
		}
		return time.Duration(v * float64(prec)), nil
	case Day:
		if v < minDayFloat || v > maxDayFloat {
			return 0, errors.New("out of range")
		}
		return time.Duration(v * float64(prec)), nil
	case Week:
		if v < minWeekFloat || v > maxWeekFloat {
			return 0, errors.New("out of range")
		}
		return time.Duration(v * float64(prec)), nil
	}
	return 0, errors.New("invalid operation")
}

var (
	_DurationUnitMap = map[string]uint64{
		"w":            uint64(Week),
		"week":         uint64(Week),
		"weeks":        uint64(Week),
		"d":            uint64(Day),
		"day":          uint64(Day),
		"days":         uint64(Day),
		"h":            uint64(Hour),
		"hr":           uint64(Hour),
		"hrs":          uint64(Hour),
		"hour":         uint64(Hour),
		"hours":        uint64(Hour),
		"m":            uint64(Minute),
		"min":          uint64(Minute),
		"mins":         uint64(Minute),
		"minute":       uint64(Minute),
		"minutes":      uint64(Minute),
		"s":            uint64(Second),
		"sec":          uint64(Second),
		"secs":         uint64(Second),
		"second":       uint64(Second),
		"seconds":      uint64(Second),
		"ms":           uint64(Millisecond),
		"msec":         uint64(Millisecond),
		"msecs":        uint64(Millisecond),
		"millisecond":  uint64(Millisecond),
		"milliseconds": uint64(Millisecond),
		"us":           uint64(Microsecond),
		"usec":         uint64(Microsecond),
		"usecs":        uint64(Microsecond),
		"µs":           uint64(Microsecond), // U+00B5 = micro symbol
		"µsec":         uint64(Microsecond), // U+00B5 = micro symbol
		"µsecs":        uint64(Microsecond), // U+00B5 = micro symbol
		"μs":           uint64(Microsecond), // U+03BC = Greek letter mu
		"μsec":         uint64(Microsecond), // U+03BC = Greek letter mu
		"μsecs":        uint64(Microsecond), // U+03BC = Greek letter mu
		"microsecond":  uint64(Microsecond),
		"microseconds": uint64(Microsecond),
		"ns":           uint64(Nanosecond),
		"nsec":         uint64(Nanosecond),
		"nsecs":        uint64(Nanosecond),
		"nanosecond":   uint64(Nanosecond),
		"nanoseconds":  uint64(Nanosecond),
	}
)

const (
	lowerhex = "0123456789abcdef"
)

func quote(s string) string {
	buf := make([]byte, 1, len(s)+2) // slice will be at least len(s) + quotes
	buf[0] = '"'
	for i, c := range s {
		if c >= utf8.RuneSelf || c < ' ' {
			// This means you are asking us to parse a time.Duration or
			// time.Location with unprintable or non-ASCII characters in it.
			// We don't expect to hit this case very often. We could try to
			// reproduce strconv.Quote's behavior with full fidelity but
			// given how rarely we expect to hit these edge cases, speed and
			// conciseness are better.
			var width int
			if c == utf8.RuneError {
				width = 1
				if i+2 < len(s) && s[i:i+3] == string(utf8.RuneError) {
					width = 3
				}
			} else {
				width = len(string(c))
			}
			for j := 0; j < width; j++ {
				buf = append(buf, `\x`...)
				buf = append(buf, lowerhex[s[i+j]>>4])
				buf = append(buf, lowerhex[s[i+j]&0xF])
			}
		} else {
			if c == '"' || c == '\\' {
				buf = append(buf, '\\')
			}
			buf = append(buf, byte(c))
		}
	}
	buf = append(buf, '"')
	return string(buf)
}

func stringTrimLeftWhiteSpace(s string) string {
	if s == "" {
		return s
	}
	i := 0
	for ; i < len(s); i++ {
		if s[i] != ' ' {
			break
		}
	}
	if i == 0 {
		return s
	}
	return s[i:]
}

func stringTrimRightWhiteSpace(s string) string {
	if s == "" {
		return s
	}
	last := len(s) - 1
	i := last
	for ; i >= 0; i-- {
		if s[i] != ' ' {
			break
		}
	}
	if i == last {
		return s
	}
	return s[:i+1]
}

// leadingInt consumes the leading [0-9]* from s.
func leadingInt[bytes []byte | string](s bytes) (x uint64, rem bytes, err error) {
	i := 0
	for ; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			break
		}
		if x > 1<<63/10 {
			// overflow
			return 0, rem, errors.New("bad duration")
		}
		x = x*10 + uint64(c) - '0'
		if x > 1<<63 {
			// overflow
			return 0, rem, errors.New("bad duration")
		}
	}
	return x, s[i:], nil
}

func leadingFraction(s string) (x uint64, scale float64, rem string) {
	i := 0
	scale = 1
	overflow := false
	for ; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			break
		}
		if overflow {
			continue
		}
		if x > (1<<63-1)/10 {
			// It's possible for overflow to give a positive number, so take care.
			overflow = true
			continue
		}
		y := x*10 + uint64(c) - '0'
		if y > 1<<63 {
			overflow = true
			continue
		}
		x = y
		scale *= 10
	}
	return x, scale, s[i:]
}

func parseDuration(s string) (time.Duration, error) {
	// [-+]?(\w*[0-9]*(\.[0-9]*)?\w*[a-z]+)+
	orig := s
	var d uint64
	neg := false

	// Consume [-+]?
	if s != "" {
		c := s[0]
		if c == '-' || c == '+' {
			neg = c == '-'
			s = s[1:]
		}
	}
	s = stringTrimLeftWhiteSpace(s)
	// Special case: if all that is left is "0", this is zero.
	if s == "0" {
		return 0, nil
	}
	if s == "" {
		return 0, errors.New("time: invalid duration " + quote(orig))
	}
	for s != "" {
		var (
			v, f  uint64      // integers before, after decimal point
			scale float64 = 1 // value = v + f/scale
		)

		var err error

		s = stringTrimLeftWhiteSpace(s)
		// The next character must be [0-9.]
		if !(s[0] == '.' || '0' <= s[0] && s[0] <= '9') {
			return 0, errors.New("time: invalid duration " + quote(orig))
		}
		// Consume [0-9]*
		pl := len(s)
		v, s, err = leadingInt(s)
		if err != nil {
			return 0, errors.New("time: invalid duration " + quote(orig))
		}
		pre := pl != len(s) // whether we consumed anything before a period

		// Consume (\.[0-9]*)?
		post := false
		if s != "" && s[0] == '.' {
			s = s[1:]
			pl := len(s)
			f, scale, s = leadingFraction(s)
			post = pl != len(s)
		}
		if !pre && !post {
			// no digits (e.g. ".s" or "-.s")
			return 0, errors.New("time: invalid duration " + quote(orig))
		}

		// Consume unit.
		s = stringTrimLeftWhiteSpace(s)
		i := 0
		for ; i < len(s); i++ {
			c := s[i]
			if c == '.' || '0' <= c && c <= '9' {
				break
			}
		}
		if i == 0 {
			return 0, errors.New("time: missing unit in duration " + quote(orig))
		}
		u := stringTrimRightWhiteSpace(s[:i])
		s = s[i:]
		unit, ok := _DurationUnitMap[u]
		if !ok {
			return 0, errors.New("time: unknown unit " + quote(u) + " in duration " + quote(orig))
		}
		if v > 1<<63/unit {
			// overflow
			return 0, errors.New("time: invalid duration " + quote(orig))
		}
		v *= unit
		if f > 0 {
			// float64 is needed to be nanosecond accurate for fractions of hours.
			// v >= 0 && (f*unit/scale) <= 3.6e+12 (ns/h, h is the largest unit)
			v += uint64(float64(f) * (float64(unit) / scale))
			if v > 1<<63 {
				// overflow
				return 0, errors.New("time: invalid duration " + quote(orig))
			}
		}
		d += v
		if d > 1<<63 {
			return 0, errors.New("time: invalid duration " + quote(orig))
		}
	}
	if neg {
		return -time.Duration(d), nil
	}
	if d > 1<<63-1 {
		return 0, errors.New("time: invalid duration " + quote(orig))
	}
	return time.Duration(d), nil
}
