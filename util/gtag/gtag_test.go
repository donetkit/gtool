package gtag

import (
	"testing"
)

func TestReplace(t *testing.T) {
	SetOver("test", "value")
	if got := Parse("{test}-{unknown}"); got != "value-{unknown}" {
		t.Fatal(got)
	}
}
