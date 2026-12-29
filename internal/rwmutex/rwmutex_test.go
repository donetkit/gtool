package rwmutex

import (
	"testing"
)

func TestSharedLock(t *testing.T) {
	m := Create(true)
	other := m
	m.Lock()
	if other.TryRLock() {
		t.Fatal("copy did not share lock")
	}
	m.Unlock()
	if !other.TryRLock() {
		t.Fatal("still locked")
	}
	other.RUnlock()
}
