package runtime_test

import (
	"apiy/runtime"
	"bytes"
	"encoding"
	"encoding/gob"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"reflect"
	"testing"
)

var (
	t_NumberAttrubuteTests = []struct {
		data runtime.Number
		want map[ValueMethodToken]bool
	}{
		{runtime.InitRawNumber(0x11),
			map[ValueMethodToken]bool{
				IsFinite: true,
				IsNaN:    false,
				IsInf:    false,
				Signbit:  false,
			},
		},
		{runtime.InitRawNumber(0x8000000000000000),
			map[ValueMethodToken]bool{
				IsFinite: true,
				IsNaN:    false,
				IsInf:    false,
				Signbit:  false,
			},
		},
		{runtime.InitInt64Number(5),
			map[ValueMethodToken]bool{
				IsFinite: true,
				IsNaN:    false,
				IsInf:    false,
				Signbit:  false,
			},
		},
		{runtime.InitInt64Number(-78),
			map[ValueMethodToken]bool{
				IsFinite: true,
				IsNaN:    false,
				IsInf:    false,
				Signbit:  true,
			},
		},
		{runtime.InitFloat64Number(1024e26),
			map[ValueMethodToken]bool{
				IsFinite: true,
				IsNaN:    false,
				IsInf:    false,
				Signbit:  false,
			},
		},
		{runtime.InitFloat64Number(-72.40),
			map[ValueMethodToken]bool{
				IsFinite: true,
				IsNaN:    false,
				IsInf:    false,
				Signbit:  true,
			},
		},
		{runtime.InitNaNNumber(),
			map[ValueMethodToken]bool{
				IsFinite: false,
				IsNaN:    true,
				IsInf:    false,
				Signbit:  false,
			},
		},
		{runtime.InitInfNumber(false),
			map[ValueMethodToken]bool{
				IsFinite: false,
				IsNaN:    false,
				IsInf:    true,
				Signbit:  false,
			},
		},
		{runtime.InitInfNumber(true),
			map[ValueMethodToken]bool{
				IsFinite: false,
				IsNaN:    false,
				IsInf:    true,
				Signbit:  true,
			},
		},
	}

	t_NumberTests = []struct {
		data runtime.Number
		want map[ValueMethodToken]any
	}{
		{runtime.InitRawNumber(0x8000000000000000),
			map[ValueMethodToken]any{
				String:     string("(Raw)0x8000000000000000"),
				ToInt:      int(-9223372036854775808),
				ToInt8:     errors.ErrUnsupported,
				ToInt16:    errors.ErrUnsupported,
				ToInt32:    errors.ErrUnsupported,
				ToInt64:    int64(-9223372036854775808),
				ToUint:     uint(9223372036854775808),
				ToUint8:    errors.ErrUnsupported,
				ToUint16:   errors.ErrUnsupported,
				ToUint32:   errors.ErrUnsupported,
				ToUint64:   uint64(9223372036854775808),
				ToFloat32:  float32(0),
				ToFloat64:  float64(0),
				ToBigInt:   new(big.Int).SetUint64(9223372036854775808),
				ToBigFloat: new(big.Float).SetUint64(9223372036854775808),
				ToBigRat:   new(big.Rat).SetUint64(9223372036854775808),
				ToString:   string("0x8000000000000000"),
			},
		},
		{runtime.InitInt64Number(64),
			map[ValueMethodToken]any{
				String:     string("(Int)64"),
				ToInt:      int(64),
				ToInt8:     int8(64),
				ToInt16:    int16(64),
				ToInt32:    int32(64),
				ToInt64:    int64(64),
				ToUint:     uint(64),
				ToUint8:    uint8(64),
				ToUint16:   uint16(64),
				ToUint32:   uint32(64),
				ToUint64:   uint64(64),
				ToFloat32:  float32(64),
				ToFloat64:  float64(64),
				ToBigInt:   big.NewInt(64),
				ToBigFloat: big.NewFloat(64),
				ToBigRat:   big.NewRat(64, 1),
				ToString:   string("64"),
			},
		},
		{runtime.InitInt64Number(-128),
			map[ValueMethodToken]any{
				String:     string("(Int)-128"),
				ToInt:      int(-128),
				ToInt8:     int8(-128),
				ToInt16:    int16(-128),
				ToInt32:    int32(-128),
				ToInt64:    int64(-128),
				ToUint:     errors.ErrUnsupported,
				ToUint8:    errors.ErrUnsupported,
				ToUint16:   errors.ErrUnsupported,
				ToUint32:   errors.ErrUnsupported,
				ToUint64:   errors.ErrUnsupported,
				ToFloat32:  float32(-128),
				ToFloat64:  float64(-128),
				ToBigInt:   big.NewInt(-128),
				ToBigFloat: big.NewFloat(-128),
				ToBigRat:   big.NewRat(-128, 1),
				ToString:   string("-128"),
			},
		},
		{runtime.InitFloat64Number(72.40),
			map[ValueMethodToken]any{
				String:     string("(Float)72.4"),
				ToInt:      int(72),
				ToInt8:     int8(72),
				ToInt16:    int16(72),
				ToInt32:    int32(72),
				ToInt64:    int64(72),
				ToUint:     uint(72),
				ToUint8:    uint8(72),
				ToUint16:   uint16(72),
				ToUint32:   uint32(72),
				ToUint64:   uint64(72),
				ToFloat32:  float32(72.4),
				ToFloat64:  float64(72.4),
				ToBigInt:   big.NewInt(72),
				ToBigFloat: big.NewFloat(72.4),
				ToBigRat:   new(big.Rat).SetFloat64(72.40),
				ToString:   string("72.4"),
			},
		},
		{runtime.InitFloat64Number(-56.80),
			map[ValueMethodToken]any{
				String:     string("(Float)-56.8"),
				ToInt:      int(-56),
				ToInt8:     int8(-56),
				ToInt16:    int16(-56),
				ToInt32:    int32(-56),
				ToInt64:    int64(-56),
				ToUint:     errors.ErrUnsupported,
				ToUint8:    errors.ErrUnsupported,
				ToUint16:   errors.ErrUnsupported,
				ToUint32:   errors.ErrUnsupported,
				ToUint64:   errors.ErrUnsupported,
				ToFloat32:  float32(-56.8),
				ToFloat64:  float64(-56.8),
				ToBigInt:   big.NewInt(-56),
				ToBigFloat: big.NewFloat(-56.8),
				ToBigRat:   new(big.Rat).SetFloat64(-56.80),
				ToString:   string("-56.8"),
			},
		},
		{runtime.InitNaNNumber(),
			map[ValueMethodToken]any{
				String:     string("NaN"),
				ToInt:      errors.ErrUnsupported,
				ToInt8:     errors.ErrUnsupported,
				ToInt16:    errors.ErrUnsupported,
				ToInt32:    errors.ErrUnsupported,
				ToInt64:    errors.ErrUnsupported,
				ToUint:     errors.ErrUnsupported,
				ToUint8:    errors.ErrUnsupported,
				ToUint16:   errors.ErrUnsupported,
				ToUint32:   errors.ErrUnsupported,
				ToUint64:   errors.ErrUnsupported,
				ToFloat32:  errors.ErrUnsupported,
				ToFloat64:  math.NaN(),
				ToBigInt:   (*big.Int)(nil),
				ToBigFloat: (*big.Float)(nil),
				ToBigRat:   (*big.Rat)(nil),
				ToString:   string("NaN"),
			},
		},
		{runtime.InitInfNumber(false),
			map[ValueMethodToken]any{
				String:     string("+Inf"),
				ToInt:      errors.ErrUnsupported,
				ToInt8:     errors.ErrUnsupported,
				ToInt16:    errors.ErrUnsupported,
				ToInt32:    errors.ErrUnsupported,
				ToInt64:    errors.ErrUnsupported,
				ToUint:     errors.ErrUnsupported,
				ToUint8:    errors.ErrUnsupported,
				ToUint16:   errors.ErrUnsupported,
				ToUint32:   errors.ErrUnsupported,
				ToUint64:   errors.ErrUnsupported,
				ToFloat32:  errors.ErrUnsupported,
				ToFloat64:  math.Inf(0),
				ToBigInt:   errors.ErrUnsupported,
				ToBigFloat: new(big.Float).SetInf(false),
				ToBigRat:   errors.ErrUnsupported,
				ToString:   string("+Inf"),
			},
		},
		{runtime.InitInfNumber(true),
			map[ValueMethodToken]any{
				String:     string("-Inf"),
				ToInt:      errors.ErrUnsupported,
				ToInt8:     errors.ErrUnsupported,
				ToInt16:    errors.ErrUnsupported,
				ToInt32:    errors.ErrUnsupported,
				ToInt64:    errors.ErrUnsupported,
				ToUint:     errors.ErrUnsupported,
				ToUint8:    errors.ErrUnsupported,
				ToUint16:   errors.ErrUnsupported,
				ToUint32:   errors.ErrUnsupported,
				ToUint64:   errors.ErrUnsupported,
				ToFloat32:  errors.ErrUnsupported,
				ToFloat64:  math.Inf(-1),
				ToBigInt:   errors.ErrUnsupported,
				ToBigFloat: new(big.Float).SetInf(true),
				ToBigRat:   errors.ErrUnsupported,
				ToString:   string("-Inf"),
			},
		},
	}

	t_NumberIntegerAssignableTests = []struct {
		data        any
		assignToken ValueMethodToken
		want        any
	}{
		{int64(64), SetInt64, runtime.InitInt64Number(64)},
		{uint64(64), SetUint64, runtime.InitUint64Number(64)},
		{int64(-5), SetInt64, runtime.InitInt64Number(-5)},
	}

	t_NumberFloatAssignableTests = []struct {
		data float64
		want any
	}{
		{float64(0), runtime.InitFloat64Number(0)},
		{float64(72.40), runtime.InitFloat64Number(72.40)},
		{math.NaN(), runtime.InitFloat64Number(math.NaN())},
		{math.Inf(0), runtime.InitFloat64Number(math.Inf(0))},
		{math.Inf(-1), runtime.InitFloat64Number(math.Inf(-1))},
	}

	t_NumberDecimalAssignableTests = []struct {
		data        any
		assignToken ValueMethodToken
		want        any
	}{
		{big.NewInt(64), SetBigInt, runtime.InitInt64Number(64)},
		{big.NewFloat(64), SetBigFloat, runtime.InitInt64Number(64)},
		{big.NewRat(64, 1), SetBigRat, runtime.InitInt64Number(64)},
		{(*big.Int)(nil), SetBigInt, runtime.InitFloat64Number(math.NaN())},
		{new(big.Int).SetInt64(-9223372036854775808), SetBigInt, runtime.InitInt64Number(-9223372036854775808)},
		{__BigIntFromString("-9223372036854775809"), SetBigInt, runtime.InitFloat64Number(-9223372036854775809)},
		{new(big.Int).SetUint64(9223372036854775808), SetBigInt, runtime.InitUint64Number(9223372036854775808)},
		{new(big.Int).SetUint64(18446744073709551615), SetBigInt, runtime.InitUint64Number(18446744073709551615)},
		{__BigIntFromString("18446744073709551616"), SetBigInt, runtime.InitFloat64Number(18446744073709551616)},
		{(*big.Float)(nil), SetBigFloat, runtime.InitFloat64Number(math.NaN())},
		{new(big.Float).SetInf(false), SetBigFloat, runtime.InitFloat64Number(math.Inf(0))},
		{new(big.Float).SetInf(true), SetBigFloat, runtime.InitFloat64Number(math.Inf(-1))},
		{new(big.Float).SetInt64(-9223372036854775808), SetBigFloat, runtime.InitInt64Number(-9223372036854775808)},
		{__BigFloatFromString("-9223372036854775809"), SetBigFloat, runtime.InitFloat64Number(-9223372036854775809)},
		{new(big.Float).SetUint64(9223372036854775808), SetBigFloat, runtime.InitUint64Number(9223372036854775808)},
		{new(big.Float).SetUint64(18446744073709551615), SetBigFloat, runtime.InitUint64Number(18446744073709551615)},
		{__BigFloatFromString("18446744073709551616"), SetBigFloat, runtime.InitFloat64Number(18446744073709551616)},
		{(*big.Rat)(nil), SetBigRat, runtime.InitFloat64Number(math.NaN())},
		{new(big.Rat).SetInt64(-9223372036854775808), SetBigRat, runtime.InitInt64Number(-9223372036854775808)},
		{__BigRatFromString("-9223372036854775809"), SetBigRat, runtime.InitFloat64Number(-9223372036854775809)},
		{new(big.Rat).SetUint64(9223372036854775808), SetBigRat, runtime.InitUint64Number(9223372036854775808)},
		{new(big.Rat).SetUint64(18446744073709551615), SetBigRat, runtime.InitUint64Number(18446744073709551615)},
		{__BigRatFromString("18446744073709551616"), SetBigRat, runtime.InitFloat64Number(18446744073709551616)},
	}

	t_NumberMarshalBinaryTests = []struct {
		data   runtime.Number
		binary []byte
	}{
		{runtime.InitNaNNumber(), []byte{1}},
		{runtime.InitRawNumber(0x7ff8000000000001), []byte{0, 127, 248, 0, 0, 0, 0, 0, 1}},
		{runtime.InitInt64Number(0x7ff8000000000001), []byte{16, 127, 248, 0, 0, 0, 0, 0, 1}},
		{runtime.InitUint64Number(0x7ff8000000000001), []byte{32, 127, 248, 0, 0, 0, 0, 0, 1}},
		{runtime.InitInfNumber(false), []byte{2, 0}},
		{runtime.InitRawNumber(0x7ff0000000000000), []byte{0, 127, 240, 0, 0, 0, 0, 0, 0}},
		{runtime.InitInt64Number(0x7ff0000000000000), []byte{16, 127, 240, 0, 0, 0, 0, 0, 0}},
		{runtime.InitUint64Number(0x7ff0000000000000), []byte{32, 127, 240, 0, 0, 0, 0, 0, 0}},
		{runtime.InitInfNumber(true), []byte{2, 1}},
		{runtime.InitRawNumber(0xfff0000000000000), []byte{0, 255, 240, 0, 0, 0, 0, 0, 0}},
		{runtime.InitInt64Number(__ToInt64(0xfff0000000000000)), []byte{16, 255, 240, 0, 0, 0, 0, 0, 0}},
		{runtime.InitUint64Number(0xfff0000000000000), []byte{32, 255, 240, 0, 0, 0, 0, 0, 0}},
		{runtime.InitInt64Number(0), []byte{16, 0, 0, 0, 0, 0, 0, 0, 0}},
		{runtime.InitRawNumber(0b11), []byte{0, 0, 0, 0, 0, 0, 0, 0, 3}},
		{runtime.InitFloat64Number(float64(170141183460469231731687303715884105727)), []byte{48, 71, 224, 0, 0, 0, 0, 0, 0}},
		{runtime.InitFloat64Number(72.4), []byte{48, 64, 82, 25, 153, 153, 153, 153, 154}},
	}

	t_NumberUnmarshalBadBinaryDataTests = []struct {
		reason string
		binary []byte
	}{
		{"no_data", []byte{}},
		{"nan_extra_bytes", []byte{1, 0}},
		{"inf_missing_sign", []byte{2}},
		{"inf_invalid_sign", []byte{2, 2}},
		{"inf_extra_bytes", []byte{2, 0, 0}},
		{"invalid_length(size=8)", []byte{0, 0, 0, 0, 0, 0, 0, 0}},
		{"invalid_length(size=11)", []byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1}},
		{"invalid_flag(3)", []byte{3, 0, 0, 0, 0, 0, 0, 0, 0}},
		{"invalid_NumberType(4)", []byte{64, 0, 0, 0, 0, 0, 0, 0, 0}},
	}

	t_NumberMarshalTextTests = []struct {
		source runtime.Number
		want   []byte
	}{
		{runtime.InitNaNNumber(), []byte("NaN")},
		{runtime.InitInfNumber(false), []byte("+Inf")},
		{runtime.InitInfNumber(true), []byte("-Inf")},
		{runtime.InitInt64Number(0), []byte("0")},
		{runtime.InitRawNumber(0b11), []byte("0x00000003")},
		{runtime.InitFloat64Number(float64(170141183460469231731687303715884105727)), []byte("1.7014118346046923e+38")},
		{runtime.InitFloat64Number(72.4), []byte("72.4")},
	}

	t_NumberUnmarshalTextTests = []struct {
		data []byte
		want any
	}{
		{[]byte("0b11"), runtime.InitRawNumber(0b11)},
		{[]byte("-42"), runtime.InitInt64Number(-42)},
		{[]byte("-0600"), runtime.InitInt64Number(-600)},
		{[]byte("0b0100"), runtime.InitRawNumber(4)},
		// see: https://go.dev/ref/spec#Integer_literals
		{[]byte("42"), runtime.InitInt64Number(42)},
		{[]byte("4_2"), runtime.InitInt64Number(42)},
		{[]byte("0600"), runtime.InitInt64Number(600)},
		{[]byte("0900"), runtime.InitInt64Number(900)},
		{[]byte("0_600"), runtime.InitInt64Number(600)},
		{[]byte("+0x10"), errors.ErrUnsupported},
		{[]byte("-0x10"), errors.ErrUnsupported},
		{[]byte("0XBadFace"), runtime.InitRawNumber(0x0badface)},
		{[]byte("0xBadFace"), runtime.InitRawNumber(0x0badface)},
		{[]byte("0xBad_Face"), runtime.InitRawNumber(0x0badface)},
		{[]byte("0o600"), runtime.InitRawNumber(uint64(0o600))},
		{[]byte("0O600"), runtime.InitRawNumber(uint64(0o600))},
		{[]byte("0x677a2fcc40c6"), runtime.InitRawNumber(uint64(0x677a2fcc40c6))},
		{[]byte("0x_67_7a_2f_cc_40_c6"), runtime.InitRawNumber(uint64(0x677a2fcc40c6))},
		{[]byte("170141183460469231731687303715884105727"), runtime.InitFloat64Number(float64(170141183460469231731687303715884105727))},
		{[]byte("170_141183_460469_231731_687303_715884_105727"), runtime.InitFloat64Number(float64(170141183460469231731687303715884105727))},
		{[]byte("_42"), errors.ErrUnsupported},        // an identifier, not an integer literal
		{[]byte("42_"), errors.ErrUnsupported},        // invalid: _ must separate successive digits
		{[]byte("4__2"), errors.ErrUnsupported},       // invalid: only one _ at a time
		{[]byte("0_xBadFace"), errors.ErrUnsupported}, // invalid: _ must separate successive digits
		// see: https://go.dev/ref/spec#Floating-point_literals
		{[]byte("0."), runtime.InitInt64Number(0)}, // cast to int64 automatically
		{[]byte("72.40"), runtime.InitFloat64Number(72.40)},
		{[]byte("072.40"), runtime.InitFloat64Number(72.40)},
		{[]byte("2.71828"), runtime.InitFloat64Number(2.71828)},
		{[]byte("1.e+0"), runtime.InitInt64Number(1)}, // cast to int64 automatically
		{[]byte("6.67428e-11"), runtime.InitFloat64Number(6.67428e-11)},
		{[]byte("1E6"), runtime.InitInt64Number(1e6)}, // cast to int64 automatically
		{[]byte(".25"), runtime.InitFloat64Number(.25)},
		{[]byte(".12345E+5"), runtime.InitInt64Number(.12345e+5)}, // cast to int64 automatically
		{[]byte("0x1p-2"), runtime.InitFloat64Number(0.25)},
		{[]byte("0x2.p10"), runtime.InitInt64Number(2048.0)}, // cast to int64 automatically
		{[]byte("0x1.Fp+0"), runtime.InitFloat64Number(1.9375)},
		{[]byte("0X.8p-0"), runtime.InitFloat64Number(0.5)},
		{[]byte("0X_1FFFP-16"), runtime.InitFloat64Number(0.1249847412109375)},
		{[]byte("0X1FFFP-16"), runtime.InitFloat64Number(0.1249847412109375)},
		{[]byte("0x15e-2"), errors.ErrUnsupported},  // == 0x15e - 2 (integer subtraction)
		{[]byte("0x.p1"), errors.ErrUnsupported},    // invalid: mantissa has no digits
		{[]byte("1p-2"), errors.ErrUnsupported},     // invalid: p exponent requires hexadecimal mantissa
		{[]byte("0x1.5e-2"), errors.ErrUnsupported}, // invalid: hexadecimal mantissa requires p exponent
		{[]byte("1_.5"), errors.ErrUnsupported},     // invalid: _ must separate successive digits
		{[]byte("1._5"), errors.ErrUnsupported},     // invalid: _ must separate successive digits
		{[]byte("1.5_e1"), errors.ErrUnsupported},   // invalid: _ must separate successive digits
		{[]byte("1.5e_1"), errors.ErrUnsupported},   // invalid: _ must separate successive digits
		{[]byte("1.5e1_"), errors.ErrUnsupported},   // invalid: _ must separate successive digits
		// number boundary
		{[]byte("0"), runtime.InitInt64Number(0)},
		{[]byte("-9223372036854775808"), runtime.InitInt64Number(-9223372036854775808)},   // math.MinInt64
		{[]byte("-9223372036854775809"), runtime.InitFloat64Number(-9223372036854775809)}, // math.MinInt64 - 1
		{[]byte("9007199254740990.0"), runtime.InitInt64Number(9007199254740990)},         // maxFloat64Significand - 2, cast to int64 automatically
		{[]byte("9007199254740991.0"), runtime.InitInt64Number(9007199254740991)},         // maxFloat64Significand - 1, cast to int64 automatically
		{[]byte("9007199254740992.0"), runtime.InitFloat64Number(9007199254740992)},       // maxFloat64Significand
		{[]byte("9007199254740993.0"), runtime.InitFloat64Number(9007199254740992)},       // maxFloat64Significand + 1
		{[]byte("-9007199254740990.0"), runtime.InitInt64Number(-9007199254740990)},       // minFloat64Significand + 2, cast to int64 automatically
		{[]byte("-9007199254740991.0"), runtime.InitInt64Number(-9007199254740991)},       // minFloat64Significand + 1, cast to int64 automatically
		{[]byte("-9007199254740992.0"), runtime.InitFloat64Number(-9007199254740992)},     // minFloat64Significand
		{[]byte("-9007199254740993.0"), runtime.InitFloat64Number(-9007199254740992)},     // minFloat64Significand - 1
		{[]byte("9223372036854775807"), runtime.InitInt64Number(9223372036854775807)},     // math.MaxInt64
		{[]byte("9223372036854775808"), runtime.InitUint64Number(9223372036854775808)},    // math.MaxInt64 + 1
		{[]byte("18446744073709551615"), runtime.InitUint64Number(18446744073709551615)},  // math.MaxUint64
		{[]byte("18446744073709551616"), runtime.InitFloat64Number(18446744073709551616)}, // math.MaxUint64 + 1
		// special
		{[]byte("NaN"), runtime.InitNaNNumber()},
		{[]byte("nan"), runtime.InitNaNNumber()},
		{[]byte("inf"), runtime.InitInfNumber(false)},
		{[]byte("+inf"), runtime.InitInfNumber(false)},
		{[]byte("-inf"), runtime.InitInfNumber(true)},
		{[]byte("infxxx"), errors.ErrUnsupported},
		{[]byte("Infinityjunk"), errors.ErrUnsupported},
		{[]byte("NaNtail"), errors.ErrUnsupported},
	}

	t_NumberMarshalJSONTests = []struct {
		source runtime.Number
		want   []byte
	}{
		{runtime.InitNaNNumber(), []byte("null")},
		{runtime.InitInfNumber(false), []byte("\"+Inf\"")},
		{runtime.InitInfNumber(true), []byte("\"-Inf\"")},
		{runtime.InitInt64Number(0), []byte("0")},
		{runtime.InitRawNumber(0b11), []byte("\"0x00000003\"")},
		{runtime.InitFloat64Number(float64(170141183460469231731687303715884105727)), []byte("1.7014118346046923e+38")},
		{runtime.InitFloat64Number(72.4), []byte("72.4")},
	}

	t_NumberUnmarshalJSONTests = append(t_NumberUnmarshalTextTests, []struct {
		data []byte
		want any
	}{
		{[]byte("null"), runtime.InitNaNNumber()},
	}...)
)

