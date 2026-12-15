package ast_test

import (
	"encoding/json"
	"strconv"
	"testing"

	"github.com/open-policy-agent/opa/v1/ast"
)

func TestUint8Equal(t *testing.T) {
	if ast.Uint8(42).Equal(ast.Number("42")) != true {
		t.Errorf("expected Uint8(42) to equal Number(\"42\")")
	}
}

func BenchmarkNumericEqual(b *testing.B) {
	ui8 := ast.Uint8(255)
	num := ast.Number("255")

	b.Run("NumberEqualNumber", func(b *testing.B) {
		for b.Loop() {
			_ = num.Equal(num)
		}
	})

	b.Run("Uint8EqualNumber", func(b *testing.B) {
		for b.Loop() {
			_ = ui8.Equal(num)
		}
	})

	b.Run("Uint8EqualUint8", func(b *testing.B) {
		for b.Loop() {
			_ = ui8.Equal(ui8)
		}
	})

	b.Run("Uint8 == Uint8", func(b *testing.B) {
		other := ui8
		for b.Loop() {
			_ = ui8 == other
		}
	})
}

func TestUint8String(t *testing.T) {
	for i := range ast.Uint8(255) {
		got := i.String()
		exp := strconv.Itoa(int(i))
		if got != exp {
			t.Errorf("expected Uint8(%d).String() to be %q, got %q", i, exp, got)
		}
	}
}

func BenchmarkUint8String(b *testing.B) {
	for b.Loop() {
		for i := range ast.Uint8(255) {
			_ = i.String()
		}
	}
}

func TestUint8JSONRoundTrip(t *testing.T) {
	i := ast.Uint8(42)
	b, err := json.Marshal(&i)
	if err != nil {
		t.Errorf("expected JSON marshal to succeed, got error: %v", err)
	}
	if string(b) != "42" {
		t.Errorf("expected JSON marshal to produce 42, got %s", string(b))
	}

	var j ast.Uint8
	if err := json.Unmarshal(b, &j); err != nil {
		t.Errorf("expected JSON unmarshal to succeed, got error: %v", err)
	}
	if i != j {
		t.Errorf("expected JSON round-trip to preserve value, got %v, want %v", j, i)
	}
}
