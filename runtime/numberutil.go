package runtime

import (
	"math"
	"strconv"
)

const (
	_NumberFlagNaN byte = 1 << 0
	_NumberFlagInf byte = 1 << 1

	_NumberFlagNaNOrInf      = _NumberFlagNaN | _NumberFlagInf
	_NumberFlagAll      byte = _NumberFlagNaNOrInf
	_NumberFlagMask     byte = 0b00001111
)

var (
	_NumberNan        float64 = math.NaN()
	_NumberInf        float64 = math.Inf(0)
	_NumberNegInf     float64 = math.Inf(-1)
	_NumberNanBits    uint64  = math.Float64bits(_NumberNan)
	_NumberInfBits    uint64  = math.Float64bits(_NumberInf)
	_NumberNegInfBits uint64  = math.Float64bits(_NumberNegInf)
	_NumberNanText    string  = strconv.FormatFloat(_NumberNan, 'f', 0, 64)
	_NumberInfText    string  = strconv.FormatFloat(_NumberInf, 'f', 0, 64)
	_NumberNegInfText string  = strconv.FormatFloat(_NumberNegInf, 'f', 0, 64)
)

func isValidFlag(b byte) bool {
	return (b & ^_NumberFlagAll == 0) &&
		b&_NumberFlagNaNOrInf != _NumberFlagNaNOrInf // NaN and Inf can't be set together
}

func isFlagNaN(b byte) bool {
	return b == _NumberFlagNaN
}

func isFlagInf(b byte) bool {
	return b == _NumberFlagInf
}

func hasFlagNaNBit(b byte) bool {
	return (b & _NumberFlagNaN) != 0
}

func hasFlagInfBit(b byte) bool {
	return (b & _NumberFlagInf) != 0
}

func hasFlagNaNOrInfBit(b byte) bool {
	return (b & _NumberFlagNaNOrInf) != 0
}

func setFlagNaN(b *byte) {
	*b &= ^_NumberFlagNaNOrInf
	*b |= _NumberFlagNaN
}

func setFlagInf(b *byte) {
	*b &= ^_NumberFlagNaNOrInf
	*b |= _NumberFlagInf
}

func setFlagFinite(b *byte) {
	*b &= ^_NumberFlagNaNOrInf
}

func probeLeadingZerosLength(s string) (int, bool) {
	// saw tracks the last character (class) we saw:
	// ^ for beginning of number,
	// 0 for a digit or base prefix,
	// _ for an underscore,
	// ! for none of the above.
	saw := '^'
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '0':
			saw = '0'
		case '_':
			if saw != '0' {
				return 0, false
			}
			saw = '_'
		default:
			return i, true
		}
	}
	return 0, true
}

func parseNonFiniteString(s string) (flag byte, signbit bool) {
	flag, signbit, size := _parseNonFiniteString(s)
	if size != len(s) {
		return 0, false
	}
	return flag, signbit
}

func _parseNonFiniteString(s string) (flag byte, signbit bool, size int) {
	if len(s) == 0 {
		return 0, false, 0
	}
	sign := false
	nsign := 0
	switch s[0] {
	case '+', '-':
		if s[0] == '-' {
			sign = true
		}
		nsign = 1
		s = s[1:]
		fallthrough
	case 'i', 'I':
		n := commonPrefixLenIgnoreCase(s, "infinity")
		// Anything longer than "inf" is ok, but if we
		// don't have "infinity", only consume "inf".
		if 3 < n && n < 8 {
			n = 3
		}
		if n == 3 || n == 8 {
			return _NumberFlagInf, sign, n + nsign
		}
	case 'n', 'N':
		if commonPrefixLenIgnoreCase(s, "nan") == 3 {
			return _NumberFlagNaN, false, 3
		}
	}
	return 0, false, 0
}
