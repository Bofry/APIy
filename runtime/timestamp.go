package runtime

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
	"time"
)

const (
	minTimestampPrec     = time.Nanosecond
	maxTimestampPrec     = time.Second
	baseTimestampPrec    = time.Second
	maxTimestampFracSize = 9 // int(math.Log10(float64(maxTimestampPrec)))

	_timestampFloatPrec = maxTimestampFracSize + 1
)

var (
	unixTimestampZero = time.Unix(0, 0)
	ratMaxInt64       = new(big.Rat).SetInt64(math.MaxInt64)
	ratMinInt64       = new(big.Rat).SetInt64(math.MinInt64)
)

func init() {
	if maxTimestampFracSize != int(math.Log10(float64(maxTimestampPrec))) {
		panic("assert(): invalid const `maxTimestampFracSize`")
	}
}

type Timestamp struct {
	datetime time.Time
	prec     time.Duration
}

func InitTimestamp(value time.Time, prec time.Duration) Timestamp {
	if !IsValidTimestampPrec(prec) {
		panic("invalid argument: the 'prec' must be one of Second, Millisecond, Microsecond or Nanosecond")
	}
	return Timestamp{
		datetime: value,
		prec:     prec,
	}
}

func IsValidTimestampPrec(prec time.Duration) bool {
	if prec >= minTimestampPrec && prec <= maxTimestampPrec {
		switch prec {
		case Second, Millisecond, Microsecond, Nanosecond:
			return true
		}
		return false
	}
	return false
}

func (t Timestamp) Time() time.Time {
	return t.datetime
}

func (t Timestamp) Prec() time.Duration {
	return t.prec
}

func (t Timestamp) SetPrec(prec time.Duration) {
	if !IsValidTimestampPrec(prec) {
		panic("invalid argument: the 'prec' must be one of Second, Millisecond, Microsecond or Nanosecond")
	}
	t.prec = prec
}

// Equal implements [Value].
func (t Timestamp) Equal(value Value) bool {
	if value.Type() == t.Type() {
		other, ok := value.(Timestamp)

		if ok {
			return t.datetime.Equal(other.datetime) &&
				t.prec == other.prec
		}
	}
	return false
}

// String implements [Value].
func (t Timestamp) String() string {
	s := t.text()
	return strings.TrimRight(s, "0")
}

// Type implements [Value].
func (t Timestamp) Type() string {
	return TypeTimestamp
}

// ToInt implements [IntegerConvertible].
func (t Timestamp) ToInt(to *int) error {
	if to == nil {
		return errors.New("null argument")
	}

	i64, ok := t.wholePartInt()
	if !ok || i64 < math.MinInt || i64 > math.MaxInt {
		return errors.New("out of range")
	}
	*to = int(i64)
	return nil
}

// ToInt8 implements [IntegerConvertible].
func (t Timestamp) ToInt8(to *int8) error {
	if to == nil {
		return errors.New("null argument")
	}

	i64, ok := t.wholePartInt()
	if !ok || i64 < math.MinInt8 || i64 > math.MaxInt8 {
		return errors.New("out of range")
	}
	*to = int8(i64)
	return nil
}

// ToInt16 implements [IntegerConvertible].
func (t Timestamp) ToInt16(to *int16) error {
	if to == nil {
		return errors.New("null argument")
	}

	i64, ok := t.wholePartInt()
	if !ok || i64 < math.MinInt16 || i64 > math.MaxInt16 {
		return errors.New("out of range")
	}
	*to = int16(i64)
	return nil
}

// ToInt32 implements [IntegerConvertible].
func (t Timestamp) ToInt32(to *int32) error {
	if to == nil {
		return errors.New("null argument")
	}

	i64, ok := t.wholePartInt()
	if !ok || i64 < math.MinInt32 || i64 > math.MaxInt32 {
		return errors.New("out of range")
	}
	*to = int32(i64)
	return nil
}

