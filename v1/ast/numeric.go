package ast

import (
	"cmp"

	"github.com/open-policy-agent/opa/v1/util"
)

type (
	// Int64er represents types that potentially provide an int64 value.
	Int64er interface {
		Int64() (int64, bool)
	}
	// Float64er represents types that potentially provide a float64 value.
	Float64er interface {
		Float64() (float64, bool)
	}
	// Numeric represents a numeric AST [Value] type.
	Numeric interface {
		Value
		Int64er
		Float64er
		Equal(Value) bool
		AppendText([]byte) ([]byte, error)
	}
)

func CompareInt[T, U util.Integer](a T, b U) int {
	aIsUint, bIsUint := ^T(0) > 0, ^U(0) > 0
	switch {
	case aIsUint && bIsUint:
		return cmp.Compare(uint64(a), uint64(b))
	case !aIsUint && !bIsUint:
		return cmp.Compare(int64(a), int64(b))
	case !aIsUint && bIsUint:
		ia := int64(a)
		if ia < 0 {
			return -1
		}
		return cmp.Compare(uint64(ia), uint64(b))
	default:
		ib := int64(b)
		if ib < 0 {
			return 1
		}
		return cmp.Compare(uint64(a), uint64(ib))
	}
}

func bestIntValue[T util.Integer](i T) Value {
	if InInt64Range(i) {
		return Int64(i)
	}
	return internedIntNumberValue(int(i))
}
