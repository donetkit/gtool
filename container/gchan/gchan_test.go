package gchan

import (
	"context"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

func TestBatchProcessor(t *testing.T) {
	for _, size := range []int{-1, 0, 2} {
		in := make(chan int, 3)
		in <- 1
		in <- 2
		in <- 3
		close(in)
		out := BatchProcessor(in, size)
		want := [][]int{{1}, {2}, {3}}
		if size == 2 {
			want = [][]int{{1, 2}, {3}}
		}
		for _, batch := range want {
			if got := <-out; !slices.Equal(got, batch) {
				t.Fatalf("got %v, want %v", got, batch)
			}
		}
		if _, ok := <-out; ok {
			t.Fatal("unexpected batch")
		}
	}
}
func TestBatchProcessorWithTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		in := make(chan int)
		out := BatchProcessorWithTimeout(in, 2, time.Second)
		in <- 1
		in <- 2
		if got := <-out; !slices.Equal(got, []int{1, 2}) {
			t.Fatal(got)
		}
		start := time.Now()
		in <- 3
		if got := <-out; !slices.Equal(got, []int{3}) || time.Since(start) != time.Second {
			t.Fatal(got, time.Since(start))
		}
		in <- 4
		close(in)
		if got := <-out; !slices.Equal(got, []int{4}) {
			t.Fatal(got)
		}
		if _, ok := <-out; ok {
			t.Fatal("unexpected batch")
		}
	})
}
func TestUnboundedChan(t *testing.T) {
	ch := NewUnboundedChanSize[int](t.Context(), 0, 0, 2)
	for i := range 100 {
		ch.In <- i
	}
	close(ch.In)
	for i := range 100 {
		if v, ok := <-ch.Out; !ok || v != i {
			t.Fatalf("got %d, want %d", v, i)
		}
	}
	if _, ok := <-ch.Out; ok || ch.Len() != 0 {
		t.Fatal("not drained")
	}
}
func TestCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	ch := NewUnboundedChanSize[int](ctx, 0, 0, 2)
	ch.In <- 1
	ch.In <- 2
	cancel()
	for range ch.Out {
	}
	if ch.BufLen() != 0 {
		t.Fatal(ch.BufLen())
	}
}
func TestRingRelease(t *testing.T) {
	r := NewRingBuffer[*int](2)
	r.Write(new(int))
	r.Pop()
	if r.buf[0] != nil {
		t.Fatal("consumed pointer retained")
	}
}
