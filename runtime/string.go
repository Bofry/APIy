package runtime

import (
	"errors"
	"math"
	"math/big"
	"strconv"
	"strings"
	"time"
)

type String string

func InitString(s string) String {
	return String(s)
}

// Equal implements [Value].
func (s String) Equal(value Value) bool {
	if value.Type() == s.Type() {
		other, ok := value.(String)

		if ok {
			return string(s) == string(other)
		}
	}
	return false
}

// Type implements [Value].
func (s String) Type() string {
	return TypeString
}

// String implements [fmt.Stringer].
func (s String) String() string {
	return string(s)
}

// ToBool implements [BoolConvertible].
func (s String) ToBool(to *bool) error {
	if to == nil {
		return errors.New("null argument")
	}

	v, err := parseBool(string(s))
	if err != nil {
		return err
	}
	*to = v
	return nil
}

// ToInt implements [IntegerConvertible].
func (s String) ToInt(to *int) error {
	if to == nil {
		return errors.New("null argument")
	}

	var v int64
	if err := s.ToInt64(&v); err != nil {
		return err
	}
	if v < math.MinInt || v > math.MaxInt {
		return errors.New("out of range")
	}
	*to = int(v)
	return nil
}

// ToInt8 implements [IntegerConvertible].
func (s String) ToInt8(to *int8) error {
	if to == nil {
		return errors.New("null argument")
	}

	var v int64
	if err := s.ToInt64(&v); err != nil {
		return err
	}
	if v < math.MinInt8 || v > math.MaxInt8 {
		return errors.New("out of range")
	}
	*to = int8(v)
	return nil
}

// ToInt16 implements [IntegerConvertible].
func (s String) ToInt16(to *int16) error {
	if to == nil {
		return errors.New("null argument")
	}

	var v int64
	if err := s.ToInt64(&v); err != nil {
		return err
	}
	if v < math.MinInt16 || v > math.MaxInt16 {
		return errors.New("out of range")
	}
	*to = int16(v)
	return nil
}

// ToInt32 implements [IntegerConvertible].
func (s String) ToInt32(to *int32) error {
	if to == nil {
		return errors.New("null argument")
	}

	var v int64
	if err := s.ToInt64(&v); err != nil {
		return err
	}
	if v < math.MinInt32 || v > math.MaxInt32 {
		return errors.New("out of range")
	}
	*to = int32(v)
	return nil
}

// ToInt64 implements [IntegerConvertible].
func (s String) ToInt64(to *int64) error {
	if to == nil {
		return errors.New("null argument")
	}

	i64, err := strconv.ParseInt(string(s), 0, 64)
	if err != nil {
		return err
	}
	*to = i64
	return nil
}

// ToUint implements [IntegerConvertible].
func (s String) ToUint(to *uint) error {
	if to == nil {
		return errors.New("null argument")
	}

	var v uint64
	if err := s.ToUint64(&v); err != nil {
		return err
	}
	if v > math.MaxUint {
		return errors.New("out of range")
	}
	*to = uint(v)
	return nil
}

// ToUint8 implements [IntegerConvertible].
func (s String) ToUint8(to *uint8) error {
	if to == nil {
		return errors.New("null argument")
	}

	var v uint64
	if err := s.ToUint64(&v); err != nil {
		return err
	}
	if v > math.MaxUint8 {
		return errors.New("out of range")
	}
	*to = uint8(v)
	return nil
}

// ToUint16 implements [IntegerConvertible].
func (s String) ToUint16(to *uint16) error {
	if to == nil {
		return errors.New("null argument")
	}

	var v uint64
	if err := s.ToUint64(&v); err != nil {
		return err
	}
	if v > math.MaxUint16 {
		return errors.New("out of range")
	}
	*to = uint16(v)
	return nil
}

// ToUint32 implements [IntegerConvertible].
func (s String) ToUint32(to *uint32) error {
	if to == nil {
		return errors.New("null argument")
	}

	var v uint64
	if err := s.ToUint64(&v); err != nil {
		return err
	}
	if v > math.MaxUint32 {
		return errors.New("out of range")
	}
	*to = uint32(v)
	return nil
}

// ToUint64 implements [IntegerConvertible].
func (s String) ToUint64(to *uint64) error {
	if to == nil {
		return errors.New("null argument")
	}

	u64, err := strconv.ParseUint(string(s), 0, 64)
	if err != nil {
		return err
	}
	*to = u64
	return nil
}

// ToFloat32 implements [FloatConvertible].
func (s String) ToFloat32(to *float32) error {
	if to == nil {
		return errors.New("null argument")
	}

	var v float64
	if err := s.ToFloat64(&v); err != nil {
		return err
	}
	if v < -math.MaxFloat32 || v > math.MaxFloat32 {
		return errors.New("out of range")
	}
	*to = float32(v)
	return nil
}

// ToFloat64 implements [FloatConvertible].
func (s String) ToFloat64(to *float64) error {
	if to == nil {
		return errors.New("null argument")
	}

	f64, err := strconv.ParseFloat(string(s), 64)
	if err != nil {
		return err
	}
	*to = f64
	return nil
}

