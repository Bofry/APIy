package runtime

import (
	"bytes"
	"encoding"
	"encoding/gob"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
)

const (
	maxFloat64Significand float64 = float64(9007199254740992) // 2^53
	minFloat64Significand float64 = -maxFloat64Significand
)

const (
	Raw NumberType = iota
	Int
	Uint
	Float

	_MinNumberTypeValue = Raw
	_MaxNumberTypeValue = Float
)

var (
	_NumberTypeNameMap = map[NumberType]string{
		Raw:   "Raw",
		Int:   "Int",
		Uint:  "Uint",
		Float: "Float",
	}
)

type NumberType byte

func (n NumberType) Name() string {
	name, ok := _NumberTypeNameMap[n]
	if !ok {
		name = fmt.Sprintf("unknown_NumberType_%d", n)
	}
	return name
}

func (n NumberType) isUndefined() bool {
	return n < _MinNumberTypeValue ||
		n > _MaxNumberTypeValue
}

var (
	_ gob.GobEncoder             = Number{}
	_ gob.GobDecoder             = new(Number)
	_ encoding.BinaryMarshaler   = Number{}
	_ encoding.BinaryUnmarshaler = new(Number)
	_ encoding.TextMarshaler     = Number{}
	_ encoding.TextUnmarshaler   = new(Number)
	_ json.Marshaler             = Number{}
	_ json.Unmarshaler           = new(Number)
)

type Number struct {
	data uint64
	kind NumberType
}

func InitRawNumber(data uint64) Number {
	return Number{
		data: uint64(data),
		kind: Raw,
	}
}

func InitInt64Number(data int64) Number {
	return Number{
		kind: Int,
		data: uint64(data),
	}
}

func InitUint64Number(data uint64) Number {
	return Number{
		kind: Uint,
		data: data,
	}
}

func InitFloat64Number(data float64) Number {
	return Number{
		kind: Float,
		data: math.Float64bits(data),
	}
}

func InitNaNNumber() Number {
	var n Number
	n.setNaN()
	return n
}

func InitInfNumber(signbit bool) Number {
	var n Number
	n.setInf(signbit)
	return n
}

func (n Number) IsFinite() bool {
	if n.kind == Float {
		switch n.data {
		case _NumberNanBits, _NumberInfBits, _NumberNegInfBits:
			return false
		}
	}
	return true
}

func (n Number) IsNaN() bool {
	return n.kind == Float &&
		n.data == _NumberNanBits
}

func (n Number) IsInf() bool {
	if n.kind == Float {
		if n.data == _NumberInfBits || n.data == _NumberNegInfBits {
			return true
		}
	}
	return false
}

func (n Number) Signbit() bool {
	switch n.kind {
	case Uint, Raw:
		return false
	case Int:
		return int64(n.data) < 0
	case Float:
		f64 := math.Float64frombits(n.data)
		return math.Signbit(f64)
	}
	panic("unreachable")
}

func (n Number) Kind() NumberType {
	return n.kind
}

func (n Number) Text() string {
	switch n.kind {
	case Int:
		return strconv.FormatInt(int64(n.data), 10)
	case Uint:
		return strconv.FormatUint(n.data, 10)
	case Float:
		f64 := math.Float64frombits(n.data)
		return strconv.FormatFloat(f64, 'g', -1, 64)
	case Raw:
		return fmt.Sprintf("0x%08x", n.data)
	}
	panic("unreachable")
}

// Equal implements [Value].
func (n Number) Equal(value Value) bool {
	if value.Type() == n.Type() {
		other, ok := value.(Number)

		if ok {
			return (n.data == other.data) &&
				(n.kind == other.kind)
		}
	}
	return false
}

// String implements [Value].
func (n Number) String() string {
	var str strings.Builder
	if n.IsFinite() {
		str.WriteByte('(')
		str.WriteString(n.kind.Name())
		str.WriteByte(')')
	}
	str.WriteString(n.Text())

	return str.String()
}

// Type implements [Value].
func (n Number) Type() string {
	return TypeNumber
}

// GobEncode implements [gob.GobEncoder].
func (n Number) GobEncode() ([]byte, error) {
	return n.MarshalBinary()
}