func TestNumber_Attributes(t *testing.T) {
	for i, tc := range t_NumberAttrubuteTests {
		t.Run(fmt.Sprintf("testcase#%2d:%s", i, tc.data.String()), func(t *testing.T) {

			{
				method := IsFinite
				want, ok := tc.want[method]
				if ok {
					got := tc.data.IsFinite()
					if got != want {
						t.Errorf("expected (method %s): %v, got: %v", method, want, got)
					}
				}
			}
			{
				method := IsNaN
				want, ok := tc.want[method]
				if ok {
					got := tc.data.IsNaN()
					if got != want {
						t.Errorf("expected (method %s): %v, got: %v", method, want, got)
					}
				}
			}
			{
				method := IsInf
				want, ok := tc.want[method]
				if ok {
					got := tc.data.IsInf()
					if got != want {
						t.Errorf("expected (method %s): %v, got: %v", method, want, got)
					}
				}
			}
			{
				method := Signbit
				want, ok := tc.want[method]
				if ok {
					got := tc.data.Signbit()
					if got != want {
						t.Errorf("expected (method %s): %v, got: %v", method, want, got)
					}
				}
			}
		})
	}
}

func TestNumber_String(t *testing.T) {
	for i, tc := range t_NumberTests {
		t.Run(fmt.Sprintf("testcase#%2d:%s", i, tc.data.String()), func(t *testing.T) {
			stringer := fmt.Stringer(tc.data)

			want, ok := tc.want[String]
			if ok {
				got := stringer.String()
				_want, ok := want.(string)
				if !ok {
					t.Fatalf("fatal: must be type %T(%[1]v), but not %[2]T(%[2]v)", got, want)
				}
				if got != _want {
					t.Errorf("expected: %v, got: %v", want, got)
				}
			}
		})
	}
}

