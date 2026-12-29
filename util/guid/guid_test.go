package guid

import (
	"testing"
)

func TestDistinct(t *testing.T) {
	seen := map[string]bool{}
	for range 1000 {
		s := S()
		if s == "" || seen[s] {
			t.Fatal(s)
		}
		seen[s] = true
	}
}
