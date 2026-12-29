package gmlock

import (
	"testing"
)

func TestKeys(t *testing.T) {
	l := New()
	l.Lock("a")
	if l.TryRLock("a") || !l.TryLock("b") {
		t.Fatal("key isolation")
	}
	l.Unlock("a")
	l.Unlock("b")
	if !l.TryRLock("a") {
		t.Fatal("lock retained")
	}
	l.RUnlock("a")
}
