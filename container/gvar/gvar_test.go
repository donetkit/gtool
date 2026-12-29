package gvar

import (
	"slices"
	"testing"
)

func TestConversion(t *testing.T) {
	v := New("42", true)
	if v.Int() != 42 || v.IsNil() {
		t.Fatal(v)
	}
	v.Set([]string{"2", "3"})
	if !slices.Equal(v.Ints(), []int{2, 3}) {
		t.Fatal(v)
	}
}
