package gdes

import (
	"testing"
)

func TestRoundTrip(t *testing.T) {
	key, iv := []byte("12345678"), []byte("abcdefgh")
	enc, err := EncryptCBC([]byte("round trip"), key, iv, PKCS5PADDING)
	if err != nil {
		t.Fatal(err)
	}
	got, err := DecryptCBC(enc, key, iv, PKCS5PADDING)
	if err != nil || string(got) != "round trip" {
		t.Fatal(got, err)
	}
}
