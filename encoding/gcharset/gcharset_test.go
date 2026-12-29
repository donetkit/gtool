package gcharset

import (
	"testing"
)

func TestCharset(t *testing.T) {
	s := "\u4e2d\u6587"
	b, err := UTF8To("GBK", s)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ToUTF8("GBK", b)
	if err != nil || got != s || Supported("bogus-charset") {
		t.Fatal(got, err)
	}
}
