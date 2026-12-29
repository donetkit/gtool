package gini

import (
	"bytes"
	"testing"
)

func TestSection(t *testing.T) {
	m, err := Decode([]byte("[config]\nname=value\n"))
	if err != nil || m["config"] == nil {
		t.Fatal(m, err)
	}
	b, err := Encode(m)
	if err != nil || !bytes.Contains(b, []byte("value")) {
		t.Fatal(string(b), err)
	}
}
