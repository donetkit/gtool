// Copyright GoFrame Author(https://goframe.org). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf.

// Package gqueue provides concurrent bounded and unbounded FIFO queues.
package gqueue

import (
	"container/list"
	"sync"
)

// Queue delivers values on C. Callers should use Push and Close for writes.
type Queue struct {
	mu      sync.RWMutex
	once    sync.Once
	done    chan struct{}
	pending *list.List
	closed  bool
	C       chan interface{}
}

const defaultQueueSize = 10000

// New creates a queue. A positive limit enables backpressure.
func New(limit ...int) *Queue {
	q := &Queue{done: make(chan struct{})}
	if len(limit) > 0 && limit[0] > 0 {
		q.C = make(chan any, limit[0])
	} else {
		q.C = make(chan any, defaultQueueSize)
		q.pending = list.New()
	}
	return q
}

// Push panics if called after Close. Closing releases blocked producers.
func (q *Queue) Push(v any) {
	if q.pending != nil {
		q.mu.Lock()
		defer q.mu.Unlock()
		if q.closed {
			panic("push to closed queue")
		}
		if q.pending.Len() == 0 {
			select {
			case q.C <- v:
				return
			default:
			}
			q.pending.PushBack(v)
			go q.flush()
		} else {
			q.pending.PushBack(v)
		}
		return
	}
	q.mu.RLock()
	defer q.mu.RUnlock()
	select {
	case <-q.done:
		panic("push to closed queue")
	default:
	}
	select {
	case q.C <- v:
	case <-q.done:
	}
}

// flush is the sole sender while a backlog exists. Keep the front item in
// the list until sent so that new producers cannot bypass it.
func (q *Queue) flush() {
	q.mu.Lock()
	defer q.mu.Unlock()
	for front := q.pending.Front(); front != nil; front = q.pending.Front() {
		q.mu.Unlock()
		q.C <- front.Value
		q.mu.Lock()
		q.pending.Remove(front)
	}
	if q.closed {
		close(q.C)
	}
}

// Pop returns nil once the closed queue is drained.
func (q *Queue) Pop() any { return <-q.C }

// Close stops writes. Drain C to consume any remaining backlog.
func (q *Queue) Close() {
	q.once.Do(func() {
		close(q.done)
		q.mu.Lock()
		defer q.mu.Unlock()
		q.closed = true
		if q.pending == nil || q.pending.Len() == 0 {
			close(q.C)
		}
	})
}

// Len returns an approximate count of pending items.
func (q *Queue) Len() int {
	q.mu.RLock()
	defer q.mu.RUnlock()
	if q.pending == nil {
		return len(q.C)
	}
	return len(q.C) + q.pending.Len()
}

func (q *Queue) Size() int { return q.Len() }
