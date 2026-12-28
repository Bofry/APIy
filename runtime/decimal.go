package runtime

import (
	"errors"
	"math"
	"math/big"
	"strings"
)

const (
	_DecimalFracPrecision = 38
)

type Decimal struct {
	decimal big.Rat
	flag    byte
}

func InitDecimal(r *big.Rat) Decimal {
	return Decimal{
		decimal: *r,
		flag:    0,
	}
}

func (d Decimal) IsFinite() bool {
	return !hasFlagNaNOrInfBit(d.flag)
}

func (d Decimal) IsNaN() bool {
	return hasFlagNaNBit(d.flag)
}

func (d Decimal) IsInf() bool {
	return hasFlagInfBit(d.flag)
}

func (d Decimal) Signbit() bool {
	return d.decimal.Sign() < 0
}

func (d Decimal) Text() string {
	if d.flag != 0 {
		if hasFlagNaNBit(d.flag) {
			return _NumberNanText
		}
		if hasFlagInfBit(d.flag) {
			if d.isInfBitsData() {
				return _NumberInfText
			}
			return _NumberNegInfText
		}
	}

	z := d.decimal
	if z.IsInt() {
		return z.Num().String()
	}
	digits := strings.TrimRight(z.FloatString(_DecimalFracPrecision), "0")
	return strings.TrimSuffix(digits, ".")
}

// Equal implements [Value].
func (d Decimal) Equal(value Value) bool {
	if value.Type() == d.Type() {
		other, ok := value.(Decimal)

		if ok {
			return d.decimal.Cmp(&other.decimal) == 0
		}
	}
	return false
}

// String implements [Value].
func (d Decimal) String() string {
	return d.Text()
}

// Type implements [Value].
func (d Decimal) Type() string {
	return TypeDecimal
}

