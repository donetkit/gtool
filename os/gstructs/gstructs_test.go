package gstructs

import (
	"testing"
)

func TestTags(t *testing.T) {
	m := ParseTag("json:\"id,omitempty\" label:\"two words\"")
	if m["json"] != "id,omitempty" || m["label"] != "two words" {
		t.Fatal(m)
	}
}
