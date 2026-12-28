package runtime

import "fmt"

type UserData struct {
	data any
}

func InitUserData(v any) UserData {
	return UserData{v}
}

func (u UserData) Value() any {
	return u.data
}

// Equal implements [Value].
func (u UserData) Equal(value Value) bool {
	if value.Type() == u.Type() {
		other, ok := value.(UserData)

		if ok {
			return u.data == other.data
		}
	}
	return false
}

// String implements [Value].
func (u UserData) String() string {
	return fmt.Sprint(u.data)
}

// Type implements [Value].
func (u UserData) Type() string {
	return TypeUserData
}
