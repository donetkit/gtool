package gring

import (
	"slices"
	"testing"
)

func TestWrap(t *testing.T) {
	r := New(2, true)
	r.Put(1).Put(2).Put(3)
	if r.Len() != 2 || !slices.Equal(r.SliceNext(), []any{2, 3}) {
		t.Fatal(r.SliceNext())
	}
}
