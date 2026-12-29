package gmeta

import (
	"testing"
)

func TestEmbedded(t *testing.T) {
	type record struct {
		Meta `label:"data"`
	}
	if Get(record{}, "label").String() != "data" || Get(record{}, "missing") != nil {
		t.Fatal(Data(record{}))
	}
}
