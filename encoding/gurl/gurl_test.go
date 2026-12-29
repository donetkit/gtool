package gurl

import (
	"testing"
)

func TestEscaping(t *testing.T) {
	s := "a+b c&d=/"
	got, err := Decode(Encode(s))
	if err != nil || got != s {
		t.Fatal(got, err)
	}
	if _, err := Decode("%zz"); err == nil {
		t.Fatal("invalid escape")
	}
}