// ToInt64 implements [IntegerConvertible].
func (t Timestamp) ToInt64(to *int64) error {
	if to == nil {
		return errors.New("null argument")
	}

	i64, ok := t.wholePartInt()
	if !ok {
		return errors.New("out of range")
	}
	*to = i64
	return nil
}

// ToUint implements [IntegerConvertible].
func (t Timestamp) ToUint(to *uint) error {
	if to == nil {
		return errors.New("null argument")
	}

	u64, ok := t.wholePartUint()
	if !ok || u64 < 0 || uint64(u64) > math.MaxUint {
		return errors.New("out of range")
	}
	*to = uint(u64)
	return nil
}

// ToUint8 implements [IntegerConvertible].
func (t Timestamp) ToUint8(to *uint8) error {
	if to == nil {
		return errors.New("null argument")
	}

	u64, ok := t.wholePartUint()
	if !ok || u64 < 0 || u64 > math.MaxUint8 {
		return errors.New("out of range")
	}
	*to = uint8(u64)
	return nil
}

// ToUint16 implements [IntegerConvertible].
func (t Timestamp) ToUint16(to *uint16) error {
	if to == nil {
		return errors.New("null argument")
	}

	u64, ok := t.wholePartUint()
	if !ok || u64 < 0 || u64 > math.MaxUint16 {
		return errors.New("out of range")
	}
	*to = uint16(u64)
	return nil
}

// ToUint32 implements [IntegerConvertible].
func (t Timestamp) ToUint32(to *uint32) error {
	if to == nil {
		return errors.New("null argument")
	}

	u64, ok := t.wholePartUint()
	if !ok || u64 < 0 || u64 > math.MaxUint32 {
		return errors.New("out of range")
	}
	*to = uint32(u64)
	return nil
}

// ToUint64 implements [IntegerConvertible].
func (t Timestamp) ToUint64(to *uint64) error {
	if to == nil {
		return errors.New("null argument")
	}

	u64, ok := t.wholePartUint()
	if !ok {
		return errors.New("out of range")
	}
	*to = uint64(u64)
	return nil
}

// ToFloat32 implements [FloatConvertible].
func (t Timestamp) ToFloat32(to *float32) error {
	if to == nil {
		return errors.New("null argument")
	}

	var v float64
	if err := t.ToFloat64(&v); err != nil {
		return err
	}
	if v < -math.MaxFloat32 || v > math.MaxFloat32 {
		return errors.New("out of range")
	}
	*to = float32(v)
	return nil
}

// ToFloat64 implements [FloatConvertible].
func (t Timestamp) ToFloat64(to *float64) error {
	if to == nil {
		return errors.New("null argument")
	}

	f64, err := strconv.ParseFloat(t.text(), 64)
	if err != nil {
		return err
	}
	*to = f64
	return nil
}

// ToBigInt implements [DecimalConvertible].
func (t Timestamp) ToBigInt(to **big.Int) error {
	if to == nil {
		return errors.New("null argument")
	}

	i64, ok := t.wholePartInt()
	if !ok {
		return errors.New("out of range")
	}
	*to = newIf(*to).SetInt64(i64)
	return nil
}

// ToBigFloat implements [DecimalConvertible].
func (t Timestamp) ToBigFloat(to **big.Float) error {
	if to == nil {
		return errors.New("null argument")
	}
	z := t.asRatInternal()
	*to = newIf(*to).SetRat(z)
	return nil
}

// ToBigRat implements [DecimalConvertible].
func (t Timestamp) ToBigRat(to **big.Rat) error {
	if to == nil {
		return errors.New("null argument")
	}
	v := newIf(*to)
	t.toRatInternal(v)
	*to = v
	return nil
}

// ToString implements [StringConvertible].
func (t Timestamp) ToString(to *string) error {
	if to == nil {
		return errors.New("null argument")
	}

	*to = t.text()
	return nil
}

// ToTime implements [TimeConvertible].
func (t Timestamp) ToTime(to *time.Time) error {
	if to == nil {
		return errors.New("null argument")
	}

	*to = t.datetime
	return nil
}

