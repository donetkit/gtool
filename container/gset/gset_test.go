package gset

import (
	"testing"
)

func TestUnion(t *testing.T) {
	a := NewIntSetFrom([]int{1, 1, 2}, true)
	b := NewIntSetFrom([]int{2, 3}, true)
	if a.Union(b).Size() != 3 || a.Intersect(b).Size() != 1 || a.Diff(b).Contains(2) || a.Size() != 2 {
		t.Fatal(a, b)
	}
}

func TestMultipleSets(t *testing.T) {
	a := NewIntSetFrom([]int{1, 2, 3}, true)
	b := NewIntSetFrom([]int{1, 2}, true)
	c := NewIntSetFrom([]int{2, 4}, true)
	if !a.Union().Equal(a) || a.Diff(b, c).Size() != 1 || !a.Diff(b, c).Contains(3) || a.Intersect(b, c).Size() != 1 || !a.Intersect(b, c).Contains(2) {
		t.Error("multi-set algebra")
	}
}

func TestStringAndAnySets(t *testing.T) {
	a, b, c := NewStrSet(true), NewStrSet(true), NewStrSet(true)
	a.Add("x", "y", "z")
	b.Add("y", "z")
	c.Add("z", "a")
	if a.Diff(b, c).Join(",") != "x" || a.Intersect(b, c).Join(",") != "z" || a.Union(b, c).Size() != 4 || a.Size() != 3 {
		t.Fatal(a, b, c)
	}
	x, y, z := New(true), New(true), New(true)
	x.Add(1, "two", 3)
	y.Add(1, "two")
	z.Add("two", 4)
	if !x.Diff(y, z).Equal(NewFrom([]any{3})) || !x.Intersect(y, z).Equal(NewFrom([]any{"two"})) || x.Union(y, z).Size() != 4 {
		t.Fatal(x, y, z)
	}
	if x.Merge(y, z).Size() != 4 || x.AddIfNotExist(1) || len(x.Pops(-1)) != 4 || x.Size() != 0 {
		t.Fatal(x)
	}
}
