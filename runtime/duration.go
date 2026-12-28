package runtime

import (
	"errors"
	"math"
	"math/big"
	"time"
)

type Duration time.Duration

func InitDuration(v time.Duration) Duration {
	return Duration(v)
}

// Equal implements [Value].
func (d Duration) Equal(value Value) bool {
	if value.Type() == d.Type() {
		other, ok := value.(Duration)

		if ok {
			return time.Duration(d) == time.Duration(other)
		}
	}
	return false
}

// String implements [Value].
func (d Duration) String() string {
	return time.Duration(d).String()
}

// Type implements [Value].
func (d Duration) Type() string {
	return TypeDuration
}

// ToInt implements [IntegerConvertible].
func (d Duration) ToInt(to *int) error {
	if to == nil {
		return errors.New("null argument")
	}

	var v int64
	if err := d.ToInt64(&v); err != nil {
		return err
	}
	if v < math.MinInt || v > math.MaxInt {
		return errors.New("out of range")
	}

	*to = int(v)
	return nil
}

// ToInt8 implements [IntegerConvertible].
func (d Duration) ToInt8(to *int8) error {
	if to == nil {
		return errors.New("null argument")
	}

	var v int64
	if err := d.ToInt64(&v); err != nil {
		return err
	}
	if v < math.MinInt8 || v > math.MaxInt8 {
		return errors.New("out of range")
	}

	*to = int8(v)
	return nil
}

// ToInt16 implements [IntegerConvertible].
func (d Duration) ToInt16(to *int16) error {
	if to == nil {
		return errors.New("null argument")
	}

	var v int64
	if err := d.ToInt64(&v); err != nil {
		return err
	}
	if v < math.MinInt16 || v > math.MaxInt16 {
		return errors.New("out of range")
	}

	*to = int16(v)
	return nil
}

// ToInt32 implements [IntegerConvertible].
func (d Duration) ToInt32(to *int32) error {
	if to == nil {
		return errors.New("null argument")
	}

	var v int64
	if err := d.ToInt64(&v); err != nil {
		return err
	}
	if v < math.MinInt32 || v > math.MaxInt32 {
		return errors.New("out of range")
	}

	*to = int32(v)
	return nil
}

// ToInt64 implements [IntegerConvertible].
func (d Duration) ToInt64(to *int64) error {
	if to == nil {
		return errors.New("null argument")
	}

	*to = int64(d)
	return nil
}

// ToUint implements [IntegerConvertible].
func (d Duration) ToUint(to *uint) error {
	if to == nil {
		return errors.New("null argument")
	}

	var v int64
	if err := d.ToInt64(&v); err != nil {
		return err
	}
	if v < 0 || uint64(v) > math.MaxUint {
		return errors.New("out of range")
	}
	*to = uint(v)
	return nil
}

// ToUint8 implements [IntegerConvertible].
func (d Duration) ToUint8(to *uint8) error {
	if to == nil {
		return errors.New("null argument")
	}

	var v int64
	if err := d.ToInt64(&v); err != nil {
		return err
	}
	if v < 0 || v > math.MaxUint8 {
		return errors.New("out of range")
	}
	*to = uint8(v)
	return nil
}

// ToUint16 implements [IntegerConvertible].
func (d Duration) ToUint16(to *uint16) error {
	if to == nil {
		return errors.New("null argument")
	}

	var v int64
	if err := d.ToInt64(&v); err != nil {
		return err
	}
	if v < 0 || v > math.MaxUint16 {
		return errors.New("out of range")
	}
	*to = uint16(v)
	return nil
}

// ToUint32 implements [IntegerConvertible].
func (d Duration) ToUint32(to *uint32) error {
	if to == nil {
		return errors.New("null argument")
	}

	var v int64
	if err := d.ToInt64(&v); err != nil {
		return err
	}
	if v < 0 || v > math.MaxUint32 {
		return errors.New("out of range")
	}
	*to = uint32(v)
	return nil
}

