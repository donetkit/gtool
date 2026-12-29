package grand

import (
	"testing"
)

func TestAlphabet(t *testing.T) {
	if Str("a", 8) != "aaaaaaaa" || Str("", 3) != "" {
		t.Fatal("alphabet")
	}
	for range 100 {
		if x := Intn(7); x < 0 || x >= 7 {
			t.Fatal(x)
		}
	}
}
