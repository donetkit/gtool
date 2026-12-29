package command

import (
	"testing"
)

func TestArguments(t *testing.T) {
	args, opts := ParseUsingDefaultAlgorithm("app", "--mode=test")
	if len(args) != 1 || opts["mode"] != "test" {
		t.Fatal(args, opts)
	}
	if GetArg(-1, "fallback") != "fallback" {
		t.Fatal("negative index")
	}
}