// ToString implements [StringConvertible].
func (s String) ToString(to *string) error {
	if to == nil {
		return errors.New("null argument")
	}

	*to = string(s)
	return nil
}

// ToBigInt implements [DecimalConvertible].
func (s String) ToBigInt(to **big.Int) error {
	if to == nil {
		return errors.New("null argument")
	}

	if flag, _ := parseNonFiniteString(string(s)); flag != 0 {
		if isFlagNaN(flag) {
			*to = nil
			return nil
		}
		return errors.New("invalid operation")
	}

	z, ok := new(big.Rat).SetString(string(s))
	if !ok {
		return errors.New("invalid operation")
	}
	v := newIf(*to)
	if z.IsInt() {
		v.Set(z.Num())
		*to = v
		return nil
	}
	v.Quo(z.Num(), z.Denom())
	*to = v
	return nil
}

// ToBigFloat implements [DecimalConvertible].
func (s String) ToBigFloat(to **big.Float) error {
	if to == nil {
		return errors.New("null argument")
	}

	if flag, signbit := parseNonFiniteString(string(s)); flag != 0 {
		switch {
		case isFlagNaN(flag):
			*to = nil
			return nil
		case isFlagInf(flag):
			*to = newIf(*to).SetInf(signbit)
			return nil
		}
		return errors.New("invalid operation")
	}

	v := newIf(*to)
	_, _, err := v.Parse(string(s), 0)
	if err != nil {
		return err
	}
	*to = v
	return nil
}

// ToBigRat implements [DecimalConvertible].
func (s String) ToBigRat(to **big.Rat) error {
	if to == nil {
		return errors.New("null argument")
	}

	if flag, _ := parseNonFiniteString(string(s)); flag != 0 {
		if isFlagNaN(flag) {
			return nil
		}
		return errors.New("invalid operation")
	}

	v := newIf(*to)
	_, ok := v.SetString(string(s))
	if !ok {
		return errors.New("invalid operation")
	}
	*to = v
	return nil
}

// ToDuration implements [DurationConvertible].
func (s String) ToDuration(to *time.Duration) error {
	if to == nil {
		return errors.New("null argument")
	}

	data := stringTrimLeftWhiteSpace(stringTrimRightWhiteSpace(string(s)))
	d, err := parseDuration(data)
	if err != nil {
		return err
	}
	*to = d
	return nil
}

// ToTime implements [TimeConvertible].
func (s String) ToTime(to *time.Time) error {
	if to == nil {
		return errors.New("null argument")
	}

	t, ok := parseTimeString(string(s))
	if !ok {
		return errors.New("invalid operation")
	}
	*to = t
	return nil
}

// SetBool implements [BoolAssignable].
func (s *String) SetBool(value bool) error {
	*s = String(strconv.FormatBool(value))
	return nil
}

// SetInt64 implements [IntegerAssignable].
func (s *String) SetInt64(value int64) error {
	*s = String(strconv.FormatInt(value, 10))
	return nil
}

// SetUint64 implements [IntegerAssignable].
func (s *String) SetUint64(value uint64) error {
	*s = String(strconv.FormatUint(value, 10))
	return nil
}

// SetFloat64 implements [FloatAssignable].
func (s *String) SetFloat64(value float64) error {
	if math.IsNaN(value) {
		*s = String(_NumberNanText)
		return nil
	}
	if math.IsInf(value, 0) {
		if math.Signbit(value) {
			*s = String(_NumberNegInfText)
		} else {
			*s = String(_NumberInfText)
		}
		return nil
	}
	*s = String(strconv.FormatFloat(value, 'f', -1, 64))
	return nil
}

// SetString implements [StringAssignable].
func (s *String) SetString(value string) error {
	*s = String(value)
	return nil
}

// SetBigInt implements [DecimalAssignable].
func (s *String) SetBigInt(value *big.Int) error {
	if value == nil {
		*s = String(_NumberNanText)
		return nil
	}

	*s = String(value.Text(10))
	return nil
}

// SetBigFloat implements [DecimalAssignable].
func (s *String) SetBigFloat(value *big.Float) error {
	if value == nil {
		*s = String(_NumberNanText)
		return nil
	}
	if value.IsInf() {
		if value.Signbit() {
			*s = String(_NumberNegInfText)
			return nil
		}
		*s = String(_NumberInfText)
		return nil
	}

	*s = String(value.Text('f', _DecimalFracPrecision))
	return nil
}

// SetBigRat implements [DecimalAssignable].
func (s *String) SetBigRat(value *big.Rat) error {
	if value == nil {
		*s = String(_NumberNanText)
		return nil
	}

	if value.IsInt() {
		*s = String(value.RatString())
		return nil
	}
	digits := strings.TrimRight(value.FloatString(_DecimalFracPrecision), "0")
	*s = String(strings.TrimSuffix(digits, "."))
	return nil
}

// SetDuration implements [DurationAssignable].
func (s *String) SetDuration(value time.Duration) error {
	*s = String(value.String())
	return nil
}

// SetTime implements [TimeAssignable].
func (s *String) SetTime(value time.Time) error {
	*s = String(value.String())
	return nil
}