// ToInt implements [IntegerConvertible].
func (d Decimal) ToInt(to *int) error {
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
func (d Decimal) ToInt8(to *int8) error {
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
func (d Decimal) ToInt16(to *int16) error {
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
func (d Decimal) ToInt32(to *int32) error {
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
func (d Decimal) ToInt64(to *int64) error {
	if to == nil {
		return errors.New("null argument")
	}

	if !d.IsFinite() {
		return errors.New("invalid operation")
	}

	var v *big.Int
	if d.decimal.IsInt() {
		v = d.decimal.Num()
	} else {
		v = new(big.Int).Quo(d.decimal.Num(), d.decimal.Denom())
	}

	if !v.IsInt64() {
		return errors.New("out of range")
	}
	*to = v.Int64()
	return nil
}

// ToUint implements [IntegerConvertible].
func (d Decimal) ToUint(to *uint) error {
	if to == nil {
		return errors.New("null argument")
	}

	var v uint64
	if err := d.ToUint64(&v); err != nil {
		return err
	}
	if v > math.MaxUint {
		return errors.New("out of range")
	}
	*to = uint(v)
	return nil
}

// ToUint8 implements [IntegerConvertible].
func (d Decimal) ToUint8(to *uint8) error {
	if to == nil {
		return errors.New("null argument")
	}

	var v uint64
	if err := d.ToUint64(&v); err != nil {
		return err
	}
	if v > math.MaxUint8 {
		return errors.New("out of range")
	}
	*to = uint8(v)
	return nil
}

// ToUint16 implements [IntegerConvertible].
func (d Decimal) ToUint16(to *uint16) error {
	if to == nil {
		return errors.New("null argument")
	}

	var v uint64
	if err := d.ToUint64(&v); err != nil {
		return err
	}
	if v > math.MaxUint16 {
		return errors.New("out of range")
	}
	*to = uint16(v)
	return nil
}

// ToUint32 implements [IntegerConvertible].
func (d Decimal) ToUint32(to *uint32) error {
	if to == nil {
		return errors.New("null argument")
	}

	var v uint64
	if err := d.ToUint64(&v); err != nil {
		return err
	}
	if v > math.MaxUint32 {
		return errors.New("out of range")
	}
	*to = uint32(v)
	return nil
}

// ToUint64 implements [IntegerConvertible].
func (d Decimal) ToUint64(to *uint64) error {
	if to == nil {
		return errors.New("null argument")
	}

	if !d.IsFinite() {
		return errors.New("invalid operation")
	}

	var v *big.Int
	if d.decimal.IsInt() {
		v = d.decimal.Num()
	} else {
		v = new(big.Int).Quo(d.decimal.Num(), d.decimal.Denom())
	}

	if !v.IsUint64() {
		return errors.New("out of range")
	}
	*to = v.Uint64()
	return nil
}

// ToFloat32 implements [FloatConvertible].
func (d Decimal) ToFloat32(to *float32) error {
	if to == nil {
		return errors.New("null argument")
	}

	if !d.IsFinite() {
		return errors.New("invalid operation")
	}

	v, exact := d.decimal.Float64()
	if !exact {
		return errors.New("out of range")
	}
	if v < -math.MaxFloat32 || v > math.MaxFloat32 {
		return errors.New("out of range")
	}
	*to = float32(v)
	return nil
}

// ToFloat64 implements [FloatConvertible].
func (d Decimal) ToFloat64(to *float64) error {
	if to == nil {
		return errors.New("null argument")
	}

	if d.flag != 0 {
		var v float64
		switch {
		case hasFlagNaNBit(d.flag):
			v = _NumberNan
		case hasFlagInfBit(d.flag):
			v = _NumberNegInf
			if d.isInfBitsData() {
				v = _NumberInf
			}
		default:
			panic("unreachable")
		}
		*to = v
		return nil
	}

	f, exact := d.decimal.Float64()
	if !exact {
		return errors.New("out of range")
	}
	*to = f
	return nil
}

// ToBigInt implements [DecimalConvertible].
func (d Decimal) ToBigInt(to **big.Int) error {
	if to == nil {
		return errors.New("null argument")
	}

	if !d.IsFinite() {
		return errors.New("invalid operation")
	}
	v := newIf(*to)
	z := d.decimal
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
func (d Decimal) ToBigFloat(to **big.Float) error {
	if to == nil {
		return errors.New("null argument")
	}

	v := newIf(*to)
	if !d.IsFinite() {
		if d.IsNaN() {
			return errors.New("invalid operation")
		}
		if d.IsInf() {
			v.SetInf(d.Signbit())
			*to = v
			return nil
		}
	}
	v.SetRat(&d.decimal)
	*to = v
	return nil
}

// ToBigRat implements [DecimalConvertible].
func (d Decimal) ToBigRat(to **big.Rat) error {
	if to == nil {
		return errors.New("null argument")
	}

	if !d.IsFinite() {
		return errors.New("invalid operation")
	}
	*to = newIf(*to).Set(&d.decimal)
	return nil
}

// ToString implements [StringConvertible].
func (d Decimal) ToString(to *string) error {
	if to == nil {
		return errors.New("null argument")
	}

	*to = d.Text()
	return nil
}

// SetInt64 implements [IntegerAssignable].
func (d *Decimal) SetInt64(value int64) error {
	d.setFinite().SetInt64(value)
	return nil
}

// SetUint64 implements [IntegerAssignable].
func (d *Decimal) SetUint64(value uint64) error {
	d.setFinite().SetUint64(value)
	return nil
}

// SetFloat64 implements [FloatAssignable].
func (d *Decimal) SetFloat64(value float64) error {
	switch {
	case math.IsNaN(value):
		d.setNaN()
	case math.IsInf(value, 0):
		d.setInf(math.Signbit(value))
	default:
		z := d.setFinite().SetFloat64(value)
		if z == nil {
			// We won't get a nil `big.Rat` because non-finite values
			// are handled in a preceding step.
			panic("assert(): `value` should be non-finite values")
		}
	}
	return nil
}

// SetBigInt implements [DecimalAssignable].
func (d *Decimal) SetBigInt(value *big.Int) error {
	if value == nil {
		d.setNaN()
		return nil
	}
	d.setFinite().SetInt(value)
	return nil
}

// SetBigFloat implements [DecimalAssignable].
func (d *Decimal) SetBigFloat(value *big.Float) error {
	if value == nil {
		d.setNaN()
		return nil
	}
	if value.IsInf() {
		d.setInf(value.Signbit())
		return nil
	}

	z, _ := value.Rat(nil)
	if z == nil {
		return errors.New("out of range")
	}
	d.setFinite().Set(z)
	return errors.New("invalid operation")
}

// SetBigRat implements [DecimalAssignable].
func (d *Decimal) SetBigRat(value *big.Rat) error {
	if value == nil {
		d.setNaN()
		return nil
	}
	d.setFinite().Set(value)
	return nil
}

// SetString implements [StringAssignable].
func (d *Decimal) SetString(value string) error {
	r, ok := new(big.Rat).SetString(value)
	if !ok {
		flag, sign := parseNonFiniteString(value)
		if flag == 0 {
			return errors.New("invalid operation")
		}

		switch {
		case isFlagNaN(flag):
			d.setNaN()
			return nil
		case isFlagInf(flag):
			d.setInf(sign)
			return nil
		}
		return errors.New("invalid operation")
	}
	d.setFinite().Set(r)
	return nil
}

func (d Decimal) isInfBitsData() bool {
	return d.decimal.IsInt() &&
		d.decimal.Num().Uint64() == _NumberInfBits
}

func (d *Decimal) setNaN() {
	setFlagNaN(&d.flag)
	d.decimal.SetUint64(_NumberNanBits)
}

func (d *Decimal) setInf(signbit bool) {
	setFlagInf(&d.flag)

	if signbit {
		d.decimal.SetUint64(_NumberNegInfBits)
		return
	}
	d.decimal.SetUint64(_NumberInfBits)
}

func (d *Decimal) setFinite() *big.Rat {
	setFlagFinite(&d.flag)
	return &d.decimal
}
