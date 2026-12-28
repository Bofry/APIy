package runtime

import (
	"reflect"
	"testing"
)

type (
	Foo struct{ *Bar }
	Bar struct{ *Foo }
)

var (
	t_parseStructFieldsTests = []struct {
		input any
		want  map[string]fieldInfo
	}{
		// flatten struct
		{
			struct {
				BoolType   bool    // size: 8
				IntType    int64   // size: 8
				StringType string  // size: 16
				FloatType  float64 // size: 8
			}{},
			map[string]fieldInfo{
				"booltype":   fieldInfo{[]int{0}, -1, 0, reflect.TypeOf(true)},
				"inttype":    fieldInfo{[]int{1}, -1, 8, reflect.TypeOf(int64(0))},
				"stringtype": fieldInfo{[]int{2}, -1, 16, reflect.TypeOf("")},
				"floattype":  fieldInfo{[]int{3}, -1, 32, reflect.TypeOf(float64(0))},
			},
		},
		// flatten struct with pointer field
		{
			struct {
				BoolType   bool    // size: 8
				IntType    *int64  // size: 8
				StringType string  // size: 16
				FloatType  float64 // size: 8
			}{},
			map[string]fieldInfo{
				"booltype":   fieldInfo{[]int{0}, -1, 0, reflect.TypeOf(true)},
				"inttype":    fieldInfo{[]int{1}, 1, 0, reflect.TypeOf((*int64)(nil))},
				"stringtype": fieldInfo{[]int{2}, -1, 16, reflect.TypeOf("")},
				"floattype":  fieldInfo{[]int{3}, -1, 32, reflect.TypeOf(float64(0))},
			},
		},
		// 2-tier nested struct
		{
			func() any {
				type Base struct {
					StringType string  // size: 16
					FloatType  float64 // size: 8
				}

				return struct {
					BoolType bool  // size: 8
					IntType  int64 // size: 8
					Base
				}{}
			}(),
			map[string]fieldInfo{
				"booltype":   fieldInfo{[]int{0}, -1, 0, reflect.TypeOf(true)},
				"inttype":    fieldInfo{[]int{1}, -1, 8, reflect.TypeOf(int64(0))},
				"stringtype": fieldInfo{[]int{2, 0}, -1, 16, reflect.TypeOf("")},
				"floattype":  fieldInfo{[]int{2, 1}, -1, 32, reflect.TypeOf(float64(0))},
			},
		},
		// 3-tier nested struct
		{
			func() any {
				type Base0 struct {
					FloatType float64 // size: 8
				}
				type Base1 struct {
					StringType string // size: 16
					Base0
				}

				return struct {
					BoolType bool  // size: 8
					IntType  int64 // size: 8
					Base1
				}{}
			}(),
			map[string]fieldInfo{
				"booltype":   fieldInfo{[]int{0}, -1, 0, reflect.TypeOf(true)},
				"inttype":    fieldInfo{[]int{1}, -1, 8, reflect.TypeOf(int64(0))},
				"stringtype": fieldInfo{[]int{2, 0}, -1, 16, reflect.TypeOf("")},
				"floattype":  fieldInfo{[]int{2, 1, 0}, -1, 32, reflect.TypeOf(float64(0))},
			},
		},
		// 3-tier nested struct + 2-tier nested struct
		{
			func() any {
				type Base0 struct {
					FloatType float64 // size: 8
				}
				type Base1 struct {
					StringType string // size: 16
					Base0
				}
				type Base2 struct {
					IntType int64 // size: 8
				}

				return struct {
					BoolType bool // size: 8
					Base2
					Base1
				}{}
			}(),
			map[string]fieldInfo{
				"booltype":   fieldInfo{[]int{0}, -1, 0, reflect.TypeOf(true)},
				"inttype":    fieldInfo{[]int{1, 0}, -1, 8, reflect.TypeOf(int64(0))},
				"stringtype": fieldInfo{[]int{2, 0}, -1, 16, reflect.TypeOf("")},
				"floattype":  fieldInfo{[]int{2, 1, 0}, -1, 32, reflect.TypeOf(float64(0))},
			},
		},
		// Diamond Dependency Problem
		{
			func() any {
				type Base0 struct {
					Baz string
				}
				type Base1 struct {
					Qux string
					Base0
				}
				type Base struct {
					Quux string
					Base0
					Base1
					Zxyyz string
				}
				return struct {
					Foo float64
					Bar string
					Base
				}{}
			}(),
			map[string]fieldInfo{
				"foo":   fieldInfo{[]int{0}, -1, 0, reflect.TypeOf(float64(0))},
				"bar":   fieldInfo{[]int{1}, -1, 8, reflect.TypeOf("")},
				"quux":  fieldInfo{[]int{2, 0}, -1, 24, reflect.TypeOf("")},
				"baz":   fieldInfo{[]int{2, 1, 0}, -1, 40, reflect.TypeOf("")},
				"qux":   fieldInfo{[]int{2, 2, 0}, -1, 56, reflect.TypeOf("")},
				"zxyyz": fieldInfo{[]int{2, 3}, -1, 88, reflect.TypeOf("")},
			},
		},
	}

	t_parseStructFields_ForRecursiveTypeTests = []struct {
		input           any
		isRecursiveType bool
	}{
		// recursive type: Foo reference itself
		{
			func() any {
				type Foo struct {
					*Foo
				}
				return Foo{}
			}(),
			true,
		},
		// recursive type: Foo & Bar reference each other
		{
			Foo{},
			true,
		},
		// Diamond Dependency Problem
		{
			func() any {
				type Base0 struct {
					Baz string
				}
				type Base1 struct {
					Qux string
					Base0
				}
				type Base struct {
					Quux string
					Base0
					Base1
					Zxyyz string
				}
				return struct {
					Foo float64
					Bar string
					Base
				}{}
			}(),
			false,
		},
	}

	t_toStructPtrTests = []struct {
		init func() (input reflect.Value, want any, isInstanceOf func(any) bool)
		from Object
	}{
		// struct against zero
		{
			func() (reflect.Value, any, func(any) bool) {
				type Dummy struct {
					Foo float64
				}
				return reflect.ValueOf(&Dummy{}),
					Dummy{},
					__IsType[Dummy]
			},
			Object{},
		},
		// struct against nil
		{
			func() (reflect.Value, any, func(any) bool) {
				type Dummy struct {
					Foo float64
				}
				return reflect.ValueOf(&Dummy{}),
					Dummy{},
					__IsType[Dummy]
			},
			(Object)(nil),
		},
		// flatten struct
		{
			func() (reflect.Value, any, func(any) bool) {
				type Dummy struct {
					Foo   float64
					Bar   bool
					Baz   int64
					Quux  string
					Qux   string
					Zxyyz string
				}
				return reflect.ValueOf(&Dummy{}),
					Dummy{
						Foo:   1024e26,
						Bar:   true,
						Baz:   1321,
						Quux:  "fox",
						Qux:   "dog",
						Zxyyz: "cat",
					},
					__IsType[Dummy]
			},
			Object{
				"foo":   InitFloat64Number(1024e26),
				"bar":   InitBool(true),
				"baz":   InitInt64Number(1321),
				"quux":  InitString("fox"),
				"qux":   InitString("dog"),
				"zxyyz": InitString("cat"),
			},
		},
		// flatten struct with pointer field
		{
			func() (reflect.Value, any, func(any) bool) {
				type Dummy struct {
					Foo   float64
					Bar   bool
					Baz   *int64
					Quux  string
					Qux   string
					Zxyyz string
				}
				return reflect.ValueOf(&Dummy{}),
					Dummy{
						Foo:   1024e26,
						Bar:   true,
						Baz:   __Ptr(int64(1321)),
						Quux:  "fox",
						Qux:   "dog",
						Zxyyz: "cat",
					},
					__IsType[Dummy]
			},
			Object{
				"foo":   InitFloat64Number(1024e26),
				"bar":   InitBool(true),
				"baz":   InitInt64Number(1321),
				"quux":  InitString("fox"),
				"qux":   InitString("dog"),
				"zxyyz": InitString("cat"),
			},
		},
		// 2-tier nested struct
		{
			func() (reflect.Value, any, func(any) bool) {
				type Base struct {
					Baz   int64
					Quux  string
					Qux   string
					Zxyyz string
				}
				type Dummy struct {
					Foo float64
					Bar bool
					Base
				}
				return reflect.ValueOf(&Dummy{}),
					Dummy{
						Foo: 1024e26,
						Bar: true,
						Base: Base{
							Baz:   int64(1321),
							Quux:  "fox",
							Qux:   "dog",
							Zxyyz: "cat",
						},
					},
					__IsType[Dummy]
			},
			Object{
				"foo":   InitFloat64Number(1024e26),
				"bar":   InitBool(true),
				"baz":   InitInt64Number(1321),
				"quux":  InitString("fox"),
				"qux":   InitString("dog"),
				"zxyyz": InitString("cat"),
			},
		},
		// 2-tier nested struct with pointer struct
		{
			func() (reflect.Value, any, func(any) bool) {
				type Base struct {
					Baz   int64
					Quux  string
					Qux   string
					Zxyyz string
				}
				type Dummy struct {
					Foo float64
					Bar bool
					*Base
				}
				return reflect.ValueOf(&Dummy{}),
					Dummy{
						Foo: 1024e26,
						Bar: true,
						Base: &Base{
							Baz:   int64(1321),
							Quux:  "fox",
							Qux:   "dog",
							Zxyyz: "cat",
						},
					},
					__IsType[Dummy]
			},
			Object{
				"foo":   InitFloat64Number(1024e26),
				"bar":   InitBool(true),
				"baz":   InitInt64Number(1321),
				"quux":  InitString("fox"),
				"qux":   InitString("dog"),
				"zxyyz": InitString("cat"),
			},
		},
		// 3-tier nested struct
		{
			func() (reflect.Value, any, func(any) bool) {
				type BaseA struct {
					Baz int64
				}
				type Base struct {
					BaseA
					Quux  string
					Qux   string
					Zxyyz string
				}
				type Dummy struct {
					Foo float64
					Bar bool
					Base
				}
				return reflect.ValueOf(&Dummy{}),
					Dummy{
						Foo: 1024e26,
						Bar: true,
						Base: Base{
							BaseA: BaseA{
								Baz: int64(1321),
							},
							Quux:  "fox",
							Qux:   "dog",
							Zxyyz: "cat",
						},
					},
					__IsType[Dummy]
			},
			Object{
				"foo":   InitFloat64Number(1024e26),
				"bar":   InitBool(true),
				"baz":   InitInt64Number(1321),
				"quux":  InitString("fox"),
				"qux":   InitString("dog"),
				"zxyyz": InitString("cat"),
			},
		},
		// 3-tier nested struct with pointer struct (*Base)
		{
			func() (reflect.Value, any, func(any) bool) {
				type BaseA struct {
					Baz int64
				}
				type Base struct {
					BaseA
					Quux  string
					Qux   string
					Zxyyz string
				}
				type Dummy struct {
					Foo float64
					Bar bool
					*Base
				}
				return reflect.ValueOf(&Dummy{}),
					Dummy{
						Foo: 1024e26,
						Bar: true,
						Base: &Base{
							BaseA: BaseA{
								Baz: int64(1321),
							},
							Quux:  "fox",
							Qux:   "dog",
							Zxyyz: "cat",
						},
					},
					__IsType[Dummy]
			},
			Object{
				"foo":   InitFloat64Number(1024e26),
				"bar":   InitBool(true),
				"baz":   InitInt64Number(1321),
				"quux":  InitString("fox"),
				"qux":   InitString("dog"),
				"zxyyz": InitString("cat"),
			},
		},
		// 3-tier nested struct with pointer struct (*Base, *BaseA)
		{
			func() (reflect.Value, any, func(any) bool) {
				type BaseA struct {
					Baz int64
				}
				type Base struct {
					*BaseA
					Quux  string
					Qux   string
					Zxyyz string
				}
				type Dummy struct {
					Foo float64
					Bar bool
					*Base
				}
				return reflect.ValueOf(&Dummy{}),
					Dummy{
						Foo: 1024e26,
						Bar: true,
						Base: &Base{
							BaseA: &BaseA{
								Baz: int64(1321),
							},
							Quux:  "fox",
							Qux:   "dog",
							Zxyyz: "cat",
						},
					},
					__IsType[Dummy]
			},
			Object{
				"foo":   InitFloat64Number(1024e26),
				"bar":   InitBool(true),
				"baz":   InitInt64Number(1321),
				"quux":  InitString("fox"),
				"qux":   InitString("dog"),
				"zxyyz": InitString("cat"),
			},
		},
		// 3-tier nested struct with pointer struct (*BaseA)
		{
			func() (reflect.Value, any, func(any) bool) {
				type BaseA struct {
					Baz int64
				}
				type Base struct {
					*BaseA
					Quux  string
					Qux   string
					Zxyyz string
				}
				type Dummy struct {
					Foo float64
					Bar bool
					Base
				}
				return reflect.ValueOf(&Dummy{}),
					Dummy{
						Foo: 1024e26,
						Bar: true,
						Base: Base{
							BaseA: &BaseA{
								Baz: int64(1321),
							},
							Quux:  "fox",
							Qux:   "dog",
							Zxyyz: "cat",
						},
					},
					__IsType[Dummy]
			},
			Object{
				"foo":   InitFloat64Number(1024e26),
				"bar":   InitBool(true),
				"baz":   InitInt64Number(1321),
				"quux":  InitString("fox"),
				"qux":   InitString("dog"),
				"zxyyz": InitString("cat"),
			},
		},
		// 3-tier nested struct with pointer field
		{
			func() (reflect.Value, any, func(any) bool) {
				type BaseA struct {
					Baz *int64
				}
				type Base struct {
					BaseA
					Quux  string
					Qux   string
					Zxyyz string
				}
				type Dummy struct {
					Foo float64
					Bar bool
					Base
				}
				return reflect.ValueOf(&Dummy{}),
					Dummy{
						Foo: 1024e26,
						Bar: true,
						Base: Base{
							BaseA: BaseA{
								Baz: __Ptr(int64(1321)),
							},
							Quux:  "fox",
							Qux:   "dog",
							Zxyyz: "cat",
						},
					},
					__IsType[Dummy]
			},
			Object{
				"foo":   InitFloat64Number(1024e26),
				"bar":   InitBool(true),
				"baz":   InitInt64Number(1321),
				"quux":  InitString("fox"),
				"qux":   InitString("dog"),
				"zxyyz": InitString("cat"),
			},
		},
		// 3-tier nested struct with pointer struct (*Base) + pointer field
		{
			func() (reflect.Value, any, func(any) bool) {
				type BaseA struct {
					Baz *int64
				}
				type Base struct {
					BaseA
					Quux  string
					Qux   string
					Zxyyz string
				}
				type Dummy struct {
					Foo float64
					Bar bool
					*Base
				}
				return reflect.ValueOf(&Dummy{}),
					Dummy{
						Foo: 1024e26,
						Bar: true,
						Base: &Base{
							BaseA: BaseA{
								Baz: __Ptr(int64(1321)),
							},
							Quux:  "fox",
							Qux:   "dog",
							Zxyyz: "cat",
						},
					},
					__IsType[Dummy]
			},
			Object{
				"foo":   InitFloat64Number(1024e26),
				"bar":   InitBool(true),
				"baz":   InitInt64Number(1321),
				"quux":  InitString("fox"),
				"qux":   InitString("dog"),
				"zxyyz": InitString("cat"),
			},
		},
		// 3-tier nested struct with pointer struct (*Base, *BaseA) + pointer field
		{
			func() (reflect.Value, any, func(any) bool) {
				type BaseA struct {
					Baz *int64
				}
				type Base struct {
					*BaseA
					Quux  string
					Qux   string
					Zxyyz string
				}
				type Dummy struct {
					Foo float64
					Bar bool
					*Base
				}
				return reflect.ValueOf(&Dummy{}),
					Dummy{
						Foo: 1024e26,
						Bar: true,
						Base: &Base{
							BaseA: &BaseA{
								Baz: __Ptr(int64(1321)),
							},
							Quux:  "fox",
							Qux:   "dog",
							Zxyyz: "cat",
						},
					},
					__IsType[Dummy]
			},
			Object{
				"foo":   InitFloat64Number(1024e26),
				"bar":   InitBool(true),
				"baz":   InitInt64Number(1321),
				"quux":  InitString("fox"),
				"qux":   InitString("dog"),
				"zxyyz": InitString("cat"),
			},
		},
		// 3-tier nested struct with pointer struct (*BaseA) + pointer field
		{
			func() (reflect.Value, any, func(any) bool) {
				type BaseA struct {
					Baz *int64
				}
				type Base struct {
					*BaseA
					Quux  string
					Qux   string
					Zxyyz string
				}
				type Dummy struct {
					Foo float64
					Bar bool
					Base
				}
				return reflect.ValueOf(&Dummy{}),
					Dummy{
						Foo: 1024e26,
						Bar: true,
						Base: Base{
							BaseA: &BaseA{
								Baz: __Ptr(int64(1321)),
							},
							Quux:  "fox",
							Qux:   "dog",
							Zxyyz: "cat",
						},
					},
					__IsType[Dummy]
			},
			Object{
				"foo":   InitFloat64Number(1024e26),
				"bar":   InitBool(true),
				"baz":   InitInt64Number(1321),
				"quux":  InitString("fox"),
				"qux":   InitString("dog"),
				"zxyyz": InitString("cat"),
			},
		},
		// mix 3-tier nested struct and mutiple nested struct
		{
			func() (reflect.Value, any, func(any) bool) {
				type BaseA struct {
					Baz int64
				}
				type BaseB struct {
					Qux string
				}
				type Base struct {
					BaseA
					Quux string
					BaseB
					Zxyyz string
				}
				type Dummy struct {
					Foo float64
					Bar bool
					Base
				}
				return reflect.ValueOf(&Dummy{}),
					Dummy{
						Foo: 1024e26,
						Bar: true,
						Base: Base{
							BaseA: BaseA{
								Baz: int64(1321),
							},
							Quux: "fox",
							BaseB: BaseB{
								Qux: "dog",
							},
							Zxyyz: "cat",
						},
					},
					__IsType[Dummy]
			},
			Object{
				"foo":   InitFloat64Number(1024e26),
				"bar":   InitBool(true),
				"baz":   InitInt64Number(1321),
				"quux":  InitString("fox"),
				"qux":   InitString("dog"),
				"zxyyz": InitString("cat"),
			},
		},
		{
			func() (reflect.Value, any, func(any) bool) {
				type BaseA struct {
					Baz *string
				}
				type BaseB struct {
					Qux string
					*BaseA
				}
				type Base struct {
					BaseA
					Quux string
					BaseB
					Zxyyz string
				}
				type Dummy struct {
					Foo float64
					Bar bool
					*Base
				}
				return reflect.ValueOf(&Dummy{}),
					Dummy{
						Foo: 1024e26,
						Bar: true,
						Base: &Base{
							BaseA: BaseA{
								Baz: __Ptr("1321"),
							},
							Quux: "fox",
							BaseB: BaseB{
								Qux:   "dog",
								BaseA: nil,
							},
							Zxyyz: "cat",
						},
					},
					__IsType[Dummy]
			},
			Object{
				"foo":   InitFloat64Number(1024e26),
				"bar":   InitBool(true),
				"baz":   InitInt64Number(1321),
				"quux":  InitString("fox"),
				"qux":   InitString("dog"),
				"zxyyz": InitString("cat"),
			},
		},
	}

	t_toPtr_ForStructTests = append(t_toStructPtrTests, []struct {
		init func() (input reflect.Value, want any, isInstanceOf func(any) bool)
		from Object
	}{
		// struct with dirty data against zero
		{
			func() (reflect.Value, any, func(any) bool) {
				type Dummy struct {
					Foo string
				}
				return reflect.ValueOf(&Dummy{
						Foo: "dirty data", // dirty data
					}),
					Dummy{}, // dirty data be cleared
					__IsType[Dummy]
			},
			Object{},
		},
		// 2-tier nested struct with dirty data
		{
			func() (reflect.Value, any, func(any) bool) {
				type Base struct {
					Baz             int64
					Quux            string
					Qux             string
					Zxyyz           string
					unexportedField string
				}
				type Dummy struct {
					Foo float64
					Bar bool
					Base
				}
				return reflect.ValueOf(&Dummy{
						Base: Base{
							unexportedField: "dirty data", // dirty data
						},
					}),
					Dummy{
						Foo: 1024e26,
						Bar: true,
						Base: Base{
							Baz:             int64(1321),
							Quux:            "fox",
							Qux:             "dog",
							Zxyyz:           "cat",
							unexportedField: "", // dirty data be cleared
						},
					},
					__IsType[Dummy]
			},
			Object{
				"foo":   InitFloat64Number(1024e26),
				"bar":   InitBool(true),
				"baz":   InitInt64Number(1321),
				"quux":  InitString("fox"),
				"qux":   InitString("dog"),
				"zxyyz": InitString("cat"),
			},
		},
		// 2-tier nested struct with pointer struct + dirty data
		{
			func() (reflect.Value, any, func(any) bool) {
				type Base struct {
					Baz   int64
					Quux  string
					Qux   string
					Zxyyz string
				}
				type Dummy struct {
					Foo float64
					Bar bool
					*Base
				}
				return reflect.ValueOf(&Dummy{
						Base: &Base{
							Quux: "dirty data", // dirty data
						},
					}),
					Dummy{
						Foo:  1024e26,
						Bar:  true,
						Base: nil, // dirty data be cleared
					},
					__IsType[Dummy]
			},
			Object{
				"foo": InitFloat64Number(1024e26),
				"bar": InitBool(true),
			},
		},
	}...)
)

