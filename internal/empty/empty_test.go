package empty

import (
	"testing"
)

func TestEmpty(t *testing.T) {
	var p *int
	if !IsNil(p) || !IsEmpty([]int{}) || IsEmpty([]int{0}) || IsNil(0) {
		t.Fatal("empty or nil classification")
	}
}
