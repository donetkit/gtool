package gcrc32

import (
	"testing"
)

func TestChecksum(t *testing.T) {
	if got := Encrypt("123456789"); got != 0xcbf43926 {
		t.Fatalf("%x", got)
	}
}