// SetInt64 implements [IntegerAssignable].
func (t *Timestamp) SetInt64(value int64) error {
	if value == 0 {
		t.datetime = time.Unix(0, 0)
		return nil
	}

	var (
		sec  = (value / (int64(maxTimestampPrec / t.prec)))
		nsec = (value % (int64(maxTimestampPrec / t.prec))) * int64(t.prec)
	)

	t.datetime = time.Unix(sec, nsec)
	return nil
}

// SetUint64 implements [IntegerAssignable].
func (t *Timestamp) SetUint64(value uint64) error {
	if value == 0 {
		t.datetime = time.Unix(0, 0)
		return nil
	}
	var (
		sec  = (value / (uint64(maxTimestampPrec / t.prec)))
		nsec = (value % (uint64(maxTimestampPrec / t.prec))) * uint64(t.prec)
	)
	if sec > math.MaxInt64 || nsec > math.MaxInt64 {
		return errors.New("out of range")
	}

	t.datetime = time.Unix(int64(sec), int64(nsec))
	return nil
}

// SetFloat64 implements [FloatAssignable].
func (t *Timestamp) SetFloat64(value float64) error {
	if value == 0 {
		t.datetime = time.Unix(0, 0)
		return nil
	}

	if math.IsNaN(value) || math.IsInf(value, 0) {
		return errors.New("invalid operation")
	}

	if value < math.MinInt64 || value > math.MaxInt64 {
		return errors.New("out of range")
	}

	z := new(big.Rat).SetFloat64(value)
	if z == nil {
		// We won't get a nil big.Rat because non-finite values
		// are checked earlier.
		panic("assert(): `value` should be non-finite values")
	}
	return t.setRatInternal(z)
}

// SetBigInt implements [DecimalAssignable].
func (t *Timestamp) SetBigInt(value *big.Int) error {
	if value == nil {
		return errors.New("invalid argument")
	}
	z := new(big.Rat).SetInt(value)
	return t.setRatInternal(z)
}

// SetBigFloat implements [DecimalAssignable].
func (t *Timestamp) SetBigFloat(value *big.Float) error {
	if value == nil {
		return errors.New("invalid argument")
	}

	if value.IsInf() {
		return errors.New("out of range")
	}
	z, acc := value.Rat(nil)
	if acc != big.Exact || z == nil {
		return errors.New("out of range")
	}
	return t.setRatInternal(z)
}

// SetBigRat implements [DecimalAssignable].
func (t *Timestamp) SetBigRat(value *big.Rat) error {
	if value == nil {
		return errors.New("invalid argument")
	}
	return t.setRatInternal(value)
}

// SetString implements [StringAssignable].
func (t *Timestamp) SetString(s string) error {
	z, ok := new(big.Rat).SetString(s)
	if !ok || z == nil {
		if tm, ok := parseTimeString(s); ok {
			return t.SetTime(tm)
		}
		return errors.New("invalid argument")
	}

	if z.Cmp(ratMinInt64) < 0 || z.Cmp(ratMaxInt64) > 0 {
		return errors.New("out of range")
	}
	return t.setRatInternal(z)
}

// SetTime implements [TimeAssignable].
func (t *Timestamp) SetTime(value time.Time) error {
	t.datetime = value
	return nil
}

func (t Timestamp) text() string {
	z := t.asRatInternal()

	if z.IsInt() {
		return z.Num().String()
	}

	s := z.FloatString(_timestampFloatPrec)
	if pos := strings.Index(s, "."); pos != -1 {
		var (
			fracPrec = t.fracPrec()
		)

		if (len(s) - pos) > fracPrec {
			s = s[:pos+1+fracPrec]
		}
	}
	return s
}

func (t Timestamp) fracPrec() int {
	return int(math.Log10(float64(t.prec)))
}

func (t Timestamp) wholePartInt() (int64, bool) {
	var (
		dt = t.datetime
	)

	// The safe range for `time.Time.UnixNano()` is between 1678 and 2262.
	if year := dt.Year(); year >= 1678 && year <= 2622 {
		return dt.UnixNano() / int64(t.prec), true
	}

	z := t.asRatInternal()
	whole := new(big.Int).Quo(z.Num(), z.Denom())
	if whole.IsInt64() {
		return whole.Int64(), true
	}
	return 0, false
}

