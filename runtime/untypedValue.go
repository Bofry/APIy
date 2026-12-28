package runtime

import (
	"math/big"
	"time"
)

type UntypedValue struct {
	val Value
}

func InitUntypedValue(v Value) UntypedValue {
	return UntypedValue{
		val: v,
	}
}

func (v UntypedValue) UnderlyingValue() Value {
	_v, ok := v.val.(UntypedValue)
	if ok {
		return _v.UnderlyingValue()
	}
	return v.val
}

// Equal implements [Value].
func (v UntypedValue) Equal(value Value) bool {
	return v.val.Equal(value)
}

// String implements [Value].
func (v UntypedValue) String() string {
	return v.val.String()
}

// Type implements [Value].
func (v UntypedValue) Type() string {
	return v.val.Type()
}

// ToBool implements [BoolConvertible].
func (v UntypedValue) ToBool(to *bool) error {
	return ConvertToBool(v.val, to)
}

// ToInt implements [IntegerConvertible].
func (v UntypedValue) ToInt(to *int) error {
	return ConvertToInt(v.val, to)
}

// ToInt8 implements [IntegerConvertible].
func (v UntypedValue) ToInt8(to *int8) error {
	return ConvertToInt8(v.val, to)
}

// ToInt16 implements [IntegerConvertible].
func (v UntypedValue) ToInt16(to *int16) error {
	return ConvertToInt16(v.val, to)
}

// ToInt32 implements [IntegerConvertible].
func (v UntypedValue) ToInt32(to *int32) error {
	return ConvertToInt32(v.val, to)
}

// ToInt64 implements [IntegerConvertible].
func (v UntypedValue) ToInt64(to *int64) error {
	return ConvertToInt64(v.val, to)
}

// ToUint implements [IntegerConvertible].
func (v UntypedValue) ToUint(to *uint) error {
	return ConvertToUint(v.val, to)
}

// ToUint8 implements [IntegerConvertible].
func (v UntypedValue) ToUint8(to *uint8) error {
	return ConvertToUint8(v.val, to)
}

// ToUint16 implements [IntegerConvertible].
func (v UntypedValue) ToUint16(to *uint16) error {
	return ConvertToUint16(v.val, to)
}

// ToUint32 implements [IntegerConvertible].
func (v UntypedValue) ToUint32(to *uint32) error {
	return ConvertToUint32(v.val, to)
}

// ToUint64 implements [IntegerConvertible].
func (v UntypedValue) ToUint64(to *uint64) error {
	return ConvertToUint64(v.val, to)
}

// ToFloat32 implements [FloatConvertible].
func (v UntypedValue) ToFloat32(to *float32) error {
	return ConvertToFloat32(v.val, to)
}

// ToFloat64 implements [FloatConvertible].
func (v UntypedValue) ToFloat64(to *float64) error {
	return ConvertToFloat64(v.val, to)
}

// ToBigInt implements [DecimalConvertible].
func (v UntypedValue) ToBigInt(to **big.Int) error {
	return ConvertToBigInt(v.val, to)
}

// ToBigFloat implements [DecimalConvertible].
func (v UntypedValue) ToBigFloat(to **big.Float) error {
	return ConvertToBigFloat(v.val, to)
}

// ToBigRat implements [DecimalConvertible].
func (v UntypedValue) ToBigRat(to **big.Rat) error {
	return ConvertToBigRat(v.val, to)
}

// ToString implements [StringConvertible].
func (v UntypedValue) ToString(to *string) error {
	return ConvertToString(v.val, to)
}

// ToDuration implements [DurationConvertible].
func (v UntypedValue) ToDuration(to *time.Duration) error {
	return ConvertToDuration(v.val, to)
}

// ToTime implements [TimeConvertible].
func (v UntypedValue) ToTime(to *time.Time) error {
	return ConvertToTime(v.val, to)
}

// SetBool implements [BoolAssignable].
func (v *UntypedValue) SetBool(value bool) error {
	if v.val == nil {
		v.val = Bool(false)
	}
	return AssignFromBool(v.val, value)
}

// SetInt64 implements [IntegerAssignable].
func (v *UntypedValue) SetInt64(value int64) error {
	if v.val == nil {
		v.val = Number{}
	}
	return AssignFromInt(v.val, value)
}

// SetUint64 implements [IntegerAssignable].
func (v *UntypedValue) SetUint64(value uint64) error {
	if v.val == nil {
		v.val = Number{}
	}
	return AssignFromUint(v.val, value)
}

// SetFloat64 implements [FloatAssignable].
func (v *UntypedValue) SetFloat64(value float64) error {
	if v.val == nil {
		v.val = Number{}
	}
	return AssignFromFloat(v.val, value)
}

// SetString implements [StringAssignable].
func (v *UntypedValue) SetString(value string) error {
	if v.val == nil {
		v.val = String("")
	}
	return AssignFromString(v.val, value)
}

// SetBigInt implements [DecimalAssignable].
func (v *UntypedValue) SetBigInt(value *big.Int) error {
	if v.val == nil {
		v.val = Decimal{}
	}
	return AssignFromBigInt(v.val, value)
}

// SetBigFloat implements [DecimalAssignable].
func (v *UntypedValue) SetBigFloat(value *big.Float) error {
	if v.val == nil {
		v.val = Decimal{}
	}
	return AssignFromBigFloat(v.val, value)
}

// SetBigRat implements [DecimalAssignable].
func (v *UntypedValue) SetBigRat(value *big.Rat) error {
	if v.val == nil {
		v.val = Decimal{}
	}
	return AssignFromBigRat(v.val, value)
}

// SetDuration implements [DurationAssignable].
func (v *UntypedValue) SetDuration(value time.Duration) error {
	if v.val == nil {
		v.val = Duration(0)
	}
	return AssignFromDuration(v.val, value)
}

// SetTime implements [TimeAssignable].
func (v *UntypedValue) SetTime(value time.Time) error {
	if v.val == nil {
		v.val = Timestamp{prec: baseTimestampPrec}
	}
	return AssignFromTime(v.val, value)
}
