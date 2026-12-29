package gproperties

import (
	"testing"
)

func TestProperties(t *testing.T) {
	m, err := Decode([]byte("key=value\n"))
	if err != nil || m["key"] != "value" {
		t.Fatal(m, err)
	}
}