// GobDecode implements [gob.GobDecoder].
func (n *Number) GobDecode(data []byte) error {
	return n.UnmarshalBinary(data)
}

// MarshalBinary implements [encoding.BinaryMarshaler].
func (n Number) MarshalBinary() ([]byte, error) {
	if n.kind == Float {
		switch n.data {
		case _NumberNanBits:
			return []byte{_NumberFlagNaN}, nil
		case _NumberInfBits:
			return []byte{_NumberFlagInf, 0}, nil
		case _NumberNegInfBits:
			return []byte{_NumberFlagInf, 1}, nil
		}
	}

	enc := []byte{
		byte(n.kind << 4),
		byte(n.data >> 56),
		byte(n.data >> 48),
		byte(n.data >> 40),
		byte(n.data >> 32),
		byte(n.data >> 24),
		byte(n.data >> 16),
		byte(n.data >> 8),
		byte(n.data),
	}
	return enc, nil
}

// UnmarshalBinary implements [encoding.BinaryUnmarshaler].
func (n *Number) UnmarshalBinary(data []byte) error {
	buf := data
	if len(buf) == 0 {
		return errors.New("Number.UnmarshalBinary: no data")
	}

	flag := data[0]
	if flag != 0 && flag <= _NumberFlagMask {
		switch {
		case isFlagNaN(flag):
			if len(data) != 1 {
				return errors.New("Number.UnmarshalBinary: invalid length")
			}
			n.setNaN()
			return nil
		case isFlagInf(flag):
			if len(data) != 2 {
				return errors.New("Number.UnmarshalBinary: invalid length")
			}
			if data[1] > 1 {
				return fmt.Errorf("Number.UnmarshalBinary: invalid sign '%d'", data[1])
			}
			n.setInf(data[1] == 1)
			return nil
		default:
			return fmt.Errorf("Number.UnmarshalBinary: invalid flag '%d'", flag)
		}
	}

	wantLen := /*kind(4 bits) + flag(4 bits)*/ 1 + /*data*/ 8
	if len(buf) != wantLen {
		return errors.New("Number.UnmarshalBinary: invalid length")
	}
	kind := NumberType(buf[0] >> 4)
	if kind.isUndefined() {
		return fmt.Errorf("Number.UnmarshalBinary: invalid NumberType '%d'", kind)
	}

	*n = Number{
		data: uint64(buf[8]) | uint64(buf[7])<<8 | uint64(buf[6])<<16 | uint64(buf[5])<<24 |
			uint64(buf[4])<<32 | uint64(buf[3])<<40 | uint64(buf[2])<<48 | uint64(buf[1])<<56,
		kind: kind,
	}
	return nil
}

// MarshalText implements [encoding.TextMarshaler].
func (n Number) MarshalText() ([]byte, error) {
	return []byte(n.Text()), nil
}

// UnmarshalText implements [encoding.TextUnmarshaler].
func (n *Number) UnmarshalText(text []byte) error {
	err := n.parse(text)
	if err != nil {
		return fmt.Errorf("Number.UnmarshalText: cannot unmarshal %q", text)
	}
	return nil
}

// MarshalJSON implements [json.Marshaler].
func (n Number) MarshalJSON() ([]byte, error) {
	if n.IsNaN() {
		return []byte("null"), nil
	}

	str := n.Text()
	if n.kind == Raw || !n.IsFinite() {
		str = `"` + str + `"`
	}
	return []byte(str), nil
}

// UnmarshalJSON implements [json.Unmarshaler].
func (n *Number) UnmarshalJSON(data []byte) error {
	if data[0] == 'n' && len(data) == 4 && string(data) == "null" {
		n.setNaN()
		return nil
	}

	if len(data) > 2 && data[0] == '"' && data[len(data)-1] == '"' {
		data = data[len(`"`) : len(data)-len(`"`)]
	}
	return n.parse(data)
}

