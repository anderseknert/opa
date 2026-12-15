package ast

import (
	"errors"

	"github.com/open-policy-agent/opa/v1/util"
)

type Uint8 uint8

const uint8Padded = "0  1  2  3  4  5  6  7  8  9  " +
	"10 11 12 13 14 15 16 17 18 19 20 21 22 23 24 25 26 27 28 29 " +
	"30 31 32 33 34 35 36 37 38 39 40 41 42 43 44 45 46 47 48 49 " +
	"50 51 52 53 54 55 56 57 58 59 60 61 62 63 64 65 66 67 68 69 " +
	"70 71 72 73 74 75 76 77 78 79 80 81 82 83 84 85 86 87 88 89 " +
	"90 91 92 93 94 95 96 97 98 99 " +
	"100101102103104105106107108109110111112113114115116117118119" +
	"120121122123124125126127128129130131132133134135136137138139" +
	"140141142143144145146147148149150151152153154155156157158159" +
	"160161162163164165166167168169170171172173174175176177178179" +
	"180181182183184185186187188189190191192193194195196197198199" +
	"200201202203204205206207208209210211212213214215216217218219" +
	"220221222223224225226227228229230231232233234235236237238239" +
	"240241242243244245246247248249250251252253254255"

var (
	errInvalidUint8  = errors.New("invalid uint8 value")
	errUint8Overflow = errors.New("uint8 value out of range (0-255)")

	_ Numeric = Uint8(0)
	_ Value   = Uint8(0)
)

func (i Uint8) Int64() (int64, bool) {
	return int64(i), true
}

func (i Uint8) Float64() (float64, bool) {
	return float64(i), true
}

func (i Uint8) String() string {
	idx := int(i) * 3
	len := 1 - ((9 - int(i)) >> 31) - ((99 - int(i)) >> 31)
	return uint8Padded[idx : idx+len]
}

func (i Uint8) Hash() int {
	return int(i)
}

func (i Uint8) IsGround() bool {
	return true
}

func (i Uint8) Find(path Ref) (Value, error) {
	if len(path) == 0 {
		return intNumberValues[int(i)], nil
	}
	return nil, errFindNotFound
}

func (i Uint8) StringLength() int {
	return util.NumDigitsInt(i)
}

func (i Uint8) AppendText(buf []byte) ([]byte, error) {
	return util.AppendInt(buf, i), nil
}

func (i Uint8) Compare(other Value) int {
	if o, ok := other.(Int64er); ok {
		if oi, ok := o.Int64(); ok {
			return CompareInt(i, oi)
		}
		return Number(i.String()).Compare(other)
	}
	return valueTypeCompare(i, other)
}

func (i Uint8) Equal(other Value) bool {
	switch v := other.(type) {
	case Uint8:
		return i == v
	case Int64er:
		oi, ok := v.Int64()
		return ok && int64(i) == oi
	default:
		return false
	}
}

func (i Uint8) MarshalJSON() ([]byte, error) {
	return util.StringToByteSlice(i.String()), nil
}

func (i *Uint8) UnmarshalJSON(b []byte) error {
	if len(b) == 4 && b[0] == 'n' && b[1] == 'u' && b[2] == 'l' && b[3] == 'l' {
		return nil
	}

	if len(b) == 0 || len(b) > 3 {
		if len(b) == 0 {
			return errInvalidUint8
		}
		return errUint8Overflow
	}

	var val uint16
	for _, b := range b {
		d := b - '0'
		if d > 9 {
			return errInvalidUint8
		}
		val = val*10 + uint16(d)
	}

	if val > 255 {
		return errUint8Overflow
	}

	*i = Uint8(val)
	return nil
}

func InUint8Range[T util.Integer](i T) bool {
	if ^T(0) > 0 { // unsigned
		return uint64(i) <= 255
	}
	return int64(i) >= 0 && int64(i) <= 255
}
