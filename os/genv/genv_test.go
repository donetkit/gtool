package genv

import (
	"testing"
)

func TestVariables(t *testing.T) {
	t.Setenv("GTOOL_TEST_KEY", "x=y")
	if Get("GTOOL_TEST_KEY").String() != "x=y" {
		t.Fatal("env")
	}
	m := MapFromEnv([]string{"a=1=2", "bad", "b="})
	if len(m) != 2 || m["a"] != "1=2" {
		t.Fatal(m)
	}
}
