package gcode

import (
	"testing"
)

func TestCode(t *testing.T) {
	c := New(123, "message", "detail")
	if c.Code() != 123 || c.Message() != "message" || c.Detail() != "detail" {
		t.Fatal(c)
	}
}
