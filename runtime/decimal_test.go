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
	t_DecimalAttributeTests = []struct {
		data runtime.Decimal
		want map[ValueMethodToken]bool
	}{
		{runtime.InitDecimalFromBigInt(big.NewInt(64)),
			map[ValueMethodToken]bool{
				IsFinite: true,
				IsNaN:    false,
				IsInf:    false,
				Signbit:  false,
			},
		},
		{runtime.InitDecimalFromBigInt(big.NewInt(-8)),
			map[ValueMethodToken]bool{
				IsFinite: true,
				IsNaN:    false,
				IsInf:    false,
				Signbit:  true,
			},
		},
		{runtime.InitDecimalFromBigFloat(big.NewFloat(128)),
			map[ValueMethodToken]bool{
				IsFinite: true,
				IsNaN:    false,
				IsInf:    false,
				Signbit:  false,
			},
		},
		{runtime.InitDecimalFromBigFloat(big.NewFloat(-20.08)),
			map[ValueMethodToken]bool{
				IsFinite: true,
				IsNaN:    false,
				IsInf:    false,
				Signbit:  true,
			},
		},
		{runtime.InitDecimal(big.NewRat(256, 1)),
			map[ValueMethodToken]bool{
				IsFinite: true,
				IsNaN:    false,
				IsInf:    false,
				Signbit:  false,
			},
		},
		{runtime.InitDecimal(big.NewRat(-2008, 100)),
			map[ValueMethodToken]bool{
				IsFinite: true,
				IsNaN:    false,
				IsInf:    false,
				Signbit:  true,
			},
		},
		{runtime.InitDecimalFromInt64(5),
			map[ValueMethodToken]bool{
				IsFinite: true,
				IsNaN:    false,
				IsInf:    false,
				Signbit:  false,
			},
		},
		{runtime.InitDecimalFromInt64(-78),
			map[ValueMethodToken]bool{
				IsFinite: true,
				IsNaN:    false,
				IsInf:    false,
				Signbit:  true,
			},
		},
		{runtime.InitDecimalFromFloat64(1024e26),
			map[ValueMethodToken]bool{
				IsFinite: true,
				IsNaN:    false,
				IsInf:    false,
				Signbit:  false,
			},
		},
		{runtime.InitDecimalFromFloat64(-72.40),
			map[ValueMethodToken]bool{
				IsFinite: true,
				IsNaN:    false,
				IsInf:    false,
				Signbit:  true,
			},
		},
		{runtime.InitNaNDecimal(),
			map[ValueMethodToken]bool{
				IsFinite: false,
				IsNaN:    true,
				IsInf:    false,
				Signbit:  false,
			},
		},
		{runtime.InitDecimalFromBigInt(nil),
			map[ValueMethodToken]bool{
				IsFinite: false,
				IsNaN:    true,
				IsInf:    false,
				Signbit:  false,
			},
		},
		{runtime.InitDecimalFromBigFloat(nil),
			map[ValueMethodToken]bool{
				IsFinite: false,
				IsNaN:    true,
				IsInf:    false,
				Signbit:  false,
			},
		},
		{runtime.InitDecimal(nil),
			map[ValueMethodToken]bool{
				IsFinite: false,
				IsNaN:    true,
				IsInf:    false,
				Signbit:  false,
			},
		},
		{runtime.InitDecimalFromFloat64(math.NaN()),
			map[ValueMethodToken]bool{
				IsFinite: false,
				IsNaN:    true,
				IsInf:    false,
				Signbit:  false,
			},
		},
		{runtime.InitInfDecimal(false),
			map[ValueMethodToken]bool{
				IsFinite: false,
				IsNaN:    false,
				IsInf:    true,
				Signbit:  false,
			},
		},
		{runtime.InitDecimalFromBigFloat(new(big.Float).SetInf(false)),
			map[ValueMethodToken]bool{
				IsFinite: false,
				IsNaN:    false,
				IsInf:    true,
				Signbit:  false,
			},
		},
		{runtime.InitDecimalFromFloat64(math.Inf(0)),
			map[ValueMethodToken]bool{
				IsFinite: false,
				IsNaN:    false,
				IsInf:    true,
				Signbit:  false,
			},
		},
		{runtime.InitInfDecimal(true),
			map[ValueMethodToken]bool{
				IsFinite: false,
				IsNaN:    false,
				IsInf:    true,
				Signbit:  true,
			},
		},
		{runtime.InitDecimalFromBigFloat(new(big.Float).SetInf(true)),
			map[ValueMethodToken]bool{
				IsFinite: false,
				IsNaN:    false,
				IsInf:    true,
				Signbit:  true,
			},
		},
		{runtime.InitDecimalFromFloat64(math.Inf(-1)),
			map[ValueMethodToken]bool{
				IsFinite: false,
				IsNaN:    false,
				IsInf:    true,
				Signbit:  true,
			},
		},
	}

	t_DecimalTests = []struct {
		data runtime.Decimal
		want map[ValueMethodToken]any
	}{
		{runtime.InitDecimalFromBigInt(big.NewInt(64)),
			map[ValueMethodToken]any{
				String:     string("64"),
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
		{runtime.InitDecimalFromBigInt(big.NewInt(-128)),
			map[ValueMethodToken]any{
				String:     string("-128"),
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
		{runtime.InitDecimalFromBigFloat(big.NewFloat(72.40)),
			map[ValueMethodToken]any{
				String:     string("72.40000000000000568434188608080148696899"),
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
				ToString:   string("72.40000000000000568434188608080148696899"),
			},
		},
		{runtime.InitDecimalFromBigFloat(big.NewFloat(-56.80)),
			map[ValueMethodToken]any{
				String:     string("-56.7999999999999971578290569595992565155"),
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
				ToString:   string("-56.7999999999999971578290569595992565155"),
			},
		},
		{runtime.InitDecimal(new(big.Rat).SetFloat64(72.40)),
			map[ValueMethodToken]any{
				String:     string("72.40000000000000568434188608080148696899"),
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
				ToString:   string("72.40000000000000568434188608080148696899"),
			},
		},
		{runtime.InitDecimal(new(big.Rat).SetFloat64(-56.80)),
			map[ValueMethodToken]any{
				String:     string("-56.7999999999999971578290569595992565155"),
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
				ToString:   string("-56.7999999999999971578290569595992565155"),
			},
		},
		{runtime.InitDecimal(__BigRatFromString("72.40")),
			map[ValueMethodToken]any{
				String:     string("72.4"),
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
				ToBigFloat: new(big.Float).SetRat(big.NewRat(362, 5)),
				ToBigRat:   big.NewRat(362, 5),
				ToString:   string("72.4"),
			},
		},
		{runtime.InitDecimal(__BigRatFromString("-56.80")),
			map[ValueMethodToken]any{
				String:     string("-56.8"),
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
				ToBigFloat: new(big.Float).SetRat(big.NewRat(-284, 5)),
				ToBigRat:   big.NewRat(-284, 5),
				ToString:   string("-56.8"),
			},
		},
		{runtime.InitNaNDecimal(),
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
		{runtime.InitDecimalFromBigInt(nil),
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
		{runtime.InitDecimalFromBigFloat(nil),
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
		{runtime.InitDecimal(nil),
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
		{runtime.InitDecimalFromFloat64(math.NaN()),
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
		{runtime.InitInfDecimal(false),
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
		{runtime.InitDecimalFromBigFloat(new(big.Float).SetInf(false)),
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
		{runtime.InitDecimalFromFloat64(math.Inf(0)),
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
		{runtime.InitInfDecimal(true),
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
		{runtime.InitDecimalFromBigFloat(new(big.Float).SetInf(true)),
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
		{runtime.InitDecimalFromFloat64(math.Inf(-1)),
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

	t_DecimalIntegerAssignableTests = []struct {
		data        any
		assignToken ValueMethodToken
		want        any
	}{
		{int64(64), SetInt64, runtime.InitDecimal(big.NewRat(64, 1))},
		{uint64(64), SetUint64, runtime.InitDecimal(big.NewRat(64, 1))},
		{int64(-5), SetInt64, runtime.InitDecimal(big.NewRat(-5, 1))},
	}

	t_DecimalFloatAssignableTests = []struct {
		data float64
		want any
	}{
		{float64(0), runtime.InitDecimal(big.NewRat(0, 1))},
		{float64(72.40), runtime.InitDecimal(big.NewRat(2547348539231437, 35184372088832))},
		{math.NaN(), runtime.InitNaNDecimal()},
		{math.Inf(0), runtime.InitInfDecimal(false)},
		{math.Inf(-1), runtime.InitInfDecimal(true)},
	}

	t_DecimalDecimalAssignableTests = []struct {
		data        any
		assignToken ValueMethodToken
		want        any
	}{
		{big.NewInt(64), SetBigInt, runtime.InitDecimal(big.NewRat(64, 1))},
		{big.NewFloat(64), SetBigFloat, runtime.InitDecimal(big.NewRat(64, 1))},
		{big.NewRat(64, 1), SetBigRat, runtime.InitDecimal(big.NewRat(64, 1))},
		{(*big.Int)(nil), SetBigInt, runtime.InitNaNDecimal()},
		{(*big.Float)(nil), SetBigFloat, runtime.InitNaNDecimal()},
		{new(big.Float).SetInf(false), SetBigFloat, runtime.InitInfDecimal(false)},
		{new(big.Float).SetInf(true), SetBigFloat, runtime.InitInfDecimal(true)},
		{(*big.Rat)(nil), SetBigRat, runtime.InitNaNDecimal()},
	}

	t_DecimalMarshalBinaryTests = []struct {
		name string
		data runtime.Decimal
	}{
		{"zero", runtime.Decimal{}},
		{"zero_int", runtime.InitDecimalFromInt64(0)},
		{"positive_int", runtime.InitDecimalFromInt64(64)},
		{"negative_int", runtime.InitDecimalFromInt64(-128)},
		{"fraction", runtime.InitDecimal(big.NewRat(362, 5))},
		{"negative_fraction", runtime.InitDecimal(big.NewRat(-284, 5))},
		{"large", runtime.InitDecimal(__BigRatFromString("123456789012345678901234567890.09876543210987654321"))},
		{"nan", runtime.InitNaNDecimal()},
		{"pos_inf", runtime.InitInfDecimal(false)},
		{"neg_inf", runtime.InitInfDecimal(true)},
	}

	t_DecimalUnmarshalBadBinaryDataTests = []struct {
		reason string
		binary []byte
	}{
		{"empty", []byte{}},
		{"finite_missing_payload", []byte{0}},
		{"finite_short_payload", []byte{0, 2, 0}},
		{"finite_bad_version", []byte{0, 0, 0, 0, 0, 0}},
		{"nan_extra_bytes", []byte{1, 0}},
		{"inf_missing_sign", []byte{2}},
		{"inf_invalid_sign", []byte{2, 2}},
		{"inf_extra_bytes", []byte{2, 0, 0}},
		{"invalid_flag_combined", []byte{3}},
		{"invalid_flag_unknown", []byte{4}},
	}

	t_DecimalMarshalTextTests = []struct {
		source runtime.Decimal
		want   []byte
	}{
		{runtime.InitNaNDecimal(), []byte("NaN")},
		{runtime.InitInfDecimal(false), []byte("+Inf")},
		{runtime.InitInfDecimal(true), []byte("-Inf")},
		{runtime.InitDecimalFromInt64(0), []byte("0")},
		{runtime.InitDecimalFromFloat64(float64(170141183460469231731687303715884105727)), []byte("170141183460469231731687303715884105728")},
		{runtime.InitDecimalFromFloat64(72.4), []byte("72.40000000000000568434188608080148696899")},
		{runtime.InitDecimal(__BigRatFromString("170141183460469231731687303715884105727")), []byte("170141183460469231731687303715884105727")},
	}

	t_DecimalUnmarshalTextTests = []struct {
		data []byte
		want any
	}{
		{[]byte("0b11"), runtime.InitDecimal(big.NewRat(3, 1))},
		{[]byte("-42"), runtime.InitDecimal(big.NewRat(-42, 1))},
		{[]byte("-0600"), runtime.InitDecimal(big.NewRat(-600, 1))},
		{[]byte("0b0100"), runtime.InitDecimal(big.NewRat(4, 1))},
		// see: https://go.dev/ref/spec#Integer_literals
		{[]byte("42"), runtime.InitDecimal(big.NewRat(42, 1))},
		{[]byte("4_2"), runtime.InitDecimal(big.NewRat(42, 1))},
		{[]byte("0600"), runtime.InitDecimal(big.NewRat(600, 1))},
		{[]byte("0900"), runtime.InitDecimal(big.NewRat(900, 1))},
		{[]byte("0_600"), runtime.InitDecimal(big.NewRat(600, 1))},
		{[]byte("+0x10"), runtime.InitDecimal(big.NewRat(16, 1))},
		{[]byte("-0x10"), runtime.InitDecimal(big.NewRat(-16, 1))},
		{[]byte("0XBadFace"), runtime.InitDecimal(big.NewRat(0x0badface, 1))},
		{[]byte("0xBadFace"), runtime.InitDecimal(big.NewRat(0x0badface, 1))},
		{[]byte("0xBad_Face"), runtime.InitDecimal(big.NewRat(0x0badface, 1))},
		{[]byte("0o600"), runtime.InitDecimal(big.NewRat(0o600, 1))},
		{[]byte("0O600"), runtime.InitDecimal(big.NewRat(0o600, 1))},
		{[]byte("0x677a2fcc40c6"), runtime.InitDecimal(big.NewRat(0x677a2fcc40c6, 1))},
		{[]byte("0x_67_7a_2f_cc_40_c6"), runtime.InitDecimal(big.NewRat(0x677a2fcc40c6, 1))},
		{[]byte("170141183460469231731687303715884105727"), runtime.InitDecimal(__BigRatFromString("170141183460469231731687303715884105727"))},
		{[]byte("170_141183_460469_231731_687303_715884_105727"), runtime.InitDecimal(__BigRatFromString("170141183460469231731687303715884105727"))},
		{[]byte("_42"), errors.ErrUnsupported},        // an identifier, not an integer literal
		{[]byte("42_"), errors.ErrUnsupported},        // invalid: _ must separate successive digits
		{[]byte("4__2"), errors.ErrUnsupported},       // invalid: only one _ at a time
		{[]byte("0_xBadFace"), errors.ErrUnsupported}, // invalid: _ must separate successive digits
		// // see: https://go.dev/ref/spec#Floating-point_literals
		{[]byte("0."), runtime.InitDecimal(big.NewRat(0, 1))}, // cast to int64 automatically
		{[]byte("72.40"), runtime.InitDecimal(big.NewRat(7240, 1e2))},
		{[]byte("072.40"), runtime.InitDecimal(big.NewRat(7240, 1e2))},
		{[]byte("2.71828"), runtime.InitDecimal(big.NewRat(271828, 1e5))},
		{[]byte("1.e+0"), runtime.InitDecimal(big.NewRat(1, 1))}, // cast to int64 automatically
		{[]byte("6.67428e-11"), runtime.InitDecimal(big.NewRat(667428, 1e16))},
		{[]byte("1E6"), runtime.InitDecimal(big.NewRat(1e6, 1))}, // cast to int64 automatically
		{[]byte(".25"), runtime.InitDecimal(big.NewRat(25, 1e2))},
		{[]byte(".12345E+5"), runtime.InitDecimal(big.NewRat(12345, 1))}, // cast to int64 automatically
		{[]byte("0x1p-2"), runtime.InitDecimal(big.NewRat(25, 1e2))},
		{[]byte("0x2.p10"), runtime.InitDecimal(big.NewRat(2048, 1))}, // cast to int64 automatically
		{[]byte("0x1.Fp+0"), runtime.InitDecimal(big.NewRat(19375, 1e4))},
		{[]byte("0X.8p-0"), runtime.InitDecimal(big.NewRat(5, 10))},
		{[]byte("0X_1FFFP-16"), runtime.InitDecimal(big.NewRat(1249847412109375, 1e16))},
		{[]byte("0X1FFFP-16"), runtime.InitDecimal(big.NewRat(1249847412109375, 1e16))},
		{[]byte("0x15e-2"), errors.ErrUnsupported},                 // == 0x15e - 2 (integer subtraction)
		{[]byte("0x.p1"), errors.ErrUnsupported},                   // invalid: mantissa has no digits
		{[]byte("1p-2"), runtime.InitDecimal(big.NewRat(25, 1e2))}, // big.Rat, big.Float can parse this format
		{[]byte("0x1.5e-2"), errors.ErrUnsupported},                // invalid: hexadecimal mantissa requires p exponent
		{[]byte("1_.5"), errors.ErrUnsupported},                    // invalid: _ must separate successive digits
		{[]byte("1._5"), errors.ErrUnsupported},                    // invalid: _ must separate successive digits
		{[]byte("1.5_e1"), errors.ErrUnsupported},                  // invalid: _ must separate successive digits
		{[]byte("1.5e_1"), errors.ErrUnsupported},                  // invalid: _ must separate successive digits
		{[]byte("1.5e1_"), errors.ErrUnsupported},                  // invalid: _ must separate successive digits
		// // number boundary
		{[]byte("0"), runtime.InitDecimal(big.NewRat(0, 1))},
		{[]byte("-9223372036854775808"), runtime.InitDecimal(big.NewRat(-9223372036854775808, 1))},          // math.MinInt64
		{[]byte("-9223372036854775809"), runtime.InitDecimal(__BigRatFromString("-9223372036854775809"))},   // math.MinInt64 - 1
		{[]byte("9007199254740990.0"), runtime.InitDecimal(big.NewRat(9007199254740990, 1))},                // maxFloat64Significand - 2, cast to int64 automatically
		{[]byte("9007199254740991.0"), runtime.InitDecimal(big.NewRat(9007199254740991, 1))},                // maxFloat64Significand - 1, cast to int64 automatically
		{[]byte("9007199254740992.0"), runtime.InitDecimal(big.NewRat(9007199254740992, 1))},                // maxFloat64Significand
		{[]byte("9007199254740993.0"), runtime.InitDecimal(big.NewRat(9007199254740993, 1))},                // maxFloat64Significand + 1
		{[]byte("-9007199254740990.0"), runtime.InitDecimal(big.NewRat(-9007199254740990, 1))},              // minFloat64Significand + 2, cast to int64 automatically
		{[]byte("-9007199254740991.0"), runtime.InitDecimal(big.NewRat(-9007199254740991, 1))},              // minFloat64Significand + 1, cast to int64 automatically
		{[]byte("-9007199254740992.0"), runtime.InitDecimal(big.NewRat(-9007199254740992, 1))},              // minFloat64Significand
		{[]byte("-9007199254740993.0"), runtime.InitDecimal(big.NewRat(-9007199254740993, 1))},              // minFloat64Significand - 1
		{[]byte("9223372036854775807"), runtime.InitDecimal(big.NewRat(9223372036854775807, 1))},            // math.MaxInt64
		{[]byte("9223372036854775808"), runtime.InitDecimal(new(big.Rat).SetUint64(9223372036854775808))},   // math.MaxInt64 + 1
		{[]byte("18446744073709551615"), runtime.InitDecimal(new(big.Rat).SetUint64(18446744073709551615))}, // math.MaxUint64
		{[]byte("18446744073709551616"), runtime.InitDecimal(__BigRatFromString("18446744073709551616"))},   // math.MaxUint64 + 1
		// special
		{[]byte("NaN"), runtime.InitNaNDecimal()},
		{[]byte("nan"), runtime.InitNaNDecimal()},
		{[]byte("inf"), runtime.InitInfDecimal(false)},
		{[]byte("+inf"), runtime.InitInfDecimal(false)},
		{[]byte("-inf"), runtime.InitInfDecimal(true)},
		{[]byte("infxxx"), errors.ErrUnsupported},
		{[]byte("Infinityjunk"), errors.ErrUnsupported},
		{[]byte("NaNtail"), errors.ErrUnsupported},
	}

	t_DecimalMarshalJSONTests = []struct {
		source runtime.Decimal
		want   []byte
	}{
		{runtime.InitNaNDecimal(), []byte("null")},
		{runtime.InitInfDecimal(false), []byte("\"+Inf\"")},
		{runtime.InitInfDecimal(true), []byte("\"-Inf\"")},
		{runtime.InitDecimal(big.NewRat(0, 1)), []byte("0")},
		{runtime.InitDecimalFromFloat64(float64(170141183460469231731687303715884105727)), []byte("170141183460469231731687303715884105728")},
		{runtime.InitDecimal(big.NewRat(724, 10)), []byte("72.4")},
	}

	t_DecimalUnmarshalJSONTests = append(t_DecimalUnmarshalTextTests, []struct {
		data []byte
		want any
	}{
		{[]byte("null"), runtime.InitNaNDecimal()},
	}...)
)

func TestDecimal_Attributes(t *testing.T) {
	for i, tc := range t_DecimalAttributeTests {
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

func TestDecimal_String(t *testing.T) {
	for i, tc := range t_DecimalTests {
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

func TestDecimal_IntegerConvertible(t *testing.T) {
	for i, tc := range t_DecimalTests {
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

func TestDecimal_FloatConvertible(t *testing.T) {
	for i, tc := range t_DecimalTests {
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

func TestDecimal_DecimalConvertible(t *testing.T) {
	for i, tc := range t_DecimalTests {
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

func TestDecimal_StringConvertible(t *testing.T) {
	for i, tc := range t_DecimalTests {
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

func TestDecimal_IntegerAssignable(t *testing.T) {
	for i, tc := range t_DecimalIntegerAssignableTests {
		t.Run(fmt.Sprintf("testcase#%2d:%v", i, tc.data), func(t *testing.T) {
			var (
				got    runtime.Decimal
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
				_want, ok := want.(runtime.Decimal)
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

func TestDecimal_FloatAssignable(t *testing.T) {
	for i, tc := range t_DecimalFloatAssignableTests {
		t.Run(fmt.Sprintf("testcase#%2d:%v", i, tc.data), func(t *testing.T) {
			var (
				got    runtime.Decimal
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
					_want, ok := want.(runtime.Decimal)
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

func TestDecimal_DecimalAssignable(t *testing.T) {
	for i, tc := range t_DecimalDecimalAssignableTests {
		t.Run(fmt.Sprintf("testcase#%2d:%v", i, tc.data), func(t *testing.T) {
			var (
				got    runtime.Decimal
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
				_want, ok := want.(runtime.Decimal)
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

func TestDecimal_StringAssignable(t *testing.T) {
	for i, tc := range t_DecimalUnmarshalTextTests {
		t.Run(fmt.Sprintf("testcase#%2d:%s", i, string(tc.data)), func(t *testing.T) {
			var (
				got    runtime.Decimal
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
					_want, ok := want.(runtime.Decimal)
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

func TestDecimal_GobEncodeDecode(t *testing.T) {
	for i, tc := range t_DecimalMarshalBinaryTests {
		t.Run(fmt.Sprintf("testcase#%2d:%v", i, tc.name), func(t *testing.T) {
			{
				var (
					got  runtime.Decimal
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
					got  runtime.Decimal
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

func TestDecimal_GobDecodeErrors(t *testing.T) {
	for i, tc := range t_DecimalUnmarshalBadBinaryDataTests {
		t.Run(fmt.Sprintf("testcase#%2d:%v", i, tc.reason), func(t *testing.T) {
			var (
				got  runtime.Decimal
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

func TestDecimal_BinaryMarshalUnmarshal(t *testing.T) {
	for i, tc := range t_DecimalMarshalBinaryTests {
		t.Run(fmt.Sprintf("testcase#%2d:%v", i, tc.name), func(t *testing.T) {
			{
				var (
					got  runtime.Decimal
					want = tc.data
				)
				raw, err := want.MarshalBinary()
				if err != nil {
					t.Fatalf("failed: %v", err)
				}
				if err := got.UnmarshalBinary(raw); err != nil {
					t.Fatalf("failed: %v", err)
				}

				if !got.Equal(want) {
					t.Errorf("expected: %v, got: %v", want, got)
				}
			}
		})
	}
}

func TestDecimal_UnmarshalBinaryErrors(t *testing.T) {
	for i, tc := range t_DecimalUnmarshalBadBinaryDataTests {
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

func TestDecimal_MarshalText(t *testing.T) {
	for i, tc := range t_DecimalMarshalTextTests {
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

func TestDecimal_UnmarshalText(t *testing.T) {
	for i, tc := range t_DecimalUnmarshalTextTests {
		t.Run(fmt.Sprintf("testcase#%2d:%s", i, string(tc.data)), func(t *testing.T) {
			var (
				got  runtime.Decimal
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
					_want, ok := want.(runtime.Decimal)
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

func TestDecimal_MarshalJSON(t *testing.T) {
	for i, tc := range t_DecimalMarshalJSONTests {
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

func TestDecimal_UnmarshalJSON(t *testing.T) {
	for i, tc := range t_DecimalUnmarshalJSONTests {
		t.Run(fmt.Sprintf("testcase#%2d:%s", i, string(tc.data)), func(t *testing.T) {
			var (
				got  runtime.Decimal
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
					_want, ok := want.(runtime.Decimal)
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