func TestNumber_IntegerConvertible(t *testing.T) {
	for i, tc := range t_NumberTests {
		t.Run(fmt.Sprintf("testcase#%2d:%s", i, tc.data.String()), func(t *testing.T) {
			converter := runtime.IntegerConvertible(tc.data)

			{
				method := ToInt
				want, ok := tc.want[method]
				if ok {
					var got int
					err := converter.ToInt(&got)
					if err != nil {
						// the expected value must be type error
						if _, ok := want.(error); !ok {
							t.Errorf("expected (method %s): %v, got: %v", method, want, err)
						}
					} else {
						_want, ok := want.(int)
						if !ok {
							t.Fatalf("fatal: (method %s) must be type %T, but not %[3]T(%[3]v)", method, got, want)
						}
						if got != _want {
							t.Errorf("expected (method %s): %v, got: %v", method, want, got)
						}
					}
				}
			}
			{
				method := ToInt8
				want, ok := tc.want[method]
				if ok {
					var got int8
					err := converter.ToInt8(&got)
					if err != nil {
						// the expected value must be type error
						if _, ok := want.(error); !ok {
							t.Errorf("expected (method %s): %v, got: %v", method, want, err)
						}
					} else {
						_want, ok := want.(int8)
						if !ok {
							t.Fatalf("fatal: (method %s) must be type %T, but not %[3]T(%[3]v)", method, got, want)
						}
						if got != _want {
							t.Errorf("expected (method %s): %v, got: %v", method, want, got)
						}
					}
				}
			}
			{
				method := ToInt16
				want, ok := tc.want[method]
				if ok {
					var got int16
					err := converter.ToInt16(&got)
					if err != nil {
						// the expected value must be type error
						if _, ok := want.(error); !ok {
							t.Errorf("expected (method %s): %v, got: %v", method, want, err)
						}
					} else {
						_want, ok := want.(int16)
						if !ok {
							t.Fatalf("fatal: (method %s) must be type %T, but not %[3]T(%[3]v)", method, got, want)
						}
						if got != _want {
							t.Errorf("expected (method %s): %v, got: %v", method, want, got)
						}
					}
				}
			}
			{
				method := ToInt32
				want, ok := tc.want[method]
				if ok {
					var got int32
					err := converter.ToInt32(&got)
					if err != nil {
						// the expected value must be type error
						if _, ok := want.(error); !ok {
							t.Errorf("expected (method %s): %v, got: %v", method, want, err)
						}
					} else {
						_want, ok := want.(int32)
						if !ok {
							t.Fatalf("fatal: (method %s) must be type %T, but not %[3]T(%[3]v)", method, got, want)
						}
						if got != _want {
							t.Errorf("expected (method %s): %v, got: %v", method, want, got)
						}
					}
				}
			}
			{
				method := ToInt64
				want, ok := tc.want[method]
				if ok {
					var got int64
					err := converter.ToInt64(&got)
					if err != nil {
						// the expected value must be type error
						if _, ok := want.(error); !ok {
							t.Errorf("expected (method %s): %v, got: %v", method, want, err)
						}
					} else {
						_want, ok := want.(int64)
						if !ok {
							t.Fatalf("fatal: (method %s) must be type %T, but not %[3]T(%[3]v)", method, got, want)
						}
						if got != _want {
							t.Errorf("expected (method %s): %v, got: %v", method, want, got)
						}
					}
				}
			}
			{
				method := ToUint
				want, ok := tc.want[method]
				if ok {
					var got uint
					err := converter.ToUint(&got)
					if err != nil {
						// the expected value must be type error
						if _, ok := want.(error); !ok {
							t.Errorf("expected (method %s): %v, got: %v", method, want, err)
						}
					} else {
						_want, ok := want.(uint)
						if !ok {
							t.Fatalf("fatal: (method %s) must be type %T, but not %[3]T(%[3]v)", method, got, want)
						}
						if got != _want {
							t.Errorf("expected (method %s): %v, got: %v", method, want, got)
						}
					}
				}
			}
			{
				method := ToUint8
				want, ok := tc.want[method]
				if ok {
					var got uint8
					err := converter.ToUint8(&got)
					if err != nil {
						// the expected value must be type error
						if _, ok := want.(error); !ok {
							t.Errorf("expected (method %s): %v, got: %v", method, want, err)
						}
					} else {
						_want, ok := want.(uint8)
						if !ok {
							t.Fatalf("fatal: (method %s) must be type %T, but not %[3]T(%[3]v)", method, got, want)
						}
						if got != _want {
							t.Errorf("expected (method %s): %v, got: %v", method, want, got)
						}
					}
				}
			}
			{
				method := ToUint16
				want, ok := tc.want[method]
				if ok {
					var got uint16
					err := converter.ToUint16(&got)
					if err != nil {
						// the expected value must be type error
						if _, ok := want.(error); !ok {
							t.Errorf("expected (method %s): %v, got: %v", method, want, err)
						}
					} else {
						_want, ok := want.(uint16)
						if !ok {
							t.Fatalf("fatal: (method %s) must be type %T, but not %[3]T(%[3]v)", method, got, want)
						}
						if got != _want {
							t.Errorf("expected (method %s): %v, got: %v", method, want, got)
						}
					}
				}
			}
			{
				method := ToUint32
				want, ok := tc.want[method]
				if ok {
					var got uint32
					err := converter.ToUint32(&got)
					if err != nil {
						// the expected value must be type error
						if _, ok := want.(error); !ok {
							t.Errorf("expected (method %s): %v, got: %v", method, want, err)
						}
					} else {
						_want, ok := want.(uint32)
						if !ok {
							t.Fatalf("fatal: (method %s) must be type %T, but not %[3]T(%[3]v)", method, got, want)
						}
						if got != _want {
							t.Errorf("expected (method %s): %v, got: %v", method, want, got)
						}
					}
				}
			}
			{
				method := ToUint64
				want, ok := tc.want[method]
				if ok {
					var got uint64
					err := converter.ToUint64(&got)
					if err != nil {
						// the expected value must be type error
						if _, ok := want.(error); !ok {
							t.Errorf("expected (method %s): %v, got: %v", method, want, err)
						}
					} else {
						_want, ok := want.(uint64)
						if !ok {
							t.Fatalf("fatal: (method %s) must be type %T, but not %[3]T(%[3]v)", method, got, want)
						}
						if got != _want {
							t.Errorf("expected (method %s): %v, got: %v", method, want, got)
						}
					}
				}
			}
		})
	}
}

