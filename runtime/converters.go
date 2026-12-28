package runtime

import (
	"errors"
	"math/big"
	"reflect"
	"time"
)

func ConvertTo(from Value, to reflect.Value) error {
	panic("unimplemented")
}

func ConvertToBool[T ~bool](from Value, to *T) error {
	c, ok := from.(BoolConvertible)
	if !ok {
		return errors.ErrUnsupported
	}

	var v bool
	if err := c.ToBool(&v); err != nil {
		return err
	}
	*to = T(v)
	return nil
}

func ConvertToInt[T ~int](from Value, to *T) error {
	c, ok := from.(IntegerConvertible)
	if !ok {
		return errors.ErrUnsupported
	}

	// return c.ToInt((*int)(unsafe.Pointer(to)))
	var v int
	if err := c.ToInt(&v); err != nil {
		return err
	}
	*to = T(v)
	return nil
}

func ConvertToInt8[T ~int8](from Value, to *T) error {
	c, ok := from.(IntegerConvertible)
	if !ok {
		return errors.ErrUnsupported
	}

	var v int8
	if err := c.ToInt8(&v); err != nil {
		return err
	}
	*to = T(v)
	return nil
}

func ConvertToInt16[T ~int16](from Value, to *T) error {
	c, ok := from.(IntegerConvertible)
	if !ok {
		return errors.ErrUnsupported
	}

	var v int16
	if err := c.ToInt16(&v); err != nil {
		return err
	}
	*to = T(v)
	return nil
}

func ConvertToInt32[T ~int32](from Value, to *T) error {
	c, ok := from.(IntegerConvertible)
	if !ok {
		return errors.ErrUnsupported
	}

	var v int32
	if err := c.ToInt32(&v); err != nil {
		return err
	}
	*to = T(v)
	return nil
}

func ConvertToInt64[T ~int64](from Value, to *T) error {
	c, ok := from.(IntegerConvertible)
	if !ok {
		return errors.ErrUnsupported
	}

	var v int64
	if err := c.ToInt64(&v); err != nil {
		return err
	}
	*to = T(v)
	return nil
}

func ConvertToUint[T ~uint](from Value, to *T) error {
	c, ok := from.(IntegerConvertible)
	if !ok {
		return errors.ErrUnsupported
	}

	var v uint
	if err := c.ToUint(&v); err != nil {
		return err
	}
	*to = T(v)
	return nil
}

func ConvertToUint8[T ~uint8](from Value, to *T) error {
	c, ok := from.(IntegerConvertible)
	if !ok {
		return errors.ErrUnsupported
	}

	var v uint8
	if err := c.ToUint8(&v); err != nil {
		return err
	}
	*to = T(v)
	return nil
}

func ConvertToUint16[T ~uint16](from Value, to *T) error {
	c, ok := from.(IntegerConvertible)
	if !ok {
		return errors.ErrUnsupported
	}

	var v uint16
	if err := c.ToUint16(&v); err != nil {
		return err
	}
	*to = T(v)
	return nil
}

func ConvertToUint32[T ~uint32](from Value, to *T) error {
	c, ok := from.(IntegerConvertible)
	if !ok {
		return errors.ErrUnsupported
	}

	var v uint32
	if err := c.ToUint32(&v); err != nil {
		return err
	}
	*to = T(v)
	return nil
}

func ConvertToUint64[T ~uint64](from Value, to *T) error {
	c, ok := from.(IntegerConvertible)
	if !ok {
		return errors.ErrUnsupported
	}

	var v uint64
	if err := c.ToUint64(&v); err != nil {
		return err
	}
	*to = T(v)
	return nil
}

func ConvertToFloat32[T ~float32](from Value, to *T) error {
	c, ok := from.(FloatConvertible)
	if !ok {
		return errors.ErrUnsupported
	}

	var v float32
	if err := c.ToFloat32(&v); err != nil {
		return err
	}
	*to = T(v)
	return nil
}

func ConvertToFloat64[T ~float64](from Value, to *T) error {
	c, ok := from.(FloatConvertible)
	if !ok {
		return errors.ErrUnsupported
	}

	var v float64
	if err := c.ToFloat64(&v); err != nil {
		return err
	}
	*to = T(v)
	return nil
}

func ConvertToString[T ~string](from Value, to *T) error {
	c, ok := from.(StringConvertible)
	if !ok {
		return errors.ErrUnsupported
	}

	var v string
	if err := c.ToString(&v); err != nil {
		return err
	}
	*to = T(v)
	return nil
}

func ConvertToBigInt(from Value, to **big.Int) error {
	c, ok := from.(DecimalConvertible)
	if !ok {
		return errors.ErrUnsupported
	}
	return c.ToBigInt(to)
}

func ConvertToBigFloat(from Value, to **big.Float) error {
	c, ok := from.(DecimalConvertible)
	if !ok {
		return errors.ErrUnsupported
	}
	return c.ToBigFloat(to)
}

func ConvertToBigRat(from Value, to **big.Rat) error {
	c, ok := from.(DecimalConvertible)
	if !ok {
		return errors.ErrUnsupported
	}
	return c.ToBigRat(to)
}

func ConvertToDuration(from Value, to *time.Duration) error {
	c, ok := from.(DurationConvertible)
	if !ok {
		return errors.ErrUnsupported
	}

	return c.ToDuration(to)
}

func ConvertToTime(from Value, to *time.Time) error {
	c, ok := from.(TimeConvertible)
	if !ok {
		return errors.ErrUnsupported
	}
	return c.ToTime(to)
}
