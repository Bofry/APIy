package runtime_test

import (
	"fmt"
	"math/big"
)

const (
	String ValueMethodToken = iota
	IsFinite
	IsNaN
	IsInf
	Signbit
	ToBool
	ToInt
	ToInt8
	ToInt16
	ToInt32
	ToInt64
	ToUint
	ToUint8
	ToUint16
	ToUint32
	ToUint64
	ToFloat32
	ToFloat64
	ToBigInt
	ToBigFloat
	ToBigRat
	ToString
	ToDuration
	ToTime
	SetBool
	SetInt64
	SetUint64
	SetFloat64
	SetBigInt
	SetBigFloat
	SetBigRat
	SetString
	SetDuration
	SetTime
)

var (
	__ValueMethodTokenNames = map[ValueMethodToken]string{
		String:      "String",
		IsFinite:    "IsFinite",
		IsNaN:       "IsNaN",
		IsInf:       "IsInf",
		Signbit:     "Signbit",
		ToBool:      "ToBool",
		ToInt:       "ToInt",
		ToInt8:      "ToInt8",
		ToInt16:     "ToInt16",
		ToInt32:     "ToInt32",
		ToInt64:     "ToInt64",
		ToUint:      "ToUint",
		ToUint8:     "ToUint8",
		ToUint16:    "ToUint16",
		ToUint32:    "ToUint32",
		ToUint64:    "ToUint64",
		ToFloat32:   "ToFloat32",
		ToFloat64:   "ToFloat64",
		ToBigInt:    "ToBigInt",
		ToBigFloat:  "ToBigFloat",
		ToBigRat:    "ToBigRat",
		ToString:    "ToString",
		ToDuration:  "ToDuration",
		ToTime:      "ToTime",
		SetBool:     "SetBool",
		SetInt64:    "SetInt64",
		SetUint64:   "SetUint64",
		SetFloat64:  "SetFloat64",
		SetBigInt:   "SetBigInt",
		SetBigFloat: "SetBigFloat",
		SetBigRat:   "SetBigRat",
		SetString:   "SetString",
		SetDuration: "SetDuration",
		SetTime:     "SetTime",
	}
)

type ValueMethodToken int

func (t ValueMethodToken) String() string {
	return __ValueMethodTokenNames[t]
}

func __ToInt64(v uint64) int64 {
	return int64(v)
}

func __BigIntFromString(s string) *big.Int {
	v, ok := new(big.Int).SetString(s, 0)
	if ok {
		return v
	}
	panic(fmt.Sprintf("__BigIntFromString(): invalid string %s", s))
}

func __BigFloatFromString(s string) *big.Float {
	v, ok := new(big.Float).SetString(s)
	if ok {
		return v
	}
	panic(fmt.Sprintf("__BigIntFromString(): invalid string %s", s))
}

func __BigRatFromString(s string) *big.Rat {
	v, ok := new(big.Rat).SetString(s)
	if ok {
		return v
	}
	panic(fmt.Sprintf("__BigIntFromString(): invalid string %s", s))
}
