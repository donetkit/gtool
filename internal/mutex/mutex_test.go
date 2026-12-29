package mutex

import (
	"testing"
)

func TestSwitch(t *testing.T) {
	if New().IsSafe() {
		t.Fatal("default lock enabled")
	}
	m := New(true)
	if !m.IsSafe() {
		t.Fatal("lock disabled")
	}
	m.Lock()
	if m.TryLock() {
		t.Fatal("second lock succeeded")
	}
	m.Unlock()
}
