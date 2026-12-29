package gtimer

import (
	"context"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		opts := DefaultOptions()
		opts.Interval = time.Millisecond
		timer := New(opts)
		defer timer.Close()
		var calls atomic.Int32
		timer.AddOnce(t.Context(), 2*time.Millisecond, func(context.Context) { calls.Add(1) })
		time.Sleep(15 * time.Millisecond)
		synctest.Wait()
		if calls.Load() != 1 {
			t.Fatal(calls.Load())
		}
	})
}
