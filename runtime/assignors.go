package runtime

import (
	"errors"
	"math/big"
	"reflect"
	"time"
)

func AssignFrom(to Value, from reflect.Value) error {
	panic("unimplemented")
}

func AssignFromBool[T ~bool](to Value, from T) error {
	a, ok := to.(BoolAssignable)
	if !ok {
		return errors.ErrUnsupported
	}
	return a.SetBool(bool(from))
}

func AssignFromInt[T ~int | ~int8 | ~int16 | ~int32 | ~int64](to Value, from T) error {
	a, ok := to.(IntegerAssignable)
	if !ok {
		return errors.ErrUnsupported
	}
	return a.SetInt64(int64(from))
}

func AssignFromUint[T ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64](to Value, from T) error {
	a, ok := to.(IntegerAssignable)
	if !ok {
		return errors.ErrUnsupported
	}
	return a.SetUint64(uint64(from))
}

func AssignFromFloat[T ~float32 | ~float64](to Value, from T) error {
	a, ok := to.(FloatAssignable)
	if !ok {
		return errors.ErrUnsupported
	}
	return a.SetFloat64(float64(from))
}

func AssignFromString[T ~string](to Value, from T) error {
	a, ok := to.(StringAssignable)
	if !ok {
		return errors.ErrUnsupported
	}
	return a.SetString(string(from))
}

func AssignFromBigInt(to Value, from *big.Int) error {
	a, ok := to.(DecimalAssignable)
	if !ok {
		return errors.ErrUnsupported
	}
	return a.SetBigInt(from)
}

func AssignFromBigFloat(to Value, from *big.Float) error {
	a, ok := to.(DecimalAssignable)
	if !ok {
		return errors.ErrUnsupported
	}
	return a.SetBigFloat(from)
}

func AssignFromBigRat(to Value, from *big.Rat) error {
	a, ok := to.(DecimalAssignable)
	if !ok {
		return errors.ErrUnsupported
	}
	return a.SetBigRat(from)
}

func AssignFromDuration(to Value, from time.Duration) error {
	a, ok := to.(DurationAssignable)
	if !ok {
		return errors.ErrUnsupported
	}
	return a.SetDuration(from)
}

func AssignFromTime(to Value, from time.Time) error {
	a, ok := to.(TimeAssignable)
	if !ok {
		return errors.ErrUnsupported
	}
	return a.SetTime(from)
}
