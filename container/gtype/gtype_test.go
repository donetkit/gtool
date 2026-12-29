package gtype

import (
	"sync"
	"testing"
)

func TestAtomicAdd(t *testing.T) {
	v := NewInt()
	var wg sync.WaitGroup
	for range 12 {
		wg.Go(func() {
			for range 100 {
				v.Add(1)
			}
		})
	}
	wg.Wait()
	if !v.Cas(1200, 5) || v.Val() != 5 {
		t.Fatal(v.Val())
	}
}
