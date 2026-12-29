package gmutex

import (
	"sync"
	"testing"
)

func TestContention(t *testing.T) {
	m := New()
	m.RLock()
	if m.TryLock() || !m.IsRLocked() {
		t.Fatal("reader")
	}
	m.RUnlock()
	var wg sync.WaitGroup
	v := 0
	for range 12 {
		wg.Go(func() {
			for range 100 {
				m.Lock()
				v++
				m.Unlock()
				m.RLock()
				_ = v
				m.RUnlock()
			}
		})
	}
	wg.Wait()
	if v != 1200 || m.IsLocked() {
		t.Fatal(v)
	}
}