// ToInt implements [IntegerConvertible].
func (n Number) ToInt(to *int) error {
	if to == nil {
		return errors.New("null argument")
	}

	if !n.IsFinite() {
		return errors.New("invalid operation")
	}

	switch n.kind {
	case Raw:
		fallthrough
	case Int:
		i64 := int64(n.data)
		if i64 < math.MinInt || i64 > math.MaxInt {
			return errors.New("out of range")
		}
		*to = int(i64)
		return nil
	case Uint:
		u64 := uint64(n.data)
		if u64 > math.MaxInt {
			return errors.New("out of range")
		}
		*to = int(u64)
		return nil
	case Float:
		f64 := math.Trunc(math.Float64frombits(n.data))
		// NOTE: 64 位元的 math.MaxInt (9223372036854775807) 轉為 float64 時，
		// 因 IEEE 754 精度限制會進位成 9223372036854775808 (即 2^63)。
		// 因此上限必須使用 >= math.MaxInt，而下限 math.MinInt (-2^63) 可被 float64 精確表示。
		if f64 < math.MinInt || f64 > math.MaxInt ||
			(math.MaxInt == math.MaxInt64 && f64 >= float64(math.MaxInt)) {
			return errors.New("out of range")
		}
		*to = int(f64)
		return nil
	}
	panic("unreachable")
}

// ToInt8 implements [IntegerConvertible].
func (n Number) ToInt8(to *int8) error {
	if to == nil {
		return errors.New("null argument")
	}

	if !n.IsFinite() {
		return errors.New("invalid operation")
	}

	switch n.kind {
	case Raw:
		fallthrough
	case Int:
		i64 := int64(n.data)
		if i64 < math.MinInt8 || i64 > math.MaxInt8 {
			return errors.New("out of range")
		}
		*to = int8(i64)
		return nil
	case Uint:
		u64 := uint64(n.data)
		if u64 > math.MaxInt8 {
			return errors.New("out of range")
		}
		*to = int8(u64)
		return nil
	case Float:
		f64 := math.Trunc(math.Float64frombits(n.data))
		if f64 < math.MinInt8 || f64 > math.MaxInt8 {
			return errors.New("out of range")
		}
		*to = int8(f64)
		return nil
	}
	panic("unreachable")
}

// ToInt16 implements [IntegerConvertible].
func (n Number) ToInt16(to *int16) error {
	if to == nil {
		return errors.New("null argument")
	}

	if !n.IsFinite() {
		return errors.New("invalid operation")
	}

	switch n.kind {
	case Raw:
		fallthrough
	case Int:
		i64 := int64(n.data)
		if i64 < math.MinInt16 || i64 > math.MaxInt16 {
			return errors.New("out of range")
		}
		*to = int16(i64)
		return nil
	case Uint:
		u64 := uint64(n.data)
		if u64 > math.MaxInt16 {
			return errors.New("out of range")
		}
		*to = int16(u64)
		return nil
	case Float:
		f64 := math.Trunc(math.Float64frombits(n.data))
		if f64 < math.MinInt16 || f64 > math.MaxInt16 {
			return errors.New("out of range")
		}
		*to = int16(f64)
		return nil
	}
	panic("unreachable")
}

// ToInt32 implements [IntegerConvertible].
func (n Number) ToInt32(to *int32) error {
	if to == nil {
		return errors.New("null argument")
	}

	if !n.IsFinite() {
		return errors.New("invalid operation")
	}

	switch n.kind {
	case Raw:
		fallthrough
	case Int:
		i64 := int64(n.data)
		if i64 < math.MinInt32 || i64 > math.MaxInt32 {
			return errors.New("out of range")
		}
		*to = int32(i64)
		return nil
	case Uint:
		u64 := uint64(n.data)
		if u64 > math.MaxInt32 {
			return errors.New("out of range")
		}
		*to = int32(u64)
		return nil
	case Float:
		f64 := math.Trunc(math.Float64frombits(n.data))
		if f64 < math.MinInt32 || f64 > math.MaxInt32 {
			return errors.New("out of range")
		}
		*to = int32(f64)
		return nil
	}
	panic("unreachable")
}

