package gsha1

import (
	"testing"
)

func TestDigest(t *testing.T) {
	if got := Encrypt("abc"); got != "a9993e364706816aba3e25717850c26c9cd0d89d" {
		t.Fatal(got)
	}
}
