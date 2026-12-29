package gutil

import (
	"slices"
	"testing"
)

func TestDelete(t *testing.T) {
	if got := SliceDelete([]any{1, 2, 3}, 1); !slices.Equal(got, []any{1, 3}) {
		t.Fatal(got)
	}
	if got := SliceDelete([]any{1}, -1); len(got) != 1 {
		t.Fatal(got)
	}
}