// ToUint64 implements [IntegerConvertible].
func (d Duration) ToUint64(to *uint64) error {
	if to == nil {
		return errors.New("null argument")
	}

	var v = int64(d)
	if v < 0 {
		return errors.New("out of range")
	}
	*to = uint64(v)
	return nil
}

// ToFloat32 implements [FloatConvertible].
func (d Duration) ToFloat32(to *float32) error {
	if to == nil {
		return errors.New("null argument")
	}
	*to = float32(d)
	return nil
}

// ToFloat64 implements [FloatConvertible].
func (d Duration) ToFloat64(to *float64) error {
	if to == nil {
		return errors.New("null argument")
	}
	*to = float64(d)
	return nil
}

// ToBigInt implements [DecimalConvertible].
func (d Duration) ToBigInt(to **big.Int) error {
	if to == nil {
		return errors.New("null argument")
	}
	*to = newIf(*to).SetInt64(int64(d))
	return nil
}

// ToBigFloat implements [DecimalConvertible].
func (d Duration) ToBigFloat(to **big.Float) error {
	if to == nil {
		return errors.New("null argument")
	}
	*to = newIf(*to).SetInt64(int64(d))
	return nil
}

// ToBigRat implements [DecimalConvertible].
func (d Duration) ToBigRat(to **big.Rat) error {
	if to == nil {
		return errors.New("null argument")
	}
	*to = newIf(*to).SetInt64(int64(d))
	return nil
}

// ToString implements [StringConvertible].
func (d Duration) ToString(to *string) error {
	if to == nil {
		return errors.New("null argument")
	}
	*to = time.Duration(d).String()
	return nil
}

// ToDuration implements [DurationConvertible].
func (d Duration) ToDuration(to *time.Duration) error {
	if to == nil {
		return errors.New("null argument")
	}

	*to = time.Duration(d)
	return nil
}

// SetInt64 implements [IntegerAssignable].
func (d *Duration) SetInt64(value int64) error {
	*d = Duration(value)
	return nil
}

// SetUint64 implements [IntegerAssignable].
func (d *Duration) SetUint64(value uint64) error {
	if value > math.MaxInt64 {
		return errors.New("out of range")
	}
	*d = Duration(int64(value))
	return nil
}

// SetFloat64 implements [FloatAssignable].
func (d *Duration) SetFloat64(value float64) error {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return errors.New("invalid operation")
	}
	if value < float64(math.MinInt64) || value >= float64(math.MaxInt64) {
		return errors.New("out of range")
	}
	*d = Duration(int64(value))
	return nil
}

// SetBigInt implements [DecimalAssignable].
func (d *Duration) SetBigInt(value *big.Int) error {
	if value == nil {
		return errors.New("invalid argument")
	}

	if value.IsInt64() {
		*d = Duration(value.Int64())
		return nil
	}
	return errors.New("out of range")
}

// SetBigFloat implements [DecimalAssignable].
func (d *Duration) SetBigFloat(value *big.Float) error {
	if value == nil {
		return errors.New("invalid argument")
	}

	if value.IsInt() {
		v, acc := value.Int64()
		if acc == big.Exact {
			*d = Duration(v)
			return nil
		}
	} else {
		f64, _ := value.Float64()
		if !math.IsInf(f64, 0) {
			*d = Duration(int64(f64))
			return nil
		}
	}
	return errors.New("out of range")
}

// SetBigRat implements [DecimalAssignable].
func (d *Duration) SetBigRat(value *big.Rat) error {
	if value == nil {
		return errors.New("invalid argument")
	}

	if value.IsInt() {
		if value.Num().IsInt64() {
			*d = Duration(value.Num().Int64())
			return nil
		}
	} else {
		f64, exact := value.Float64()
		if !exact {
			return errors.New("out of range")
		}
		return d.SetFloat64(f64)
	}
	return errors.New("invalid operation")
}

// SetString implements [StringAssignable].
func (d *Duration) SetString(value string) error {
	v, err := parseDuration(value)
	if err != nil {
		return err
	}
	*d = Duration(v)
	return nil
}

// SetDuration implements [DurationAssignable].
func (d *Duration) SetDuration(value time.Duration) error {
	*d = Duration(value)
	return nil
}