func TestNumber_FloatConvertible(t *testing.T) {
	for i, tc := range t_NumberTests {
		t.Run(fmt.Sprintf("testcase#%2d:%s", i, tc.data.String()), func(t *testing.T) {
			converter := runtime.FloatConvertible(tc.data)

			{
				method := ToFloat32
				want, ok := tc.want[method]
				if ok {
					var got float32
					err := converter.ToFloat32(&got)
					if err != nil {
						// the expected value must be type error
						if _, ok := want.(error); !ok {
							t.Errorf("expected (method %s): %v, got: %v", method, want, err)
						}
					} else {
						_want, ok := want.(float32)
						if !ok {
							t.Fatalf("fatal: (method %s) must be type %T, but not %[3]T(%[3]v)", method, got, want)
						}
						if got != _want {
							t.Errorf("expected (method %s): %v, got: %v", method, want, got)
						}
					}
				}
			}
			{
				method := ToFloat64
				want, ok := tc.want[method]
				if ok {
					var got float64
					err := converter.ToFloat64(&got)
					if err != nil {
						// the expected value must be type error
						if _, ok := want.(error); !ok {
							t.Errorf("expected (method %s): %v, got: %v", method, want, err)
						}
					} else {
						_want, ok := want.(float64)
						if !ok {
							t.Fatalf("fatal: (method %s) must be type %T, but not %[3]T(%[3]v)", method, got, want)
						}
						if (math.IsNaN(_want) && !math.IsNaN(got)) || (!math.IsNaN(_want) && got != _want) {
							t.Errorf("expected (method %s): %v, got: %v", method, want, got)
						}
					}
				}
			}

		})
	}
}

