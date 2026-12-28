package runtime

import (
	"math"
	"reflect"
	"unsafe"
)

func __Ptr[T any](v T) *T {
	return &v
}

func __IsType[T any](x any) bool {
	_, ok := x.(T)
	return ok
}

func __IsSame(v1, v2 reflect.Value) bool {
	type visit struct {
		p1  unsafe.Pointer
		p2  unsafe.Pointer
		typ reflect.Type
	}
	var deepValueEqual func(v1, v2 reflect.Value, visited map[visit]bool) bool

	deepValueEqual = func(v1, v2 reflect.Value, visited map[visit]bool) bool {
		// 1. 處理無效值 (如 nil interface)
		if !v1.IsValid() || !v2.IsValid() {
			return v1.IsValid() == v2.IsValid()
		}

		// 2. 處理指標與 Interface：不斷解引用直到取得實際的值，或確認為 nil
		for v1.Kind() == reflect.Ptr || v1.Kind() == reflect.Interface {
			if v1.IsNil() {
				v1 = reflect.Value{} // 轉為 Invalid 代表 nil
				break
			}
			v1 = v1.Elem()
		}
		for v2.Kind() == reflect.Ptr || v2.Kind() == reflect.Interface {
			if v2.IsNil() {
				v2 = reflect.Value{} // 轉為 Invalid 代表 nil
				break
			}
			v2 = v2.Elem()
		}

		// 解引用後再次檢查是否為 nil (Invalid)
		if !v1.IsValid() || !v2.IsValid() {
			return v1.IsValid() == v2.IsValid()
		}

		// 3. 型別必須完全一致
		if v1.Type() != v2.Type() {
			return false
		}

		// 4. 循環參照檢查 (針對可定址的指標型別或 Slice/Map)
		if v1.CanAddr() && v2.CanAddr() {
			addr1 := unsafe.Pointer(v1.UnsafeAddr())
			addr2 := unsafe.Pointer(v2.UnsafeAddr())
			if uintptr(addr1) > uintptr(addr2) {
				addr1, addr2 = addr2, addr1
			}
			v := visit{addr1, addr2, v1.Type()}
			if visited[v] {
				return true
			}
			visited[v] = true
		}

		// 5. 依據不同 Kind 進行內容比對
		switch v1.Kind() {
		case reflect.Bool:
			return v1.Bool() == v2.Bool()

		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return v1.Int() == v2.Int()

		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
			return v1.Uint() == v2.Uint()

		case reflect.Float32, reflect.Float64:
			f1, f2 := v1.Float(), v2.Float()
			// 處理 NaN == NaN 的特殊情況（視需求決定，標準 DeepEqual 中 NaN != NaN）
			if math.IsNaN(f1) && math.IsNaN(f2) {
				return true
			}
			return f1 == f2

		case reflect.Complex64, reflect.Complex128:
			return v1.Complex() == v2.Complex()

		case reflect.String:
			return v1.String() == v2.String()

		case reflect.Array:
			for i := 0; i < v1.Len(); i++ {
				if !deepValueEqual(v1.Index(i), v2.Index(i), visited) {
					return false
				}
			}
			return true

		case reflect.Slice:
			if v1.IsNil() != v2.IsNil() {
				// 注意：若希望 nil slice 與 empty slice ([]int{}) 視為相同，可移除此判斷
				return false
			}
			if v1.Len() != v2.Len() {
				return false
			}
			if v1.UnsafePointer() == v2.UnsafePointer() {
				return true
			}
			for i := 0; i < v1.Len(); i++ {
				if !deepValueEqual(v1.Index(i), v2.Index(i), visited) {
					return false
				}
			}
			return true

		case reflect.Struct:
			for i, n := 0, v1.NumField(); i < n; i++ {
				if !deepValueEqual(v1.Field(i), v2.Field(i), visited) {
					return false
				}
			}
			return true

		case reflect.Map:
			if v1.IsNil() != v2.IsNil() {
				return false
			}
			if v1.Len() != v2.Len() {
				return false
			}
			if v1.UnsafePointer() == v2.UnsafePointer() {
				return true
			}
			for _, k := range v1.MapKeys() {
				val1 := v1.MapIndex(k)
				val2 := v2.MapIndex(k)
				if !val1.IsValid() || !val2.IsValid() || !deepValueEqual(val1, val2, visited) {
					return false
				}
			}
			return true

		case reflect.Func:
			// 函式只有在兩者皆為 nil 時才視為相等
			return v1.IsNil() && v2.IsNil()

		case reflect.Chan:
			return v1.UnsafePointer() == v2.UnsafePointer()

		default:
			return false
		}
	}

	visited := make(map[visit]bool)
	return deepValueEqual(v1, v2, visited)
}
