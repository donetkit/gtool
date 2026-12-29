package gaes

import (
	"testing"
)

func TestRoundTrip(t *testing.T) {
	key := []byte("0123456789abcdef")
	data := []byte("round trip")
	enc, err := Encrypt(data, key)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Decrypt(enc, key)
	if err != nil || string(got) != "round trip" {
		t.Fatal(got, err)
	}
}
