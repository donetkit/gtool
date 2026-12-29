package gqueue

import (
	"testing"
	"testing/synctest"
)

func TestClose(t *testing.T) {
	for _, limit := range []int{0, 2} {
		q := New(limit)
		q.Push(1)
		q.Push(2)
		q.Close()
		if q.Pop() != 1 || q.Pop() != 2 || q.Pop() != nil {
			t.Error("lost buffered messages", limit)
		}
		q.Close()
	}
}

func TestBlockedPush(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		q := New(1)
		q.Push(1)
		go q.Push(2)
		synctest.Wait()
		q.Close()
		if q.Pop() != 1 || q.Pop() != nil {
			t.Fatal("pending producer")
		}
	})
}
func TestBurst(t *testing.T) {
	q := New()
	const count = defaultQueueSize + 500
	for i := range count {
		q.Push(i)
	}
	q.Close()
	for i := range count {
		if v := q.Pop(); v != i {
			t.Fatal(i, v)
		}
	}
	if q.Pop() != nil || q.Len() != 0 {
		t.Fatal("not drained")
	}
}
