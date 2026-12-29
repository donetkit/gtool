package glist

import (
	"testing"
)

func TestDeque(t *testing.T) {
	l := New(true)
	l.PushBack(2)
	l.PushFront(1)
	l.PushBack(3)
	if l.PopFront() != 1 || l.PopBack() != 3 || l.PopFront() != 2 || l.PopFront() != nil || l.Len() != 0 {
		t.Fatal("deque order")
	}
}
