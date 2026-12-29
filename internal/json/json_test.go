package json

import (
	"fmt"
	"testing"
)

func TestPreserveNumbers(t *testing.T) {
	var v map[string]any
	err := UnmarshalUseNumber([]byte("{\"n\":9007199254740993}"), &v)
	if err != nil || fmt.Sprint(v["n"]) != "9007199254740993" {
		t.Fatal(v, err)
	}
}