// ToInt64 implements [IntegerConvertible].
func (n Number) ToInt64(to *int64) error {
	if to == nil {
		return errors.New("null argument")
	}

	if !n.IsFinite() {
		return errors.New("invalid operation")
	}

	switch n.kind {
	case Raw:
		fallthrough
	case Int:
		*to = int64(n.data)
		return nil
	case Uint:
		u64 := uint64(n.data)
		if u64 > math.MaxInt64 {
			return errors.New("out of range")
		}
		*to = int64(u64)
		return nil
	case Float:
		f64 := math.Trunc(math.Float64frombits(n.data))
		// NOTE: math.MaxInt64 (9223372036854775807) 轉為 float64 時，
		// 因 IEEE 754 精度限制會進位成 9223372036854775808 (即 2^63)。
		// 因此上限必須使用 >= math.MaxInt64，而下限 math.MinInt64 (-2^63) 可被 float64 精確表示。
		if f64 < float64(math.MinInt64) || f64 >= float64(math.MaxInt64) {
			return errors.New("out of range")
		}
		*to = int64(f64)
		return nil
	}
	panic("unreachable")
}

// ToUint implements [IntegerConvertible].
func (n Number) ToUint(to *uint) error {
	if to == nil {
		return errors.New("null argument")
	}

	if !n.IsFinite() {
		return errors.New("invalid operation")
	}

	switch n.kind {
	case Int:
		i64 := int64(n.data)
		if i64 < 0 || uint64(i64) > math.MaxUint {
			return errors.New("out of range")
		}
		*to = uint(i64)
		return nil
	case Raw:
		fallthrough
	case Uint:
		u64 := uint64(n.data)
		if u64 > math.MaxUint {
			return errors.New("out of range")
		}
		*to = uint(u64)
		return nil
	case Float:
		f64 := math.Trunc(math.Float64frombits(n.data))
		// NOTE: 64 位元的 math.MaxUint (18446744073709551615) 轉為 float64 時，
		// 因 IEEE 754 精度限制會進位成 18446744073709551616 (即 2^64)。
		// 因此上限必須使用 >= math.MaxUint。
		if f64 < 0 || f64 > math.MaxUint ||
			(math.MaxUint == math.MaxUint64 && f64 >= float64(math.MaxUint)) {
			return errors.New("out of range")
		}
		*to = uint(f64)
		return nil
	}
	panic("unreachable")
}

// ToUint8 implements [IntegerConvertible].
func (n Number) ToUint8(to *uint8) error {
	if to == nil {
		return errors.New("null argument")
	}

	if !n.IsFinite() {
		return errors.New("invalid operation")
	}

	switch n.kind {
	case Int:
		i64 := int64(n.data)
		if i64 < 0 || i64 > math.MaxUint8 {
			return errors.New("out of range")
		}
		*to = uint8(i64)
		return nil
	case Raw:
		fallthrough
	case Uint:
		u64 := uint64(n.data)
		if u64 > math.MaxUint8 {
			return errors.New("out of range")
		}
		*to = uint8(u64)
		return nil
	case Float:
		f64 := math.Trunc(math.Float64frombits(n.data))
		if f64 < 0 || f64 > math.MaxUint8 {
			return errors.New("out of range")
		}
		*to = uint8(f64)
		return nil
	}
	panic("unreachable")
}

// ToUint16 implements [IntegerConvertible].
func (n Number) ToUint16(to *uint16) error {
	if to == nil {
		return errors.New("null argument")
	}

	if !n.IsFinite() {
		return errors.New("invalid operation")
	}

	switch n.kind {
	case Int:
		i64 := int64(n.data)
		if i64 < 0 || i64 > math.MaxUint16 {
			return errors.New("out of range")
		}
		*to = uint16(i64)
		return nil
	case Raw:
		fallthrough
	case Uint:
		u64 := uint64(n.data)
		if u64 > math.MaxUint16 {
			return errors.New("out of range")
		}
		*to = uint16(u64)
		return nil
	case Float:
		f64 := math.Trunc(math.Float64frombits(n.data))
		if f64 < 0 || f64 > math.MaxUint16 {
			return errors.New("out of range")
		}
		*to = uint16(f64)
		return nil
	}
	panic("unreachable")
}