func TestNumber_DecimalConvertible(t *testing.T) {
	for i, tc := range t_NumberTests {
		t.Run(fmt.Sprintf("testcase#%2d:%s", i, tc.data.String()), func(t *testing.T) {
			converter := runtime.DecimalConvertible(tc.data)

			{
				method := ToBigInt
				want, ok := tc.want[method]
				if ok {
					var got *big.Int
					err := converter.ToBigInt(&got)
					if err != nil {
						// the expected value must be type error
						if _, ok := want.(error); !ok {
							t.Errorf("expected (method %s): %v, got: %v", method, want, err)
						}
					} else {
						_want, ok := want.(*big.Int)
						if !ok {
							t.Fatalf("fatal: (method %s) must be type %T, but not %[3]T(%[3]v)", method, got, want)
						}
						if (_want == nil && got != nil) || (_want != nil && got.Cmp(_want) != 0) {
							t.Errorf("expected (method %s): %v, got: %v", method, want, got)
						}
					}
				}
			}
			{
				method := ToBigFloat
				want, ok := tc.want[method]
				if ok {
					var got *big.Float
					err := converter.ToBigFloat(&got)
					if err != nil {
						// the expected value must be type error
						if _, ok := want.(error); !ok {
							t.Errorf("expected (method %s): %v, got: %v", method, want, err)
						}
					} else {
						_want, ok := want.(*big.Float)
						if !ok {
							t.Fatalf("fatal: (method %s) must be type %T, but not %[3]T(%[3]v)", method, got, want)
						}
						if (_want == nil && got != nil) || (_want != nil && got.Cmp(_want) != 0) {
							t.Errorf("expected (method %s): %v, got: %v", method, want, got)
						}
					}
				}
			}
			{
				method := ToBigRat
				want, ok := tc.want[method]
				if ok {
					var got *big.Rat
					err := converter.ToBigRat(&got)
					if err != nil {
						// the expected value must be type error
						if _, ok := want.(error); !ok {
							t.Errorf("expected (method %s): %v, got: %v", method, want, err)
						}
					} else {
						_want, ok := want.(*big.Rat)
						if !ok {
							t.Fatalf("fatal: (method %s) must be type %T, but not %[3]T(%[3]v)", method, got, want)
						}
						if (_want == nil && got != nil) || (_want != nil && got.Cmp(_want) != 0) {
							t.Errorf("expected (method %s): %v, got: %v", method, want, got)
						}
					}
				}
			}

		})
	}
}

