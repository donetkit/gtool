package gyaml

import (
	"reflect"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	b, err := Encode(map[string]any{"key": "value"})
	if err != nil {
		t.Fatal(err)
	}
	v, err := Decode(b)
	if err != nil || !reflect.DeepEqual(v, map[string]any{"key": "value"}) {
		t.Fatal(v, err)
	}
}