// ToUint32 implements [IntegerConvertible].
func (n Number) ToUint32(to *uint32) error {
	if to == nil {
		return errors.New("null argument")
	}

	if !n.IsFinite() {
		return errors.New("invalid operation")
	}

	switch n.kind {
	case Int:
		i64 := int64(n.data)
		if i64 < 0 || i64 > math.MaxUint32 {
			return errors.New("out of range")
		}
		*to = uint32(i64)
		return nil
	case Raw:
		fallthrough
	case Uint:
		u64 := uint64(n.data)
		if u64 > math.MaxUint32 {
			return errors.New("out of range")
		}
		*to = uint32(u64)
		return nil
	case Float:
		f64 := math.Trunc(math.Float64frombits(n.data))
		if f64 < 0 || f64 > math.MaxUint32 {
			return errors.New("out of range")
		}
		*to = uint32(f64)
		return nil
	}
	panic("unreachable")
}

// ToUint64 implements [IntegerConvertible].
func (n Number) ToUint64(to *uint64) error {
	if to == nil {
		return errors.New("null argument")
	}

	if !n.IsFinite() {
		return errors.New("invalid operation")
	}

	switch n.kind {
	case Int:
		i64 := int64(n.data)
		if i64 < 0 {
			return errors.New("out of range")
		}
		*to = uint64(i64)
		return nil
	case Raw:
		fallthrough
	case Uint:
		*to = n.data
		return nil
	case Float:
		f64 := math.Trunc(math.Float64frombits(n.data))
		// NOTE: math.MaxInt64 (18446744073709551615) 轉為 float64 時，
		// 因 IEEE 754 精度限制會進位成 18446744073709551616 (即 2^64)。
		// 因此上限必須使用 >= math.MaxUint64。
		if f64 < 0 || f64 >= float64(math.MaxUint64) {
			return errors.New("out of range")
		}
		*to = uint64(f64)
		return nil
	}
	panic("unreachable")
}

// ToFloat32 implements [FloatConvertible].
func (n Number) ToFloat32(to *float32) error {
	if to == nil {
		return errors.New("null argument")
	}

	if !n.IsFinite() {
		return errors.New("invalid operation")
	}

	switch n.kind {
	case Int:
		*to = float32(int64(n.data))
		return nil
	case Uint:
		*to = float32(uint64(n.data))
		return nil
	case Raw:
		fallthrough
	case Float:
		f64 := math.Float64frombits(n.data)
		if f64 < -math.MaxFloat32 || f64 > math.MaxFloat32 {
			return errors.New("out of range")
		}
		*to = float32(f64)
		return nil
	}
	panic("unreachable")
}

// ToFloat64 implements [FloatConvertible].
func (n Number) ToFloat64(to *float64) error {
	if to == nil {
		return errors.New("null argument")
	}

	switch n.kind {
	case Int:
		*to = float64(int64(n.data))
		return nil
	case Uint:
		*to = float64(uint64(n.data))
		return nil
	case Raw:
		fallthrough
	case Float:
		*to = math.Float64frombits(n.data)
		return nil
	}
	panic("unreachable")
}

// ToBigInt implements [DecimalConvertible].
func (n Number) ToBigInt(to **big.Int) error {
	if to == nil {
		return errors.New("null argument")
	}

	v := newIf(*to)
	switch n.kind {
	case Int:
		*to = v.SetInt64(int64(n.data))
		return nil
	case Raw:
		fallthrough
	case Uint:

		*to = v.SetUint64(n.data)
		return nil
	case Float:
		f64 := math.Float64frombits(n.data)
		switch {
		case math.IsNaN(f64):
			*to = nil
			return nil
		case math.IsInf(f64, 0):
			return errors.New("invalid operation")
		}
		z := new(big.Rat).SetFloat64(f64)
		if z == nil {
			// We won't get a nil `big.Rat` because non-finite values
			// are handled in a preceding step.
			panic("assert(): `value` should be non-finite values")
		}
		if z.IsInt() {
			*to = v.Set(z.Num())
			return nil
		}
		*to = v.Quo(z.Num(), z.Denom())
		return nil
	}
	panic("unreachable")
}

