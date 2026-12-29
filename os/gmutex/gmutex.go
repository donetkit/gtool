// Copyright GoFrame Author(https://goframe.org). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf.

// Package gmutex implements graceful concurrent-safe mutex with more rich features.
package gmutex

import (
	"sync"
	"sync/atomic"
)

// Mutex tracks the lock state for IsLocked, IsWLocked and IsRLocked.
type Mutex struct {
	lock  sync.RWMutex
	state atomic.Int32 // -1 for writer, otherwise the reader count.
}

func New() *Mutex { return &Mutex{} }

func (m *Mutex) Lock() { m.lock.Lock(); m.state.Store(-1) }
func (m *Mutex) Unlock() {
	if m.state.CompareAndSwap(-1, 0) {
		m.lock.Unlock()
	}
}
func (m *Mutex) TryLock() bool {
	if !m.lock.TryLock() {
		return false
	}
	m.state.Store(-1)
	return true
}

func (m *Mutex) RLock() { m.lock.RLock(); m.state.Add(1) }
func (m *Mutex) RUnlock() {
	for n := m.state.Load(); n > 0; n = m.state.Load() {
		if m.state.CompareAndSwap(n, n-1) {
			m.lock.RUnlock()
			return
		}
	}
}
func (m *Mutex) TryRLock() bool {
	if !m.lock.TryRLock() {
		return false
	}
	m.state.Add(1)
	return true
}

// IsLocked checks whether the mutex is locked with writing or reading lock.
// Note that the result might be changed after it's called,
// so it cannot be the criterion for atomic operations.
func (m *Mutex) IsLocked() bool {
	return m.state.Load() != 0
}

// IsWLocked checks whether the mutex is locked by writing lock.
// Note that the result might be changed after it's called,
// so it cannot be the criterion for atomic operations.
func (m *Mutex) IsWLocked() bool {
	return m.state.Load() < 0
}

// IsRLocked checks whether the mutex is locked by reading lock.
// Note that the result might be changed after it's called,
// so it cannot be the criterion for atomic operations.
func (m *Mutex) IsRLocked() bool {
	return m.state.Load() > 0
}

// LockFunc locks the mutex for writing with given callback function `f`.
// If there's a write/reading lock the mutex, it will blocks until the lock is released.
//
// It releases the lock after `f` is executed.
func (m *Mutex) LockFunc(f func()) {
	m.Lock()
	defer m.Unlock()
	f()
}

// RLockFunc locks the mutex for reading with given callback function `f`.
// If there's a writing lock the mutex, it will blocks until the lock is released.
//
// It releases the lock after `f` is executed.
func (m *Mutex) RLockFunc(f func()) {
	m.RLock()
	defer m.RUnlock()
	f()
}

// TryLockFunc tries locking the mutex for writing with given callback function `f`.
// it returns true immediately if success, or if there's a write/reading lock on the mutex,
// it returns false immediately.
//
// It releases the lock after `f` is executed.
func (m *Mutex) TryLockFunc(f func()) (result bool) {
	if m.TryLock() {
		result = true
		defer m.Unlock()
		f()
	}
	return
}

// TryRLockFunc tries locking the mutex for reading with given callback function `f`.
// It returns true immediately if success, or if there's a writing lock on the mutex,
// it returns false immediately.
//
// It releases the lock after `f` is executed.
func (m *Mutex) TryRLockFunc(f func()) (result bool) {
	if m.TryRLock() {
		result = true
		defer m.RUnlock()
		f()
	}
	return
}
