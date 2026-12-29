package ghash

import (
	"testing"
)

func TestStringBytes(t *testing.T) {
	for _, s := range []string{"", "abc", "a\x00b"} {
		if FnvString(s) != Fnv([]byte(s)) {
			t.Fatal(s)
		}
	}
}