func Test__parseStructFields(t *testing.T) {
	for i, testcase := range t_parseStructFieldsTests {
		var (
			got          = make(map[string]fieldInfo)
			rt           = reflect.ValueOf(testcase.input).Type()
			visitedTypes = make(map[reflect.Type]bool)
			want         = testcase.want
		)
		visitedTypes[rt] = true
		_parseStructFields(rt, initFieldInfo(), got, visitedTypes)

		if len(got) != len(want) {
			t.Errorf("expected (case %d): %v, got: %v", i, want, got)
		}
		for name, wantField := range want {
			gotField := got[name]
			if !wantField.equals(gotField) {
				t.Errorf("expected (case %d, name:%s): %v, got: %v", i, name, wantField, gotField)
			}
		}
	}
}

func Test__parseStructFields_ForRecursiveType(t *testing.T) {
	for i, testcase := range t_parseStructFields_ForRecursiveTypeTests {
		var (
			got          bool = false
			want              = testcase.isRecursiveType
			rt                = reflect.ValueOf(testcase.input).Type()
			visitedTypes      = make(map[reflect.Type]bool)
			metadata          = make(map[string]fieldInfo)
		)

		func() {
			defer func() {
				if fatal := recover(); fatal != nil {
					got = true
				}
			}()
			visitedTypes[rt] = true
			_parseStructFields(rt, initFieldInfo(), metadata, visitedTypes)
		}()

		if got != want {
			t.Errorf("expected (case %d): %v, got: %v", i, want, got)
		}
	}
}