// ToBigFloat implements [DecimalConvertible].
func (n Number) ToBigFloat(to **big.Float) error {
	if to == nil {
		return errors.New("null argument")
	}

	v := newIf(*to)
	switch n.kind {
	case Int:
		*to = v.SetInt64(int64(n.data))
		return nil
	case Raw:
		fallthrough
	case Uint:
		*to = v.SetUint64(n.data)
		return nil
	case Float:
		f64 := math.Float64frombits(n.data)
		switch {
		case math.IsNaN(f64):
			*to = nil
			return nil
		case math.IsInf(f64, 0):
			fallthrough
		default:
			*to = v.SetFloat64(f64)
			return nil
		}
	}
	panic("unreachable")
}

// ToBigRat implements [DecimalConvertible].
func (n Number) ToBigRat(to **big.Rat) error {
	if to == nil {
		return errors.New("null argument")
	}

	v := newIf(*to)
	switch n.kind {
	case Int:
		*to = v.SetInt64(int64(n.data))
		return nil
	case Raw:
		fallthrough
	case Uint:
		*to = v.SetUint64(n.data)
		return nil
	case Float:
		f64 := math.Float64frombits(n.data)
		switch {
		case math.IsNaN(f64):
			*to = nil
			return nil
		case math.IsInf(f64, 0):
			return errors.New("invalid operation")
		}
		z := v.SetFloat64(f64)
		if z == nil {
			// We won't get a nil `big.Rat` because non-finite values
			// are handled in a preceding step.
			panic("assert(): `value` should be non-finite values")
		}
		*to = v
		return nil
	}
	panic("unreachable")
}

// ToString implements [StringConvertible].
func (n Number) ToString(to *string) error {
	if to == nil {
		return errors.New("null argument")
	}

	*to = n.Text()
	return nil
}

// SetInt64 implements [IntegerAssignable].
func (n *Number) SetInt64(value int64) error {
	n.data = uint64(value)
	n.kind = Int
	return nil
}

// SetUint32 implements [IntegerAssignable].
func (n *Number) SetUint64(value uint64) error {
	n.data = value
	n.kind = Uint
	return nil
}

// SetFloat64 implements [FloatAssignable].
func (n *Number) SetFloat64(value float64) error {
	n.data = math.Float64bits(value)
	n.kind = Float
	return nil
}

// SetBigInt implements [DecimalAssignable].
func (n *Number) SetBigInt(value *big.Int) error {
	if value == nil {
		n.setNaN()
		return nil
	}

	switch {
	case value.IsInt64():
		n.data = uint64(value.Int64())
		n.kind = Int
		return nil
	case value.IsUint64():
		n.data = value.Uint64()
		n.kind = Uint
		return nil
	default:
		f64, _ := value.Float64()
		if !math.IsInf(f64, 0) {
			n.data = math.Float64bits(f64)
			n.kind = Float
			return nil
		}
	}

	return errors.New("out of range")
}

// SetBigFloat implements [DecimalAssignable].
func (n *Number) SetBigFloat(value *big.Float) error {
	if value == nil {
		n.setNaN()
		return nil
	}
	if value.IsInf() {
		n.setInf(value.Signbit())
		return nil
	}

	if value.IsInt() {
		if v, acc := value.Int64(); acc == big.Exact {
			n.data = uint64(v)
			n.kind = Int
			return nil
		}
		if v, acc := value.Uint64(); acc == big.Exact {
			n.data = v
			n.kind = Uint
			return nil
		}
	}

	f64, _ := value.Float64()
	if !math.IsInf(f64, 0) {
		n.data = math.Float64bits(f64)
		n.kind = Float
		return nil
	}
	return errors.New("out of range")
}

// SetBigRat implements [DecimalAssignable].
func (n *Number) SetBigRat(value *big.Rat) error {
	if value == nil {
		n.setNaN()
		return nil
	}

	if value.IsInt() {
		v := value.Num()
		switch {
		case v.IsInt64():
			n.data = uint64(v.Int64())
			n.kind = Int
			return nil
		case v.IsUint64():
			n.data = v.Uint64()
			n.kind = Uint
			return nil
		}
	}

	f64, exact := value.Float64()
	if exact || !math.IsInf(f64, 0) {
		n.data = math.Float64bits(f64)
		n.kind = Float
		return nil
	}
	return errors.New("out of range")
}

