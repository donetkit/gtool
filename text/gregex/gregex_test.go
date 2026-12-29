package gregex

import (
	"testing"
)

func TestPattern(t *testing.T) {
	got, err := MatchString("([0-9]+)", "a42b")
	if err != nil || len(got) != 2 || got[1] != "42" {
		t.Fatal(got, err)
	}
	if _, err := MatchString("[", ""); err == nil {
		t.Fatal("invalid regex")
	}
}
