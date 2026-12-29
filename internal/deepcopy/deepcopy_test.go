package deepcopy

import (
	"testing"
)

func TestIsolation(t *testing.T) {
	v := map[string][]int{"a": {1}}
	m := Copy(v).(map[string][]int)
	m["a"][0] = 2
	if v["a"][0] != 1 {
		t.Fatal(v)
	}
}
