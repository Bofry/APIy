package runtime

import "fmt"

type Object map[string]Value

// Equal implements [Value].
func (o Object) Equal(value Value) bool {
	if value.Type() == o.Type() {
		other, ok := value.(Object)

		if ok && len(o) == len(other) {
			for k, v := range o {
				if !v.Equal(other[k]) {
					return false
				}
			}
			return true
		}
	}
	return false
}

// String implements [Value].
func (o Object) String() string {
	return fmt.Sprintf("%v", map[string]Value(o))
}

// Type implements [Value].
func (o Object) Type() string {
	return TypeObject
}
