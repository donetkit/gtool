package gxml

import (
	"testing"
)

func TestXML(t *testing.T) {
	if _, err := ToJson([]byte("<root>")); err == nil {
		t.Fatal("invalid xml")
	}
	m, err := Decode([]byte("<root>text</root>"))
	if err != nil || m["root"] != "text" {
		t.Fatal(m, err)
	}
}