// SetString implements [StringAssignable].
func (n *Number) SetString(value string) error {
	return n.parse([]byte(value))
}

func (n *Number) parse(data []byte) error {
	if len(data) == 0 {
		return errors.New("invalid operation")
	}

	hasSign := false
	neg := false
	switch data[0] {
	case '+', '-':
		if data[0] == '-' {
			neg = true
		}
		hasSign = true
		data = data[1:]
	}
	if len(data) == 0 {
		return errors.New("invalid operation")
	}

	// parsing binary, octal, and hexadecimal literals
	if len(data) > 2 && data[0] == '0' {
		switch lowerByte(data[1]) {
		case 'x':
			if bytes.ContainsAny(data[2:], "pP") {
				// parsing data literals like: `0x1p-2`
				f64, err := strconv.ParseFloat(string(data), 64)
				if err != nil {
					return err
				}
				if neg {
					f64 = -f64
				}
				n.trySetFloat64Number(f64)
				return nil
			}
			fallthrough
		case 'b', 'o':
			if hasSign {
				return errors.New("invalid operation")
			}
			// parsing data literals like: `0x677a2fcc40c6`, `0o600`, `0b0100`
			u64, err := strconv.ParseUint(string(data), 0, 64)
			if err != nil {
				return err
			}
			n.kind = Raw
			n.data = u64
			return nil
		}
	}

	s := string(data)
	// is NaN or Inf?
	flag, _ := parseNonFiniteString(s)
	if flag != 0 {
		switch {
		case isFlagNaN(flag):
			n.setNaN()
			return nil
		case isFlagInf(flag):
			n.setInf(neg)
			return nil
		default:
			panic("unreachable")
		}
	}

	// parsing data literals like: `72.4`, `.25`, `1.e+0`, `.12345E+5`
	if strings.Contains(s, ".") || strings.Contains(s, "e") || strings.Contains(s, "E") {
		f64, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return err
		}
		if neg {
			f64 = -f64
		}
		n.trySetFloat64Number(f64)
		return nil
	}

	if offset, found := probeLeadingZerosLength(s); found {
		s = s[offset:]
	}
	if len(s) > 0 {
		u64, err := strconv.ParseUint(s, 0, 64)
		if err == nil {
			if !neg {
				// 0 ~ 9223372036854775807
				if u64 <= math.MaxInt64 {
					n.kind = Int
					n.data = u64
					return nil
				}
				// 9223372036854775808 ~ 18446744073709551615
				n.kind = Uint
				n.data = u64
				return nil
			}
			if neg {
				// -1 ~ -9223372036854775808
				if u64 <= (math.MaxInt64 + 1) {
					n.kind = Int
					n.data = -u64
					return nil
				}
				// -9223372036854775809 ~ -18446744073709551615
				n.kind = Float
				n.data = math.Float64bits(-float64(u64))
				return nil
			}
		}
		f64, err := strconv.ParseFloat(s, 64)
		if err == nil {
			if neg {
				f64 = -f64
			}
			n.data = math.Float64bits(f64)
			n.kind = Float
			return nil
		}
		return err
	}
	return fmt.Errorf("cannot parse %s to Number", s)
}

func (n Number) isInfBitsData() bool {
	return n.data == _NumberInfBits
}

func (n *Number) trySetFloat64Number(data float64) {
	if data > minFloat64Significand && data < maxFloat64Significand {
		if data == math.Trunc(data) {
			n.kind = Int
			n.data = uint64(int64(data))
			return
		}
	}

	n.kind = Float
	n.data = math.Float64bits(data)
}

func (n *Number) setNaN() {
	n.data = _NumberNanBits
	n.kind = Float
}

func (n *Number) setInf(signbit bool) {
	var bits = _NumberInfBits
	if signbit {
		bits = _NumberNegInfBits
	}
	n.data = bits
	n.kind = Float
}
