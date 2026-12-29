package httputil

import (
	"net/url"
	"testing"
)

func TestQuery(t *testing.T) {
	s := BuildParams(map[string]any{"key": "a+b & c"})
	v, err := url.ParseQuery(s)
	if err != nil || v.Get("key") != "a+b & c" {
		t.Fatal(s, err)
	}
}