func Test__toStructPtr(t *testing.T) {
	for i, testcase := range t_toStructPtrTests {
		var (
			got, want, isInstanceOf = testcase.init()
			from                    = testcase.from
			ptr                     = got.UnsafePointer()
		)

		err := _toStructPtr(ptr, got.Elem(), from)
		// the expected value must be type error
		if err != nil {
			if _, ok := want.(error); !ok {
				t.Errorf("expected (case %d): %v, got: %v", i, want, err)
			}
		} else {
			if ok := isInstanceOf(want); !ok {
				t.Errorf("expected (case %d) must be type %T, but not %[2]T(%[2]v)", i, got, want)
			}
			if !__IsSame(got, reflect.ValueOf(want)) {
				t.Errorf("expected (case %d): %v, got: %v", i, want, got)
			}
		}
	}
}

func Test_toPtr(t *testing.T) {
	for i, testcase := range t_toPtr_ForStructTests {
		var (
			got, want, isInstanceOf = testcase.init()
			from                    = testcase.from
			ptr                     = got.UnsafePointer()
		)

		err := toPtr(ptr, got.Elem(), from)
		// the expected value must be type error
		if err != nil {
			if _, ok := want.(error); !ok {
				t.Errorf("expected (case %d): %v, got: %v", i, want, err)
			}
		} else {
			if ok := isInstanceOf(want); !ok {
				t.Errorf("expected (case %d) must be type %T, but not %[2]T(%[2]v)", i, got, want)
			}
			if !__IsSame(got, reflect.ValueOf(want)) {
				t.Errorf("expected (case %d): %v, got: %v", i, want, got)
			}
		}
	}
}

func TestToPtr(t *testing.T) {
	for i, testcase := range t_toPtr_ForStructTests {
		var (
			got, want, isInstanceOf = testcase.init()
			from                    = testcase.from
		)
		err := ToPtr(got, from)
		// the expected value must be type error
		if err != nil {
			if _, ok := want.(error); !ok {
				t.Errorf("expected (case %d): %v, got: %v", i, want, err)
			}
		} else {
			if ok := isInstanceOf(want); !ok {
				t.Errorf("expected (case %d) must be type %T, but not %[2]T(%[2]v)", i, got, want)
			}
			if !__IsSame(got, reflect.ValueOf(want)) {
				t.Errorf("expected (case %d): %v, got: %v", i, want, got)
			}
		}
	}
}