func TestNumber_StringConvertible(t *testing.T) {
	for i, tc := range t_NumberTests {
		t.Run(fmt.Sprintf("testcase#%2d:%s", i, tc.data.String()), func(t *testing.T) {
			converter := runtime.StringConvertible(tc.data)

			{
				method := ToString
				want, ok := tc.want[method]
				if ok {
					var got string
					err := converter.ToString(&got)
					if err != nil {
						// the expected value must be type error
						if _, ok := want.(error); !ok {
							t.Errorf("expected (method %s): %v, got: %v", method, want, err)
						}
					} else {
						_want, ok := want.(string)
						if !ok {
							t.Fatalf("fatal: (method %s) must be type %T, but not %[3]T(%[3]v)", method, got, want)
						}
						if got != _want {
							t.Errorf("expected (method %s): %v, got: %v", method, want, got)
						}
					}
				}
			}

		})
	}
}

func TestNumber_IntegerAssignable(t *testing.T) {
	for i, tc := range t_NumberIntegerAssignableTests {
		t.Run(fmt.Sprintf("testcase#%2d:%v", i, tc.data), func(t *testing.T) {
			var (
				got    runtime.Number
				want   = tc.want
				method = tc.assignToken
			)
			assignor := runtime.IntegerAssignable(&got)

			var err error
			switch method {
			case SetInt64:
				value, ok := tc.data.(int64)
				if !ok {
					t.Fatalf("fatal: must be type int64, but not %T", value)
				}
				err = assignor.SetInt64(value)
			case SetUint64:
				value, ok := tc.data.(uint64)
				if !ok {
					t.Fatalf("fatal: must be type int64, but not %T", value)
				}
				err = assignor.SetUint64(value)
			default:
				t.Fatalf("invalid test method token: %s", method)
			}

			if err != nil {
				// the expected value must be type error
				if _, ok := want.(error); !ok {
					t.Errorf("expected (method %s): %v, got: %v", method, want, err)
				}
			} else {
				_want, ok := want.(runtime.Number)
				if !ok {
					t.Fatalf("fatal: (method %s) must be type %T, but not %[3]T(%[3]v)", method, got, want)
				}
				if !got.Equal(_want) {
					t.Errorf("expected (method %s): %v, got: %v", method, want, got)
				}
			}
		})
	}
}

