package runtime

import (
	"errors"
	"fmt"
	"math/big"
	"reflect"
	"strings"
	"sync"
	"time"
	"unsafe"
)

type toPtrFn func(p unsafe.Pointer, from Value) error
type fromPtrFn func(p unsafe.Pointer, to Value) error

var (
	_ptrTypeConvertingMap = map[reflect.Type]toPtrFn{
		reflect.TypeOf(time.Duration(0)): _toDurationPtr,
		reflect.TypeOf(time.Time{}):      _toTimePtr,
		reflect.TypeOf(big.Int{}):        _toBigIntPtr,
		reflect.TypeOf(big.Float{}):      _toBigFloatPtr,
		reflect.TypeOf(big.Rat{}):        _toBigRatPtr,
	}
	_ptrKindConvertingMap = map[reflect.Kind]toPtrFn{
		reflect.Bool:    _toBoolPtr,
		reflect.Int:     _toIntPtr,
		reflect.Int8:    _toInt8Ptr,
		reflect.Int16:   _toInt16Ptr,
		reflect.Int32:   _toInt32Ptr,
		reflect.Int64:   _toInt64Ptr,
		reflect.Uint:    _toUintPtr,
		reflect.Uint8:   _toUint8Ptr,
		reflect.Uint16:  _toUint16Ptr,
		reflect.Uint32:  _toUint32Ptr,
		reflect.Uint64:  _toUint64Ptr,
		reflect.Float32: _toFloat32Ptr,
		reflect.Float64: _toFloat64Ptr,
		reflect.Array:   nil,
		reflect.Map:     nil,
		reflect.Slice:   nil,
		reflect.String:  _toStringPtr,
		reflect.Struct:  nil,
	}

	_ptrTypeAssigningMap = map[reflect.Type]fromPtrFn{
		reflect.TypeOf(time.Duration(0)): _fromDurationPtr,
		reflect.TypeOf(time.Time{}):      _fromTimePtr,
		reflect.TypeOf(big.Int{}):        _fromBigIntPtr,
		reflect.TypeOf(big.Float{}):      _fromBigFloatPtr,
		reflect.TypeOf(big.Rat{}):        _fromBigRatPtr,
	}
	_ptrKindAssigningMap = map[reflect.Kind]fromPtrFn{
		reflect.Bool:    _fromBoolPtr,
		reflect.Int:     _fromIntPtr,
		reflect.Int8:    _fromInt8Ptr,
		reflect.Int16:   _fromInt16Ptr,
		reflect.Int32:   _fromInt32Ptr,
		reflect.Int64:   _fromInt64Ptr,
		reflect.Uint:    _fromUintPtr,
		reflect.Uint8:   _fromUint8Ptr,
		reflect.Uint16:  _fromUint16Ptr,
		reflect.Uint32:  _fromUint32Ptr,
		reflect.Uint64:  _fromUint64Ptr,
		reflect.Float32: _fromFloat32Ptr,
		reflect.Float64: _fromFloat64Ptr,
		reflect.Array:   nil,
		reflect.Map:     nil,
		reflect.Slice:   nil,
		reflect.String:  _fromStringPtr,
		reflect.Struct:  nil,
	}

	_ptrTypeInferValueMap = map[reflect.Type]Value{
		reflect.TypeOf(time.Duration(0)): nil, // Duration
		reflect.TypeOf(time.Time{}):      nil, // Timestamp
		reflect.TypeOf(big.Int{}):        nil, // Decimal
		reflect.TypeOf(big.Float{}):      nil, // Decimal
		reflect.TypeOf(big.Rat{}):        nil, // Decimal
	}

	_ptrKindInferValueMap = map[reflect.Kind]Value{
		reflect.Bool:    nil, // Bool
		reflect.Int:     nil, // Number
		reflect.Int8:    nil, // Number
		reflect.Int16:   nil, // Number
		reflect.Int32:   nil, // Number
		reflect.Int64:   nil, // Number
		reflect.Uint:    nil, // Number
		reflect.Uint8:   nil, // Number
		reflect.Uint16:  nil, // Number
		reflect.Uint32:  nil, // Number
		reflect.Uint64:  nil, // Number
		reflect.Float32: nil, // Number
		reflect.Float64: nil, // Number
		reflect.Array:   nil, // Array
		reflect.Map:     nil, // Object or UserData
		reflect.Slice:   nil, // Array
		reflect.String:  nil, // String
		reflect.Struct:  nil, // Object
	}
)