func (t Timestamp) wholePartUint() (uint64, bool) {
	var (
		dt = t.datetime
	)

	// Ignored the datetime before 1970-01-01 00:00:00 +0000 UTC
	if dt.Before(unixTimestampZero) {
		return 0, false
	}
	// The safe range for `time.Time.UnixNano()` is between 1678 and 2262.
	if year := dt.Year(); year >= 1678 && year <= 2622 {
		unixnano := dt.UnixNano()
		if unixnano < 0 {
			return 0, false
		}
		return uint64(unixnano / int64(t.prec)), true
	}

	z := t.asRatInternal()
	whole := new(big.Int).Quo(z.Num(), z.Denom())
	if whole.IsUint64() {
		return whole.Uint64(), true
	}
	return 0, false
}

func (t Timestamp) asRatInternal() *big.Rat {
	z := new(big.Rat)
	t.toRatInternal(z)
	return z
}

func (t Timestamp) toRatInternal(to *big.Rat) {
	var (
		sec  = big.NewInt(t.datetime.Unix())
		nsec = big.NewInt(int64(t.datetime.Nanosecond()))
	)
	ts := new(big.Int).Mul(sec, big.NewInt(int64(maxTimestampPrec)))
	ts = ts.Add(ts, nsec)

	to.SetFrac(ts, big.NewInt(int64(t.prec)))
}

func (t *Timestamp) setRatInternal(v *big.Rat) error {
	q := new(big.Int).Quo(v.Num(), v.Denom())
	if !q.IsInt64() {
		return errors.New("invalid argument")
	}

	whole := q.Int64()
	frac := v.Sub(v, new(big.Rat).SetInt(q))

	var (
		sec  = (whole / (int64(maxTimestampPrec / t.prec)))
		nsec = (whole % (int64(maxTimestampPrec / t.prec))) * int64(t.prec)
	)

	if frac.Sign() != 0 && t.prec != time.Nanosecond {
		var (
			signSize     = 0
			fracPartSize = t.fracPrec() // it could be 9(sec), 6(ms), or 3(us)
		)
		if frac.Sign() < 0 {
			signSize = 1
		}

		fracPart := (frac.FloatString(_timestampFloatPrec)[2+signSize:])[:fracPartSize]
		i64, err := strconv.ParseInt(fracPart, 10, 64)
		if err != nil {
			// It should not be occurred.
			return errors.Join(errors.New("runtime error"), err)
		}

		if frac.Sign() < 0 {
			nsec -= i64
		} else {
			nsec += i64
		}
	}

	t.datetime = time.Unix(sec, nsec)
	return nil
}

func (t *Timestamp) setFloat64Internal(value float64) error {
	whole := int64(value)
	frac := value - float64(whole)
	if frac != 0 {
		if whole < 0 {
			whole = whole - 1
		}
	}

	var (
		sec  = (whole / (int64(maxTimestampPrec / t.prec)))
		nsec = (whole % (int64(maxTimestampPrec / t.prec))) * int64(t.prec)
	)

	if frac != 0 && t.prec != time.Nanosecond {
		var (
			signSize       = 0
			fracPartSize   = t.fracPrec()                          // it could be 9(sec), 6(ms), or 3(us)
			fracPartFormat = fmt.Sprintf("%%.%df", fracPartSize+1) // it could be 0.10f, 0.7f, or 0.4f
		)
		if math.Signbit(value) {
			signSize = 1
		}

		fracPart := (fmt.Sprintf(fracPartFormat, value-float64(whole))[2+signSize:])[:fracPartSize]
		i64, err := strconv.ParseInt(fracPart, 10, 64)
		if err != nil {
			return errors.New("runtime error")
		}

		nsec += i64
	}

	t.datetime = time.Unix(sec, nsec)
	return nil
}
