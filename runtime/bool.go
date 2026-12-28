package runtime

import (
	"errors"
	"strconv"
)

type Bool bool

func InitBool(value bool) Bool {
	return Bool(value)
}

func (b Bool) Text() string {
	return strconv.FormatBool(bool(b))
}

// Equal implements [Value].
func (b Bool) Equal(value Value) bool {
	if value.Type() == b.Type() {
		other, ok := value.(Bool)

		if ok {
			return bool(b) == bool(other)
		}
	}
	return false
}

// String implements [Value].
func (b Bool) String() string {
	return b.Text()
}

// Type implements [Value].
func (b Bool) Type() string {
	return TypeBool
}

// ToBool implements [BoolConvertible].
func (b Bool) ToBool(to *bool) error {
	if to == nil {
		return errors.New("null argument")
	}

	*to = bool(b)
	return nil
}

// ToString implements [StringConvertible].
func (b Bool) ToString(to *string) error {
	if to == nil {
		return errors.New("null argument")
	}

	*to = b.Text()
	return nil
}

// SetBool implements [BoolAssignable].
func (b *Bool) SetBool(value bool) error {
	*b = Bool(value)
	return nil
}

// SetString implements [StringAssignable].
func (b *Bool) SetString(value string) error {
	v, err := parseBool(value)
	if err != nil {
		return err
	}
	*b = Bool(v)
	return nil
}
