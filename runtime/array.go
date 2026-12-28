package runtime

import "fmt"

type Array []Value

func (a Array) Values() []Value {
	return []Value(a)
}

// Equal implements [Value].
func (a Array) Equal(value Value) bool {
	if value.Type() == a.Type() {
		other, ok := value.(Array)

		if ok && len(a) == len(other) {
			for i := 0; i < len(a); i++ {
				if !a[i].Equal(other[i]) {
					return false
				}
			}
			return true
		}
	}
	return false
}

// String implements [Value].
func (a Array) String() string {
	return fmt.Sprint([]Value(a))
}

// Type implements [Value].
func (a Array) Type() string {
	return TypeArray
}
