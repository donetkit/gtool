package gtree

import (
	"strings"
	"testing"
)

func TestOrderedMutations(t *testing.T) {
	cmp := func(a, b any) int { return a.(int) - b.(int) }
	for _, tree := range []interface {
		Set(any, any)
		Remove(any) any
		Keys() []any
		Size() int
	}{NewAVLTree(cmp, true), NewRedBlackTree(cmp, true), NewBTree(4, cmp, true)} {
		for i := range 101 {
			k := i * 37 % 101
			tree.Set(k, 0)
			tree.Set(k, k+1)
		}
		for i := 0; i < 101; i += 2 {
			if got := tree.Remove(i); got != i+1 {
				t.Fatalf("%T removed %v at %d", tree, got, i)
			}
		}
		keys := tree.Keys()
		if len(keys) != 50 || tree.Size() != 50 {
			t.Fatalf("%T: %v", tree, keys)
		}
		for i, k := range keys {
			if k != 2*i+1 {
				t.Fatalf("%T: %v", tree, keys)
			}
		}
	}
}

func TestEmptyAndFlip(t *testing.T) {
	cmp := func(a, b any) int { return a.(int) - b.(int) }
	a, r := NewAVLTree(cmp, true), NewRedBlackTree(cmp, true)
	if a.Left() != nil || a.Right() != nil || r.Left() != nil || r.Right() != nil {
		t.Fatal("empty tree")
	}
	for _, tree := range []interface {
		Set(any, any)
		Get(any) any
		Flip(...func(any, any) int)
	}{a, r} {
		tree.Set(1, "b")
		tree.Set(2, "a")
		tree.Flip(func(a, b any) int { return strings.Compare(a.(string), b.(string)) })
		if tree.Get("a") != 2 {
			t.Fatal("wrong comparator after flip")
		}
	}
}

func TestTreeInsertions(t *testing.T) {
	cmp := func(x, y any) int { return x.(int) - y.(int) }
	for _, tree := range []interface {
		SetIfNotExist(any, any) bool
		SetIfNotExistFunc(any, func() any) bool
		SetIfNotExistFuncLock(any, func() any) bool
		GetOrSet(any, any) any
		GetOrSetFuncLock(any, func() any) any
		Size() int
		Clear()
	}{NewBTree(3, cmp, true), NewRedBlackTree(cmp, true), NewAVLTree(cmp, true)} {
		if !tree.SetIfNotExist(1, "x") || tree.SetIfNotExist(1, "y") || tree.GetOrSet(1, "z") != "x" {
			t.Fatalf("%T existing", tree)
		}
		if !tree.SetIfNotExistFunc(2, func() any { return 20 }) || !tree.SetIfNotExistFuncLock(3, func() any { return 30 }) || tree.GetOrSetFuncLock(4, func() any { return 40 }) != 40 || tree.Size() != 4 {
			t.Fatalf("%T callback", tree)
		}
		tree.Clear()
		if tree.Size() != 0 {
			t.Fatalf("%T clear", tree)
		}
	}
}
