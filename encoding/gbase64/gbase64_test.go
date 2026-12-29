package gbase64

import (
	"bytes"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	data := []byte{0, 255, 42}
	got, err := Decode(Encode(data))
	if err != nil || !bytes.Equal(got, data) {
		t.Fatal(got, err)
	}
	if _, err := DecodeString("!"); err == nil {
		t.Fatal("invalid input accepted")
	}
}
