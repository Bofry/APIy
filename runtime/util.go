package runtime

import (
	"errors"
	"reflect"
	"strconv"
)

var (
	ErrSyntax = strconv.ErrSyntax
	ErrRange  = strconv.ErrRange
)

func lowerByte(b byte) byte {
	return b | ('x' - 'X')
}

func commonPrefixLenIgnoreCase(s, prefix string) int {
	n := min(len(prefix), len(s))
	for i := 0; i < n; i++ {
		c := s[i]
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c != prefix[i] {
			return i
		}
	}
	return n
}

func newIf[T any](v *T) *T {
	if v == nil {
		return new(T)
	}
	return v
}

// NOTE: 目前只有 test 用到
func ConvertToIntValue(from Value, rv reflect.Value) error {
	if rv.Kind() != reflect.Pointer {
		return errors.New("invalid operation")
	}
	if rv.IsNil() {
		return errors.New("invalid operation")
	}
	rt := rv.Type()
	var i = 0
	for {
		if reflect.Pointer != rt.Kind() {
			if reflect.Int != rt.Kind() {
				return errors.New("invalid operation")
			}
			break
		}
		rt = rt.Elem()
		i++
	}
	if i > 1 {
		for j := 0; j < i-1; j++ {
			rv = rv.Elem()
		}
	}
	return ConvertToInt(from, (*int)(rv.UnsafePointer()))
}
