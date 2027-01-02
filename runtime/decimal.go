package runtime

import (
	"encoding"
	"encoding/gob"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"strings"
)

const (
	_DecimalFracPrecision = 38
)

var (
	_ gob.GobEncoder             = Decimal{}
	_ gob.GobDecoder             = new(Decimal)
	_ encoding.BinaryMarshaler   = Decimal{}
	_ encoding.BinaryUnmarshaler = new(Decimal)
	_ encoding.TextMarshaler     = Decimal{}
	_ encoding.TextUnmarshaler   = new(Decimal)
	_ json.Marshaler             = Decimal{}
	_ json.Unmarshaler           = new(Decimal)
)

type Decimal struct {
	decimal big.Rat
	flag    byte
}

func InitDecimal(v *big.Rat) Decimal {
	var d Decimal
	err := d.SetBigRat(v)
	if err != nil {
		panic(err)
	}
	return d
}

func InitDecimalFromBigInt(v *big.Int) Decimal {
	var d Decimal
	err := d.SetBigInt(v)
	if err != nil {
		panic(err)
	}
	return d
}

func InitDecimalFromBigFloat(v *big.Float) Decimal {
	var d Decimal
	err := d.SetBigFloat(v)
	if err != nil {
		panic(err)
	}
	return d
}

func InitDecimalFromInt64(v int64) Decimal {
	var d Decimal
	err := d.SetInt64(v)
	if err != nil {
		panic(err)
	}
	return d
}

func InitDecimalFromUint64(v uint64) Decimal {
	var d Decimal
	err := d.SetUint64(v)
	if err != nil {
		panic(err)
	}
	return d
}

func InitDecimalFromFloat64(v float64) Decimal {
	var d Decimal
	err := d.SetFloat64(v)
	if err != nil {
		panic(err)
	}
	return d
}

func InitNaNDecimal() Decimal {
	var d Decimal
	d.setNaN()
	return d
}

func InitInfDecimal(signbit bool) Decimal {
	var d Decimal
	d.setInf(signbit)
	return d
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
	if d.flag != 0 {
		switch {
		case isFlagNaN(d.flag):
			return false
		case isFlagInf(d.flag):
			return d.decimal.Sign() < 0
		}
		return false
	}
	return d.decimal.Sign() < 0
}

