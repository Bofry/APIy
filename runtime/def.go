package runtime

import (
	"fmt"
	"math/big"
	"reflect"
	"time"
)

const (
	Nanosecond  = time.Nanosecond
	Microsecond = time.Microsecond
	Millisecond = time.Millisecond
	Second      = time.Second
	Minute      = time.Minute
	Hour        = time.Hour
	Day         = Hour * 24
	Week        = Day * 7

	TypeBool      string = "bool"
	TypeNumber    string = "number"
	TypeString    string = "string"
	TypeArray     string = "array"
	TypeObject    string = "object"
	TypeDecimal   string = "decimal"
	TypeDuration  string = "duration"
	TypeTimestamp string = "timestamp"
	TypeUserData  string = "userdata"
)

type (
	Value interface {
		Equal(value Value) bool
		Type() string

		fmt.Stringer
	}

	BoolConvertible interface {
		ToBool(to *bool) error
	}

	IntegerConvertible interface {
		ToInt(to *int) error
		ToInt8(to *int8) error
		ToInt16(to *int16) error
		ToInt32(to *int32) error
		ToInt64(to *int64) error
		ToUint(to *uint) error
		ToUint8(to *uint8) error
		ToUint16(to *uint16) error
		ToUint32(to *uint32) error
		ToUint64(to *uint64) error
	}

	FloatConvertible interface {
		ToFloat32(to *float32) error
		ToFloat64(to *float64) error
	}

	StringConvertible interface {
		ToString(to *string) error
	}

	DecimalConvertible interface {
		ToBigInt(to **big.Int) error
		ToBigFloat(to **big.Float) error
		ToBigRat(to **big.Rat) error
	}

	ReflectConvertible interface {
		AssignTo(to reflect.Value) error
	}

	DurationConvertible interface {
		ToDuration(to *time.Duration) error
	}

	DurationBuilder interface {
		BuildDuration(prec time.Duration) (time.Duration, error)
	}

	TimeConvertible interface {
		ToTime(to *time.Time) error
	}

	BoolAssignable interface {
		SetBool(value bool) error
	}

	IntegerAssignable interface {
		SetInt64(value int64) error
		SetUint64(value uint64) error
	}

	FloatAssignable interface {
		SetFloat64(value float64) error
	}

	StringAssignable interface {
		SetString(value string) error
	}

	DecimalAssignable interface {
		SetBigInt(value *big.Int) error
		SetBigFloat(value *big.Float) error
		SetBigRat(value *big.Rat) error
	}

	DurationAssignable interface {
		SetDuration(value time.Duration) error
	}

	TimeAssignable interface {
		SetTime(value time.Time) error
	}

	ReflectAssignable interface {
		AssignFrom(from reflect.Value) error
	}
)

var (
	_ Value               = UntypedValue{}
	_ BoolConvertible     = UntypedValue{}
	_ IntegerConvertible  = UntypedValue{}
	_ FloatConvertible    = UntypedValue{}
	_ DecimalConvertible  = UntypedValue{}
	_ StringConvertible   = UntypedValue{}
	_ DurationConvertible = UntypedValue{}
	_ TimeConvertible     = UntypedValue{}
	_ BoolAssignable      = new(UntypedValue)
	_ IntegerAssignable   = new(UntypedValue)
	_ FloatAssignable     = new(UntypedValue)
	_ DecimalAssignable   = new(UntypedValue)
	_ StringAssignable    = new(UntypedValue)
	_ DurationAssignable  = new(UntypedValue)
	_ TimeAssignable      = new(UntypedValue)

	_ Value             = Bool(false)
	_ BoolConvertible   = Bool(false)
	_ StringConvertible = Bool(false)
	_ StringAssignable  = new(Bool)
	_ BoolAssignable    = new(Bool)

	_ Value              = Number{}
	_ IntegerConvertible = Number{}
	_ FloatConvertible   = Number{}
	_ DecimalConvertible = Number{}
	_ StringConvertible  = Number{}
	_ IntegerAssignable  = new(Number)
	_ FloatAssignable    = new(Number)
	_ DecimalAssignable  = new(Number)
	_ StringAssignable   = new(Number)

	_ Value              = Decimal{}
	_ IntegerConvertible = Decimal{}
	_ FloatConvertible   = Decimal{}
	_ DecimalConvertible = Decimal{}
	_ StringConvertible  = Decimal{}
	_ IntegerAssignable  = new(Decimal)
	_ FloatAssignable    = new(Decimal)
	_ DecimalAssignable  = new(Decimal)
	_ StringAssignable   = new(Decimal)

	_ Value               = String("")
	_ BoolConvertible     = String("")
	_ IntegerConvertible  = String("")
	_ FloatConvertible    = String("")
	_ StringConvertible   = String("")
	_ DecimalConvertible  = String("")
	_ DurationConvertible = String("")
	_ TimeConvertible     = String("")
	_ BoolAssignable      = new(String)
	_ IntegerAssignable   = new(String)
	_ FloatAssignable     = new(String)
	_ DecimalAssignable   = new(String)
	_ StringAssignable    = new(String)
	_ DurationAssignable  = new(String)
	_ TimeAssignable      = new(String)

	_ Value = Array{}

	_ Value = Object{}

	_ Value = UserData{}

	_ Value               = Duration(0)
	_ IntegerConvertible  = Duration(0)
	_ FloatConvertible    = Duration(0)
	_ DecimalConvertible  = Duration(0)
	_ StringConvertible   = Duration(0)
	_ DurationConvertible = Duration(0)
	_ IntegerAssignable   = new(Duration)
	_ FloatAssignable     = new(Duration)
	_ DecimalAssignable   = new(Duration)
	_ StringAssignable    = new(Duration)
	_ DurationAssignable  = new(Duration)

	_ Value              = Timestamp{}
	_ IntegerConvertible = Timestamp{}
	_ FloatConvertible   = Timestamp{}
	_ DecimalConvertible = Timestamp{}
	_ StringConvertible  = Timestamp{}
	_ TimeConvertible    = Timestamp{}
	_ IntegerAssignable  = new(Timestamp)
	_ FloatAssignable    = new(Timestamp)
	_ DecimalAssignable  = new(Timestamp)
	_ StringAssignable   = new(Timestamp)
	_ TimeAssignable     = new(Timestamp)
)
