package gmap

import (
	"slices"
	"sync"
	"sync/atomic"
	"testing"
)

func TestSetOnce(t *testing.T) {
	m := NewStrAnyMap(true)
	var calls atomic.Int32
	var wg sync.WaitGroup
	for range 32 {
		wg.Go(func() {
			if m.GetOrSetFuncLock("key", func() any { calls.Add(1); return 2 }) != 2 {
				t.Error("wrong value")
			}
		})
	}
	wg.Wait()
	copy := m.MapCopy()
	delete(copy, "key")
	if calls.Load() != 1 || m.Get("key") != 2 {
		t.Fatal(calls.Load(), m)
	}
}

func TestInsertWinner(t *testing.T) {
	m := NewStrAnyMap(true)
	entered, release := make(chan struct{}), make(chan struct{})
	result := make(chan bool)
	go func() { result <- m.SetIfNotExistFunc("key", func() any { close(entered); <-release; return 1 }) }()
	<-entered
	won := m.SetIfNotExist("key", 2)
	close(release)
	if <-result || !won || m.Get("key") != 2 {
		t.Fatal("two successful insertions")
	}
}
func TestPopsNegative(t *testing.T) {
	m := NewIntIntMap(true)
	m.Set(1, 2)
	if len(m.Pops(-2)) != 0 || m.Size() != 1 || m.Pops(-1)[1] != 2 {
		t.Fatal(m)
	}
}

func TestListOrder(t *testing.T) {
	m := NewListMap(true)
	for _, k := range []int{3, 1, 4, 2} {
		m.Set(k, k)
	}
	clone := m.Clone(true)
	dst := NewListMap(true)
	dst.Merge(clone)
	if !slices.Equal(dst.Keys(), []any{3, 1, 4, 2}) {
		t.Fatal(dst.Keys())
	}
}
func TestReciprocalMerge(t *testing.T) {
	a, b := NewStrIntMap(true), NewStrIntMap(true)
	a.Set("a", 1)
	b.Set("b", 2)
	var wg sync.WaitGroup
	wg.Go(func() {
		for range 100 {
			a.Merge(b)
		}
	})
	wg.Go(func() {
		for range 100 {
			b.Merge(a)
		}
	})
	wg.Wait()
	if a.Size() != 2 || b.Size() != 2 {
		t.Fatal(a, b)
	}
}

type testMap[K, V comparable] interface {
	Set(K, V)
	Sets(map[K]V)
	Search(K) (V, bool)
	Get(K) V
	Contains(K) bool
	SetIfNotExist(K, V) bool
	SetIfNotExistFunc(K, func() V) bool
	SetIfNotExistFuncLock(K, func() V) bool
	GetOrSet(K, V) V
	GetOrSetFunc(K, func() V) V
	GetOrSetFuncLock(K, func() V) V
	Keys() []K
	Values() []V
	Size() int
	Clear()
	IsEmpty() bool
	Pops(int) map[K]V
	Remove(K) V
}

func checkMap[K, V comparable](t *testing.T, m testMap[K, V], a, b K, x, y V) {
	t.Helper()
	if !m.IsEmpty() || !m.SetIfNotExist(a, x) || m.SetIfNotExist(a, y) || m.Get(a) != x {
		t.Fatalf("%T insert", m)
	}
	never := func() V { t.Fatalf("%T unexpected callback", m); return x }
	if m.SetIfNotExistFuncLock(a, never) || m.SetIfNotExistFunc(a, never) || m.GetOrSetFuncLock(a, never) != x || m.GetOrSetFunc(a, never) != x {
		t.Fatalf("%T existing key", m)
	}
	if !m.SetIfNotExistFuncLock(b, func() V { return y }) || m.GetOrSet(b, x) != y || m.Size() != 2 {
		t.Fatalf("%T second insertion", m)
	}
	if got, ok := m.Search(b); !ok || got != y || len(m.Keys()) != 2 || len(m.Values()) != 2 {
		t.Fatalf("%T lookup", m)
	}
	if m.Remove(b) != y || m.Contains(b) || !m.SetIfNotExistFunc(b, func() V { return x }) {
		t.Fatalf("%T removal", m)
	}
	m.Set(b, y)
	m.Sets(map[K]V{a: y})
	if m.Get(a) != y || m.Get(b) != y {
		t.Fatalf("%T replacement", m)
	}
	if len(m.Pops(-2)) != 0 || len(m.Pops(1)) != 1 || len(m.Pops(-1)) != 1 || !m.IsEmpty() {
		t.Fatalf("%T pops", m)
	}
	if m.GetOrSetFuncLock(a, func() V { return x }) != x || m.GetOrSetFunc(b, func() V { return y }) != y {
		t.Fatalf("%T populate", m)
	}
	m.Clear()
	if !m.IsEmpty() {
		t.Fatalf("%T clear", m)
	}
}
func TestMapVariants(t *testing.T) {
	for _, safe := range []bool{false, true} {
		checkMap[int, int](t, NewIntIntMap(safe), 1, 2, 10, 20)
		checkMap[int, string](t, NewIntStrMap(safe), 1, 2, "x", "y")
		checkMap[string, int](t, NewStrIntMap(safe), "a", "b", 10, 20)
		checkMap[string, string](t, NewStrStrMap(safe), "a", "b", "x", "y")
		checkMap[int, any](t, NewIntAnyMap(safe), 1, 2, "x", 20)
		checkMap[string, any](t, NewStrAnyMap(safe), "a", "b", 10, "y")
		checkMap[any, any](t, NewAnyAnyMap(safe), 1, "b", 10, "y")
		checkMap[any, any](t, NewListMap(safe), 1, "b", 10, "y")
	}
}
