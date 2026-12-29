// Copyright GoFrame Author(https://goframe.org). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf.

// Package gpool provides object-reusable concurrent-safe pool.
package gpool

import (
	"context"
	"sync"
	"time"

	"github.com/donetkit/gtool/container/glist"
	"github.com/donetkit/gtool/container/gtype"
	"github.com/donetkit/gtool/errors/gcode"
	"github.com/donetkit/gtool/errors/gerror"
	"github.com/donetkit/gtool/os/gtime"
	"github.com/donetkit/gtool/os/gtimer"
)

// Pool is an Object-Reusable Pool.
type Pool struct {
	mu      sync.Mutex
	cleaner *gtimer.Entry
	list    *glist.List                 // Available/idle items list.
	closed  *gtype.Bool                 // Whether the pool is closed.
	TTL     time.Duration               // Time To Live for pool items.
	NewFunc func() (interface{}, error) // Callback function to create pool item.
	// ExpireFunc is the for expired items destruction.
	// This function needs to be defined when the pool items
	// need to perform additional destruction operations.
	// Eg: net.Conn, os.File, etc.
	ExpireFunc func(interface{})
}

// Pool item.
type poolItem struct {
	value    interface{} // Item value.
	expireAt int64       // Expire timestamp in milliseconds.
}

// NewFunc Creation function for object.
type NewFunc func() (interface{}, error)

// ExpireFunc Destruction function for object.
type ExpireFunc func(interface{})

// New creates and returns a new object pool.
// To ensure execution efficiency, the expiration time cannot be modified once it is set.
//
// Note the expiration logic:
// ttl = 0 : not expired;
// ttl < 0 : immediate expired after use;
// ttl > 0 : timeout expired;
func New(ttl time.Duration, newFunc NewFunc, expireFunc ...ExpireFunc) *Pool {
	r := &Pool{
		list:    glist.New(true),
		closed:  gtype.NewBool(),
		TTL:     ttl,
		NewFunc: newFunc,
	}
	if len(expireFunc) > 0 {
		r.ExpireFunc = expireFunc[0]
	}
	r.cleaner = gtimer.AddSingleton(context.Background(), time.Second, r.checkExpireItems)
	return r
}

// Put puts an item to pool.
func (p *Pool) Put(value interface{}) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed.Val() {
		return gerror.NewCode(gcode.CodeInvalidOperation, "pool is closed")
	}
	item := &poolItem{
		value: value,
	}
	if p.TTL == 0 {
		item.expireAt = 0
	} else {
		// As for Golang version < 1.13, there's no method Milliseconds for time.Duration.
		// So we need calculate the milliseconds using its nanoseconds value.
		item.expireAt = gtime.TimestampMilli() + p.TTL.Nanoseconds()/1000000
	}
	p.list.PushBack(item)
	return nil
}

func (p *Pool) pop() any {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.list.PopFront()
}

// Clear clears pool, which means it will remove all items from pool.
func (p *Pool) Clear() {
	if p.ExpireFunc != nil {
		for {
			if r := p.pop(); r != nil {
				p.ExpireFunc(r.(*poolItem).value)
			} else {
				break
			}
		}
	} else {
		p.mu.Lock()
		p.list.RemoveAll()
		p.mu.Unlock()
	}

}

// Get picks and returns an item from pool. If the pool is empty and NewFunc is defined,
// it creates and returns one from NewFunc.
func (p *Pool) Get() (interface{}, error) {
	for !p.closed.Val() {
		if r := p.pop(); r != nil {
			f := r.(*poolItem)
			if f.expireAt == 0 || f.expireAt > gtime.TimestampMilli() {
				return f.value, nil
			} else if p.ExpireFunc != nil {
				// TODO: move expire function calling asynchronously out from `Get` operation.
				p.ExpireFunc(f.value)
			}
		} else {
			break
		}
	}
	if p.closed.Val() {
		return nil, gerror.NewCode(gcode.CodeInvalidOperation, "pool is closed")
	}
	if p.NewFunc != nil {
		return p.NewFunc()
	}
	return nil, gerror.NewCode(gcode.CodeInvalidOperation, "pool is empty")
}

// Size returns the count of available items of pool.
func (p *Pool) Size() int {
	return p.list.Len()
}

// Close closes the pool. If `p` has ExpireFunc,
// then it automatically closes all items using this function before it's closed.
// Commonly you do not need to call this function manually.
func (p *Pool) Close() {
	p.mu.Lock()
	if p.closed.Val() {
		p.mu.Unlock()
		return
	}
	p.closed.Set(true)
	p.cleaner.Close()
	p.mu.Unlock()
	p.Clear()
}

// checkExpireItems removes expired items without running user callbacks under the lock.
func (p *Pool) checkExpireItems(ctx context.Context) {
	if p.TTL == 0 {
		return
	}
	for {
		p.mu.Lock()
		if p.closed.Val() {
			p.mu.Unlock()
			return
		}
		item, _ := p.list.FrontValue().(*poolItem)
		if item == nil || item.expireAt == 0 || item.expireAt > gtime.TimestampMilli() {
			p.mu.Unlock()
			return
		}
		p.list.PopFront()
		p.mu.Unlock()
		if p.ExpireFunc != nil {
			p.ExpireFunc(item.value)
		}
	}
}