var (
	_ toPtrFn = _toBoolPtr
	_ toPtrFn = _toIntPtr
	_ toPtrFn = _toInt8Ptr
	_ toPtrFn = _toInt16Ptr
	_ toPtrFn = _toInt32Ptr
	_ toPtrFn = _toInt64Ptr
	_ toPtrFn = _toUintPtr
	_ toPtrFn = _toUint8Ptr
	_ toPtrFn = _toUint16Ptr
	_ toPtrFn = _toUint32Ptr
	_ toPtrFn = _toUint64Ptr
	_ toPtrFn = _toFloat32Ptr
	_ toPtrFn = _toFloat64Ptr
	_ toPtrFn = _toBigIntPtr
	_ toPtrFn = _toBigFloatPtr
	_ toPtrFn = _toBigRatPtr
	_ toPtrFn = _toStringPtr
	_ toPtrFn = _toDurationPtr
	_ toPtrFn = _toTimePtr

	_ fromPtrFn = _fromBoolPtr
	_ fromPtrFn = _fromIntPtr
	_ fromPtrFn = _fromInt8Ptr
	_ fromPtrFn = _fromInt16Ptr
	_ fromPtrFn = _fromInt32Ptr
	_ fromPtrFn = _fromInt64Ptr
	_ fromPtrFn = _fromUintPtr
	_ fromPtrFn = _fromUint8Ptr
	_ fromPtrFn = _fromUint16Ptr
	_ fromPtrFn = _fromUint32Ptr
	_ fromPtrFn = _fromUint64Ptr
	_ fromPtrFn = _fromFloat32Ptr
	_ fromPtrFn = _fromFloat64Ptr
	_ fromPtrFn = _fromBigIntPtr
	_ fromPtrFn = _fromBigFloatPtr
	_ fromPtrFn = _fromBigRatPtr
	_ fromPtrFn = _fromStringPtr
	_ fromPtrFn = _fromDurationPtr
	_ fromPtrFn = _fromTimePtr
)

func ToPtr(rv reflect.Value, from Value) error {
	if from == nil {
		return errors.New("invalid argument")
	}
	if !rv.IsValid() {
		return errors.New("invalid operation")
	}
	ptr, val := extractPointer(rv)
	return toPtr(ptr, val, from)
}

func toPtr(ptr unsafe.Pointer, rv reflect.Value, from Value) error {
	if ptr == nil || !rv.IsValid() {
		return errors.New("invalid operation: nil pointer")
	}
	// fmt.Println("toPtr", "rv.CanSet", rv.CanSet(), "rv.CanAddr()", rv.CanAddr())
	// rv.CanSet() + rv.CanAddr()?

	fn, ok := _ptrTypeConvertingMap[rv.Type()]
	if ok && fn != nil {
		return fn(ptr, from)
	}

	switch rv.Kind() {
	case reflect.Array:
		if _from, ok := from.(Array); ok {
			if rv.Len() != len(_from) {
				return errors.New("invalid operation")
			}
			return _toArrayOrSlicePtr(ptr, rv, _from)
		}
	case reflect.Map:
		if _from, ok := from.(Object); ok {
			rv.Clear()
			return _toMapPtr(ptr, rv, _from)
		}
	case reflect.Slice:
		if _from, ok := from.(Array); ok {
			if rv.Cap() < len(_from) {
				// NOTE: The unsafe.Pointer has changed because the slice
				// is relocated after calling `reflect.Value.Grow()`.
				rv.Grow(len(_from) - rv.Cap())
				ptr = rv.UnsafePointer()
			}
			if rv.Len() != len(_from) {
				rv.SetLen(len(_from))
			}
			rv.Clear()
			return _toArrayOrSlicePtr(ptr, rv, _from)
		}
	case reflect.Struct:
		if _from, ok := from.(Object); ok {
			rv.SetZero()
			return _toStructPtr(ptr, rv, _from)
		}
	default:
		fn, ok := _ptrKindConvertingMap[rv.Kind()]
		if ok && fn != nil {
			return fn(ptr, from)
		}
	}
	return errors.New("invalid operation")
}