func TestNumber_FloatAssignable(t *testing.T) {
	for i, tc := range t_NumberFloatAssignableTests {
		t.Run(fmt.Sprintf("testcase#%2d:%v", i, tc.data), func(t *testing.T) {
			var (
				got    runtime.Number
				want   = tc.want
				method = SetFloat64
			)
			assignor := runtime.FloatAssignable(&got)

			{
				err := assignor.SetFloat64(tc.data)
				if err != nil {
					// the expected value must be type error
					if _, ok := want.(error); !ok {
						t.Errorf("expected (method %s): %v, got: %v", method, want, err)
					}
				} else {
					_want, ok := want.(runtime.Number)
					if !ok {
						t.Fatalf("fatal: (method %s) must be type %T, but not %[3]T(%[3]v)", method, got, want)
					}
					if !got.Equal(_want) {
						t.Errorf("expected (method %s): %v, got: %v", method, want, got)
					}
				}
			}
		})
	}
}

func TestNumber_DecimalAssignable(t *testing.T) {
	for i, tc := range t_NumberDecimalAssignableTests {
		t.Run(fmt.Sprintf("testcase#%2d:%v", i, tc.data), func(t *testing.T) {
			var (
				got    runtime.Number
				want   = tc.want
				method = tc.assignToken
			)
			assignor := runtime.DecimalAssignable(&got)

			var err error
			switch method {
			case SetBigInt:
				value, ok := tc.data.(*big.Int)
				if !ok {
					t.Fatalf("fatal: must be type *big.Int, but not %T", value)
				}
				err = assignor.SetBigInt(value)
			case SetBigFloat:
				value, ok := tc.data.(*big.Float)
				if !ok {
					t.Fatalf("fatal: must be type *big.Float, but not %T", value)
				}
				err = assignor.SetBigFloat(value)
			case SetBigRat:
				value, ok := tc.data.(*big.Rat)
				if !ok {
					t.Fatalf("fatal: must be type *big.Rat, but not %T", value)
				}
				err = assignor.SetBigRat(value)
			default:
				t.Fatalf("invalid test method token: %s", method)
			}

			if err != nil {
				// the expected value must be type error
				if _, ok := want.(error); !ok {
					t.Errorf("expected (method %s): %v, got: %v", method, want, err)
				}
			} else {
				_want, ok := want.(runtime.Number)
				if !ok {
					t.Fatalf("fatal: (method %s) must be type %T, but not %[3]T(%[3]v)", method, got, want)
				}
				if !got.Equal(_want) {
					t.Errorf("expected (method %s): %v, got: %v", method, want, got)
				}
			}

		})
	}
}

func TestNumber_StringAssignable(t *testing.T) {
	for i, tc := range t_NumberUnmarshalTextTests {
		t.Run(fmt.Sprintf("testcase#%2d:%s", i, string(tc.data)), func(t *testing.T) {
			var (
				got    runtime.Number
				want   = tc.want
				method = SetString
			)
			assignor := runtime.StringAssignable(&got)

			{
				err := assignor.SetString(string(tc.data))
				if err != nil {
					// the expected value must be type error
					if _, ok := want.(error); !ok {
						t.Errorf("expected (method %s): %v, got: %v", method, want, err)
					}
				} else {
					_want, ok := want.(runtime.Number)
					if !ok {
						t.Fatalf("fatal: (method %s) must be type %T, but not %[3]T(%[3]v)", method, got, want)
					}
					if !got.Equal(_want) {
						t.Errorf("expected (method %s): %v, got: %v", method, want, got)
					}
				}
			}
		})
	}
}