func (d Decimal) Text() string {
	if d.flag != 0 {
		switch {
		case d.IsNaN():
			return _NumberNanText
		case d.IsInf():
			if d.decimal.Sign() < 0 {
				return _NumberNegInfText
			}
			return _NumberInfText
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
			return d.decimal.Cmp(&other.decimal) == 0 &&
				d.flag == other.flag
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

// GobEncode implements [gob.GobEncoder].
func (d Decimal) GobEncode() ([]byte, error) {
	return d.MarshalBinary()
}

// GobDecode implements [gob.GobDecoder].
func (d *Decimal) GobDecode(data []byte) error {
	return d.UnmarshalBinary(data)
}

// MarshalBinary implements [encoding.BinaryMarshaler].
func (d Decimal) MarshalBinary() (data []byte, err error) {
	if d.flag != 0 {
		switch {
		case isFlagNaN(d.flag):
			return []byte{_NumberFlagNaN}, nil
		case isFlagInf(d.flag):
			var sign byte
			if d.decimal.Sign() < 0 {
				sign = 1
			}
			return []byte{_NumberFlagInf, sign}, nil
		default:
			return nil, fmt.Errorf("Decimal.MarshalBinary: invalid flag '%d'", d.flag)
		}
	}

	raw, err := d.decimal.GobEncode()
	if err != nil {
		return nil, err
	}
	buf := make([]byte, 1+len(raw))
	buf[0] = 0
	copy(buf[1:], raw)
	return buf, nil
}

// UnmarshalBinary implements [encoding.BinaryUnmarshaler].
func (d *Decimal) UnmarshalBinary(data []byte) error {
	if len(data) == 0 {
		return errors.New("Decimal.UnmarshalBinary: no data")
	}

	flag := data[0]
	if flag != 0 {
		switch {
		case isFlagNaN(flag):
			if len(data) != 1 {
				return errors.New("Decimal.UnmarshalBinary: invalid length")
			}
			d.setNaN()
			return nil
		case isFlagInf(flag):
			if len(data) != 2 {
				return errors.New("Decimal.UnmarshalBinary: invalid length")
			}
			if data[1] > 1 {
				return fmt.Errorf("Decimal.UnmarshalBinary: invalid sign '%d'", data[1])
			}
			d.setInf(data[1] == 1)
			return nil
		default:
			return fmt.Errorf("Decimal.UnmarshalBinary: invalid flag '%d'", flag)
		}
	}

	if len(data) == 1 {
		return errors.New("Decimal.UnmarshalBinary: invalid length")
	}
	var z big.Rat
	if err := z.GobDecode(data[1:]); err != nil {
		return err
	}
	d.setFinite().Set(&z)
	return nil
}

// MarshalText implements [encoding.TextMarshaler].
func (d Decimal) MarshalText() (text []byte, err error) {
	return []byte(d.Text()), nil
}

// UnmarshalText implements [encoding.TextUnmarshaler].
func (d *Decimal) UnmarshalText(text []byte) error {
	err := d.parse(text)
	if err != nil {
		return fmt.Errorf("Decimal.UnmarshalText: cannot unmarshal %q", text)
	}
	return nil
}

// MarshalJSON implements [json.Marshaler].
func (d Decimal) MarshalJSON() ([]byte, error) {
	if d.IsNaN() {
		return []byte("null"), nil
	}

	str := d.Text()
	if d.flag != 0 {
		str = `"` + str + `"`
	}
	return []byte(str), nil
}

// UnmarshalJSON implements [json.Unmarshaler].
func (d *Decimal) UnmarshalJSON(data []byte) error {
	if data[0] == 'n' && len(data) == 4 && string(data) == "null" {
		d.setNaN()
		return nil
	}

	if len(data) > 2 && data[0] == '"' && data[len(data)-1] == '"' {
		data = data[len(`"`) : len(data)-len(`"`)]
	}
	return d.parse(data)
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

	f, _ := d.decimal.Float64()
	if math.IsInf(f, 0) {
		return errors.New("out of range")
	}
	if f < -math.MaxFloat32 || f > math.MaxFloat32 {
		return errors.New("out of range")
	}
	*to = float32(f)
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
			v = _NumberInf
			if d.decimal.Sign() < 0 {
				v = _NumberNegInf
			}
		default:
			panic("unreachable")
		}
		*to = v
		return nil
	}

	f, _ := d.decimal.Float64()
	if math.IsInf(f, 0) {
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
		if d.IsNaN() {
			*to = nil
			return nil
		}
		return errors.New("invalid operation")
	}

	z := d.decimal
	v := newIf(*to)
	if z.IsInt() {
		*to = v.Set(z.Num())
		return nil
	}
	*to = v.Quo(z.Num(), z.Denom())
	return nil
}

// ToBigFloat implements [DecimalConvertible].
func (d Decimal) ToBigFloat(to **big.Float) error {
	if to == nil {
		return errors.New("null argument")
	}

	if !d.IsFinite() {
		if d.IsNaN() {
			*to = nil
			return nil
		}
		if d.IsInf() {
			*to = newIf(*to).SetInf(d.Signbit())
			return nil
		}
	}
	*to = newIf(*to).SetRat(&d.decimal)
	return nil
}

// ToBigRat implements [DecimalConvertible].
func (d Decimal) ToBigRat(to **big.Rat) error {
	if to == nil {
		return errors.New("null argument")
	}

	if !d.IsFinite() {
		if d.IsNaN() {
			*to = nil
			return nil
		}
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
		// This situation will not occur, because a nil `big.Rat` is returned only
		// when the `big.Float` is infinite, the case that has already been handled
		// in a preceding step.
		return errors.New("out of range")
	}
	d.setFinite().Set(z)
	return nil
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
	return d.parse([]byte(value))
}

func (d *Decimal) parse(data []byte) error {
	if len(data) == 0 {
		return errors.New("invalid operation")
	}

	flag, sign := parseNonFiniteString(string(data))
	if flag != 0 {
		switch {
		case isFlagNaN(flag):
			d.setNaN()
			return nil
		case isFlagInf(flag):
			d.setInf(sign)
			return nil
		default:
			panic("unreachable")
		}
	}

	r, ok := new(big.Rat).SetString(string(data))
	if ok {
		d.setFinite().Set(r)
		return nil
	}
	return errors.New("invalid operation")
}

func (d Decimal) isInfBitsData() bool {
	return d.decimal.IsInt() &&
		d.decimal.Num().Uint64() == _NumberInfBits
}

func (d *Decimal) setNaN() {
	setFlagNaN(&d.flag)
	d.decimal.SetInt64(0)
}

func (d *Decimal) setInf(signbit bool) {
	setFlagInf(&d.flag)

	if signbit {
		d.decimal.SetInt64(-1)
		return
	}
	d.decimal.SetInt64(0)
}

func (d *Decimal) setFinite() *big.Rat {
	setFlagFinite(&d.flag)
	return &d.decimal
}