func _toArrayOrSlicePtr(p unsafe.Pointer, rv reflect.Value, data Array) error {
	// if p == nil || !rv.IsValid() {
	// 	return errors.New("invalid operation")
	// }
	// if !(reflect.Array == rv.Kind() || reflect.Slice == rv.Kind()) {
	// 	return errors.New("invalid operation")
	// }

	if len(data) == 0 {
		return nil
	}
	var size = len(data)

	elemType := rv.Type().Elem()
	switch elemType.Kind() {
	case reflect.Pointer:
		for i := 0; i < size; i++ {
			ptr, v := extractPointer(rv.Index(i))
			err := toPtr(ptr, v, data[i])
			if err != nil {
				return err
			}
		}
	case reflect.String, reflect.Slice, reflect.Map, reflect.Func,
		reflect.Chan, reflect.UnsafePointer:
		for i := 0; i < size; i++ {
			var (
				v   = rv.Index(i)
				ptr = rv.UnsafePointer()
			)

			err := toPtr(ptr, v, data[i])
			if err != nil {
				return err
			}
		}
	default:
		for i := 0; i < size; i++ {
			var (
				v      = rv.Index(i)
				offset = unsafe.Add(p, elemType.Size()*uintptr(i))
			)

			err := toPtr(offset, v, data[i])
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func _toMapPtr(_ unsafe.Pointer, rv reflect.Value, data Object) error {
	// if p == nil || !rv.IsValid() {
	// 	return errors.New("invalid operation")
	// }
	// if reflect.Map != rv.Kind() {
	// 	return errors.New("invalid operation")
	// }
	if reflect.String != rv.Type().Key().Kind() {
		return errors.New("invalid operation00")
	}

	for k, v := range data {
		var (
			key = reflect.ValueOf(k)
			val = reflect.New(rv.Type().Elem())
		)

		ptr, _val := extractPointer(val)
		err := toPtr(ptr, _val, v)
		if err != nil {
			return err
		}
		rv.SetMapIndex(key, val.Elem())
	}
	return nil
}

func _toStructPtr(p unsafe.Pointer, rv reflect.Value, data Object) error {
	// if p == nil || !rv.IsValid() {
	// 	return errors.New("invalid operation")
	// }
	// if reflect.Struct != rv.Kind() {
	// 	return errors.New("invalid operation")
	// }

	fields := parseStructFields(rv.Type())
	for k, v := range data {
		if v == nil {
			continue
		}
		field, ok := fields[k]
		if !ok {
			continue // Struct 中無此欄位，略過
		}

		var ptr unsafe.Pointer = nil
		if len(field.index) > 1 {
			var base reflect.Value = rv
			for i := 0; i < len(field.index)-1; i++ {
				var _struct reflect.Value = base
				if base.Kind() == reflect.Pointer {
					_struct = base.Elem()
				}
				_struct = _struct.Field(field.index[i])
				if _struct.Kind() == reflect.Pointer {
					if _struct.IsNil() {
						_val := reflect.New(_struct.Type().Elem())
						_struct.Set(_val)
					}
					if field.basePtrAtIndex == i {
						ptr = _struct.UnsafePointer()
					}
				}
				base = _struct
			}
		}

		// Directly locate the field via a cached index (NOTE: If an embedded
		// struct is a pointer, ensure it has been initialized).
		fieldVal := rv.FieldByIndex(field.index)
		if !fieldVal.CanSet() {
			continue
		}

		_ptr, _val := extractPointer(fieldVal)
		if fieldVal.Kind() == reflect.Pointer {
			ptr = _ptr
		} else {
			if ptr != nil {
				ptr = unsafe.Add(ptr, field.ptrOffset)
			} else if field.isBasePtrToInstance() {
				ptr = unsafe.Add(p, field.ptrOffset)
			}
		}

		err := toPtr(ptr, _val, v)
		if err != nil {
			return err
		}
	}
	return nil
}

func FromPtr(rv reflect.Value, to Value) error {
	if to == nil {
		return errors.New("invalid argument")
	}
	if !rv.IsValid() {
		return errors.New("invalid operation")
	}
	ptr, val := extractPointer(rv)
	return fromPtr(ptr, val, to)
}

func fromPtr(ptr unsafe.Pointer, rv reflect.Value, to Value) error {
	if ptr == nil || !rv.IsValid() {
		return errors.New("invalid operation: nil pointer")
	}
	// fmt.Println("toPtr", "rv.CanSet", rv.CanSet(), "rv.CanAddr()", rv.CanAddr())
	// rv.CanSet() + rv.CanAddr()?

	fn, ok := _ptrTypeAssigningMap[rv.Type()]
	if ok && fn != nil {
		return fn(ptr, UntypedValue{to})
	}

	switch rv.Kind() {
	case reflect.Array:
		if to == nil {
			to = Array{}
		}
		if _to, ok := to.(Array); ok {
			if rv.Len() == 0 {
				clear(_to)
				return nil
			}
			if cap(_to) < rv.Len() {
				_to = make(Array, rv.Len())
			}
			clear(_to)
			return _fromArrayOrSlicePtr(ptr, rv, _to)
		}
	case reflect.Map:
		if to == nil {
			to = Object{}
		}
		if _to, ok := to.(Object); ok {
			clear(_to)
			return _fromMapPtr(ptr, rv, _to)
		}
	case reflect.Slice:
		if to == nil {
			to = Array{}
		}
		if _to, ok := to.(Array); ok {
			if rv.Len() == 0 {
				clear(_to)
				return nil
			}
			if cap(_to) < rv.Len() {
				_to = make(Array, rv.Len())
			}
			clear(_to)
			return _fromArrayOrSlicePtr(ptr, rv, _to)
		}
	case reflect.Struct:
		if to == nil {
			to = Object{}
		}
		if _to, ok := to.(Object); ok {
			clear(_to)
			return _fromStructPtr(ptr, rv, _to)
		}
	default:
		fn, ok = _ptrKindAssigningMap[rv.Kind()]
		if ok && fn != nil {
			return fn(ptr, UntypedValue{to})
		}
	}
	return errors.New("invalid operation")
}

func _fromArrayOrSlicePtr(p unsafe.Pointer, rv reflect.Value, data Array) error {
	// if p == nil || !rv.IsValid() {
	// 	return errors.New("invalid operation")
	// }
	// if !(reflect.Array == rv.Kind() || reflect.Slice == rv.Kind()) {
	// 	return errors.New("invalid operation")
	// }

	if rv.Len() == 0 {
		return nil
	}
	var size = rv.Len()

	elemType := rv.Type().Elem()
	switch elemType.Kind() {
	case reflect.Pointer:
	case reflect.String, reflect.Slice, reflect.Map, reflect.Func,
		reflect.Chan, reflect.UnsafePointer:
		for i := 0; i < size; i++ {
			var (
				v   = rv.Index(i)
				ptr = rv.UnsafePointer()
			)

			err := fromPtr(ptr, v, data[i])
			if err != nil {
				return err
			}
		}

	}
	panic("unimplemented")
}

func _fromMapPtr(_ unsafe.Pointer, rv reflect.Value, data Object) error {
	panic("unimplemented")
}

func _fromStructPtr(p unsafe.Pointer, rv reflect.Value, data Object) error {
	panic("unimplemented")
}

func extractPointer(rv reflect.Value) (unsafe.Pointer, reflect.Value) {
	var ptr unsafe.Pointer = nil
	var parent reflect.Value
	for {
		if reflect.Pointer != rv.Kind() {

			kind := rv.Kind()
			switch kind {
			case reflect.Invalid:
				if parent.Kind() == reflect.Pointer {
					v := reflect.New(parent.Type().Elem())
					parent.Set(v)
					rv = parent.Elem()
					continue
				}
			case reflect.String, reflect.Slice, reflect.Map, reflect.Pointer, reflect.Func,
				reflect.Chan, reflect.UnsafePointer:
				ptr = rv.UnsafePointer()
				if ptr == nil {
					if parent.Kind() == reflect.Pointer {
						ptr = parent.UnsafePointer()
					}
				}
			default:
				if parent.Kind() == reflect.Pointer {
					ptr = parent.UnsafePointer()
				}
			}
			return ptr, rv
		}
		parent = rv
		rv = parent.Elem()
	}
}

func _toBoolPtr(p unsafe.Pointer, from Value) error    { return ConvertToBool(from, (*bool)(p)) }
func _toIntPtr(p unsafe.Pointer, from Value) error     { return ConvertToInt(from, (*int)(p)) }
func _toInt8Ptr(p unsafe.Pointer, from Value) error    { return ConvertToInt8(from, (*int8)(p)) }
func _toInt16Ptr(p unsafe.Pointer, from Value) error   { return ConvertToInt16(from, (*int16)(p)) }
func _toInt32Ptr(p unsafe.Pointer, from Value) error   { return ConvertToInt32(from, (*int32)(p)) }
func _toInt64Ptr(p unsafe.Pointer, from Value) error   { return ConvertToInt64(from, (*int64)(p)) }
func _toUintPtr(p unsafe.Pointer, from Value) error    { return ConvertToUint(from, (*uint)(p)) }
func _toUint8Ptr(p unsafe.Pointer, from Value) error   { return ConvertToUint8(from, (*uint8)(p)) }
func _toUint16Ptr(p unsafe.Pointer, from Value) error  { return ConvertToUint16(from, (*uint16)(p)) }
func _toUint32Ptr(p unsafe.Pointer, from Value) error  { return ConvertToUint32(from, (*uint32)(p)) }
func _toUint64Ptr(p unsafe.Pointer, from Value) error  { return ConvertToUint64(from, (*uint64)(p)) }
func _toFloat32Ptr(p unsafe.Pointer, from Value) error { return ConvertToFloat32(from, (*float32)(p)) }
func _toFloat64Ptr(p unsafe.Pointer, from Value) error { return ConvertToFloat64(from, (*float64)(p)) }
func _toStringPtr(p unsafe.Pointer, from Value) error  { return ConvertToString(from, (*string)(p)) }
func _toBigIntPtr(p unsafe.Pointer, from Value) error  { return ConvertToBigInt(from, (**big.Int)(p)) }
func _toBigFloatPtr(p unsafe.Pointer, from Value) error {
	return ConvertToBigFloat(from, (**big.Float)(p))
}
func _toBigRatPtr(p unsafe.Pointer, from Value) error { return ConvertToBigRat(from, (**big.Rat)(p)) }
func _toDurationPtr(p unsafe.Pointer, from Value) error {
	return ConvertToDuration(from, (*time.Duration)(p))
}
func _toTimePtr(p unsafe.Pointer, from Value) error { return ConvertToTime(from, (*time.Time)(p)) }

func _fromBoolPtr(p unsafe.Pointer, to Value) error    { return AssignFromBool(to, *(*bool)(p)) }
func _fromIntPtr(p unsafe.Pointer, to Value) error     { return AssignFromInt(to, *(*int)(p)) }
func _fromInt8Ptr(p unsafe.Pointer, to Value) error    { return AssignFromInt(to, *(*int8)(p)) }
func _fromInt16Ptr(p unsafe.Pointer, to Value) error   { return AssignFromInt(to, *(*int16)(p)) }
func _fromInt32Ptr(p unsafe.Pointer, to Value) error   { return AssignFromInt(to, *(*int32)(p)) }
func _fromInt64Ptr(p unsafe.Pointer, to Value) error   { return AssignFromInt(to, *(*int64)(p)) }
func _fromUintPtr(p unsafe.Pointer, to Value) error    { return AssignFromUint(to, *(*uint)(p)) }
func _fromUint8Ptr(p unsafe.Pointer, to Value) error   { return AssignFromUint(to, *(*uint8)(p)) }
func _fromUint16Ptr(p unsafe.Pointer, to Value) error  { return AssignFromUint(to, *(*uint16)(p)) }
func _fromUint32Ptr(p unsafe.Pointer, to Value) error  { return AssignFromUint(to, *(*uint32)(p)) }
func _fromUint64Ptr(p unsafe.Pointer, to Value) error  { return AssignFromUint(to, *(*uint64)(p)) }
func _fromFloat32Ptr(p unsafe.Pointer, to Value) error { return AssignFromFloat(to, *(*float32)(p)) }
func _fromFloat64Ptr(p unsafe.Pointer, to Value) error { return AssignFromFloat(to, *(*float64)(p)) }
func _fromStringPtr(p unsafe.Pointer, to Value) error  { return AssignFromString(to, *(*string)(p)) }
func _fromBigIntPtr(p unsafe.Pointer, to Value) error  { return AssignFromBigInt(to, (*big.Int)(p)) }
func _fromBigFloatPtr(p unsafe.Pointer, to Value) error {
	return AssignFromBigFloat(to, (*big.Float)(p))
}
func _fromBigRatPtr(p unsafe.Pointer, to Value) error { return AssignFromBigRat(to, (*big.Rat)(p)) }
func _fromDurationPtr(p unsafe.Pointer, to Value) error {
	return AssignFromDuration(to, *(*time.Duration)(p))
}
func _fromTimePtr(p unsafe.Pointer, to Value) error { return AssignFromTime(to, *(*time.Time)(p)) }

var structMetaCache sync.Map // map[string]fieldInfo

type fieldInfo struct {
	index          []int
	basePtrAtIndex int
	ptrOffset      uintptr
	typ            reflect.Type
}

func initFieldInfo() fieldInfo {
	return fieldInfo{
		basePtrAtIndex: -1,
	}
}

func (f fieldInfo) fork() fieldInfo {
	var index []int
	if len(f.index) > 0 {
		index = make([]int, len(f.index))
		copy(index, f.index)
	}

	return fieldInfo{
		index:          index,
		basePtrAtIndex: f.basePtrAtIndex,
		ptrOffset:      f.ptrOffset,
		typ:            f.typ,
	}
}

func (f fieldInfo) equals(another fieldInfo) bool {
	return reflect.DeepEqual(f.index, another.index) &&
		f.basePtrAtIndex == another.basePtrAtIndex &&
		f.ptrOffset == another.ptrOffset &&
		f.typ == another.typ
}

func normalizeFieldInfo(info fieldInfo) fieldInfo {
	if info.typ.Kind() == reflect.Pointer {
		info.basePtrAtIndex = len(info.index)
		info.ptrOffset = 0
	}
	return info
}

func (f fieldInfo) isBasePtrToInstance() bool {
	return f.basePtrAtIndex == -1
}

func parseStructFields(rt reflect.Type) map[string]fieldInfo {
	if cached, ok := structMetaCache.Load(rt); ok {
		return cached.(map[string]fieldInfo)
	}

	var (
		fields       = make(map[string]fieldInfo)
		visitedTypes = make(map[reflect.Type]bool)
	)
	visitedTypes[rt] = true
	_parseStructFields(rt, initFieldInfo(), fields, visitedTypes)

	// 存入快取 (LoadOrStore 避免併發競爭重複寫入)
	actual, _ := structMetaCache.LoadOrStore(rt, fields)
	return actual.(map[string]fieldInfo)
}

func _parseStructFields(rt reflect.Type, state fieldInfo, metadata map[string]fieldInfo,
	visitedTypes map[reflect.Type]bool) {

	for i := 0; i < rt.NumField(); i++ {
		f := rt.Field(i)

		// skipped all unexported fields
		if f.PkgPath != "" && !f.Anonymous {
			continue
		}

		// checking anonymous struct (including *Base)
		fieldType := f.Type
		if fieldType.Kind() == reflect.Pointer {
			fieldType = fieldType.Elem()
		}

		if f.Anonymous && fieldType.Kind() == reflect.Struct {
			if visitedTypes[fieldType] {
				panic(fmt.Sprintf("invalid recursive type %s", fieldType))
			}
			visitedTypes[fieldType] = true

			_state := state.fork()
			if f.Type.Kind() == reflect.Pointer {
				_state.basePtrAtIndex = len(state.index)
				_state.ptrOffset = 0 // reset offset
			} else {
				_state.ptrOffset = state.ptrOffset + f.Offset
			}
			_state.index = append(state.index, i)
			_parseStructFields(fieldType, _state, metadata, visitedTypes)
			continue
		}

		fieldName := strings.ToLower(f.Name)
		_, exists := metadata[fieldName]
		if !exists {
			info := fieldInfo{
				index:          append(state.index, i),
				basePtrAtIndex: state.basePtrAtIndex,
				ptrOffset:      state.ptrOffset + f.Offset,
				typ:            f.Type,
			}
			metadata[fieldName] = normalizeFieldInfo(info)
		}
	}

	// 離開此分支時移除，避免「同一個非遞迴型別被兩個不同欄位重複引用（鑽石依賴）」時誤判
	if visitedTypes[rt] {
		delete(visitedTypes, rt)
	}
}