func TestNumber_GobEncodeDecode(t *testing.T) {
	for i, tc := range t_NumberMarshalBinaryTests {
		t.Run(fmt.Sprintf("testcase#%2d:%v", i, tc.data), func(t *testing.T) {
			{
				var (
					got  runtime.Number
					want = tc.data
				)
				raw, err := want.GobEncode()
				if err != nil {
					t.Fatalf("failed: %v", err)
				}
				if err := got.GobDecode(raw); err != nil {
					t.Fatalf("failed: %v", err)
				}

				if !got.Equal(want) {
					t.Errorf("expected: %v, got: %v", want, got)
				}
			}

			{
				var (
					buf  bytes.Buffer
					got  runtime.Number
					want = tc.data
				)
				if err := gob.NewEncoder(&buf).Encode(want); err != nil {
					t.Fatalf("failed: %v", err)
				}
				if err := gob.NewDecoder(&buf).Decode(&got); err != nil {
					t.Fatalf("failed: %v", err)
				}
				if !got.Equal(want) {
					t.Errorf("expected: %v, got: %v", want, got)
				}
			}
		})
	}
}

func TestNumber_GobDecodeErrors(t *testing.T) {
	for i, tc := range t_NumberUnmarshalBadBinaryDataTests {
		t.Run(fmt.Sprintf("testcase#%2d:%v", i, tc.reason), func(t *testing.T) {
			var (
				got  runtime.Number
				data = tc.binary
			)
			decoder := gob.GobDecoder(&got)

			err := decoder.GobDecode(data)
			if err == nil {
				// the expected value must be nil
				t.Errorf("expected: error, got: %v", got)
			}
		})
	}
}

func TestNumber_MarshalBinary(t *testing.T) {
	for i, tc := range t_NumberMarshalBinaryTests {
		t.Run(fmt.Sprintf("testcase#%2d:%v", i, tc.data), func(t *testing.T) {
			var (
				data = tc.data
				want = tc.binary
			)

			marshaler := encoding.BinaryMarshaler(data)

			if want != nil {
				got, err := marshaler.MarshalBinary()
				if err != nil {
					t.Errorf("expected: %v, got: %v", nil, err)
				} else {
					if !reflect.DeepEqual(got, want) {
						t.Errorf("expected: %v, got: %v", want, got)
					}
				}
			}
		})
	}
}

func TestNumber_UnmarshalBinary(t *testing.T) {
	for i, tc := range t_NumberMarshalBinaryTests {
		t.Run(fmt.Sprintf("testcase#%2d:%v", i, tc.data), func(t *testing.T) {
			var (
				got  runtime.Number
				want = tc.data
				data = tc.binary
			)
			marshaler := encoding.BinaryUnmarshaler(&got)

			{
				err := marshaler.UnmarshalBinary(data)
				if err != nil {
					// the expected value must be nil
					t.Errorf("expected: %v, got: %v", want, err)
				} else {
					if !reflect.DeepEqual(got, want) {
						t.Errorf("expected: %v, got: %v", want, got)
					}
				}
			}
		})
	}
}

func TestNumber_UnmarshalBinaryErrors(t *testing.T) {
	for i, tc := range t_NumberUnmarshalBadBinaryDataTests {
		t.Run(fmt.Sprintf("testcase#%2d:%v", i, tc.reason), func(t *testing.T) {
			var (
				got  runtime.Number
				data = tc.binary
			)
			marshaler := encoding.BinaryUnmarshaler(&got)

			err := marshaler.UnmarshalBinary(data)
			if err == nil {
				// the expected value must be nil
				t.Errorf("expected: error, got: %v", got)
			}
		})
	}
}

func TestNumber_MarshalText(t *testing.T) {
	for i, tc := range t_NumberMarshalTextTests {
		t.Run(fmt.Sprintf("testcase#%2d:%v", i, tc.source), func(t *testing.T) {
			var (
				source = tc.source
				want   = tc.want
			)
			marshaler := encoding.TextMarshaler(source)

			if want != nil {
				got, err := marshaler.MarshalText()
				if err != nil {
					t.Errorf("expected: %v, got: %v", nil, err)
				} else {
					if !reflect.DeepEqual(got, want) {
						t.Errorf("expected: %v, got: %v", want, got)
					}
				}
			}
		})
	}
}

func TestNumber_UnmarshalText(t *testing.T) {
	for i, tc := range t_NumberUnmarshalTextTests {
		t.Run(fmt.Sprintf("testcase#%2d:%s", i, string(tc.data)), func(t *testing.T) {
			var (
				got  runtime.Number
				want = tc.want
			)
			unmarshaler := encoding.TextUnmarshaler(&got)

			if want != nil {
				err := unmarshaler.UnmarshalText(tc.data)
				if err != nil {
					// the expected value must be type error
					if _, ok := want.(error); !ok {
						t.Errorf("expected: %v, got: %v", want, err)
					}
				} else {
					_want, ok := want.(runtime.Number)
					if !ok {
						t.Fatalf("fatal: must be type %T(%[1]v), but not %[2]T(%[2]v)", got, want)
					}
					if !got.Equal(_want) {
						t.Errorf("expected: %v, got: %v", want, got)
					}
				}
			}

		})
	}
}

func TestNumber_MarshalJSON(t *testing.T) {
	for i, tc := range t_NumberMarshalJSONTests {
		t.Run(fmt.Sprintf("testcase#%2d:%v", i, tc.source), func(t *testing.T) {
			var (
				source = tc.source
				want   = tc.want
			)
			marshaler := json.Marshaler(source)

			if want != nil {
				got, err := marshaler.MarshalJSON()
				if err != nil {
					t.Errorf("expected: %v, got: %v", nil, err)
				} else {
					if !reflect.DeepEqual(got, want) {
						t.Errorf("expected: %v, got: %v", want, got)
					}
				}
			}
		})
	}
}

func TestNumber_UnmarshalJSON(t *testing.T) {
	for i, tc := range t_NumberUnmarshalJSONTests {
		t.Run(fmt.Sprintf("testcase#%2d:%s", i, string(tc.data)), func(t *testing.T) {
			var (
				got  runtime.Number
				want = tc.want
			)
			unmarshaler := json.Unmarshaler(&got)

			if want != nil {
				err := unmarshaler.UnmarshalJSON(tc.data)
				if err != nil {
					// the expected value must be type error
					if _, ok := want.(error); !ok {
						t.Errorf("expected: %v, got: %v", want, err)
					}

				} else {
					_want, ok := want.(runtime.Number)
					if !ok {
						t.Fatalf("fatal: must be type %T(%[1]v), but not %[2]T(%[2]v)", got, want)
					}
					if !got.Equal(_want) {
						t.Errorf("expected: %v, got: %v", want, got)
					}
				}
			}
		})
	}
}
