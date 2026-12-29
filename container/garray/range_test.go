package garray

import (
	"math"
	"slices"
	"strings"
	"sync"
	"testing"
)

func TestRangeSteps(t *testing.T) {
	for _, tc := range []struct {
		start, end, step int
		want             []int
	}{
		{1, 5, 2, []int{1, 3, 5}}, {5, 0, -2, []int{5, 3, 1}}, {1, 0, 2, nil}, {math.MaxInt, math.MaxInt, 2, []int{math.MaxInt}}, {0, math.MinInt, math.MinInt, []int{0, math.MinInt}},
	} {
		if got := NewIntArrayRange(tc.start, tc.end, tc.step).Slice(); !slices.Equal(got, tc.want) {
			t.Fatalf("got %v, want %v", got, tc.want)
		}
	}
	if got := NewSortedIntArrayRange(5, 1, -2).Slice(); !slices.Equal(got, []int{1, 3, 5}) {
		t.Fatal(got)
	}
	if got := NewArrayRange(1, 5, 2).Slice(); !slices.Equal(got, []any{1, 3, 5}) {
		t.Fatal(got)
	}
}
func TestPopIsolation(t *testing.T) {
	a := NewIntArrayFrom([]int{1, 2, 3, 4}, true)
	if got := a.Range(-3, -1); got != nil {
		t.Fatal(got)
	}
	left := a.PopLefts(1)
	left = append(left, 9)
	right := a.PopRights(1)
	a.Append(5)
	all := a.PopLefts(3)
	a.Append(6)
	if !slices.Equal(left, []int{1, 9}) || !slices.Equal(right, []int{4}) || !slices.Equal(all, []int{2, 3, 5}) {
		t.Fatal(left, right, all)
	}
}

func TestSortedVariants(t *testing.T) {
	s := NewSortedStrArrayComparator(func(a, b string) int { return strings.Compare(b, a) }, true)
	s.SetUnique(true).Add("a", "b", "b")
	c := s.Clone().Add("a")
	if !slices.Equal(c.Slice(), []string{"b", "a"}) || !c.RemoveValue("a") || s.Len() != 2 {
		t.Fatal(c, s)
	}
	a := NewSortedArray(func(a, b any) int { return a.(int) - b.(int) }, true)
	a.SetUnique(true).Add(3, 1, 3, 2)
	if !a.RemoveValue(2) || !slices.Equal(a.Clone().Add(1).Slice(), []any{1, 3}) {
		t.Fatal(a)
	}
}
func TestConcurrentSorted(t *testing.T) {
	a := NewSortedIntArray(true)
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			for j := range 50 {
				a.SetUnique(j%2 == 0)
				a.Add(i)
				a.RemoveValue(i)
				a.Clone()
			}
		})
	}
	wg.Wait()
	if a.Len() != 0 {
		t.Fatal(a)
	}
}

func TestSortedOptions(t *testing.T) {
	a := NewSortedIntArrayComparator(func(x, y int) int { return y - x }, true)
	a.SetUnique(true).Add(2, 1, 3, 2)
	for _, v := range []*SortedIntArray{a.Clone(), a.DeepCopy().(*SortedIntArray)} {
		v.Add(3)
		if !slices.Equal(v.Slice(), []int{3, 2, 1}) {
			t.Error(v.Slice())
		}
	}
	if err := a.UnmarshalJSON([]byte("[2,4,3,2]")); err != nil || !slices.Equal(a.Slice(), []int{4, 3, 2}) {
		t.Error(a.Slice(), err)
	}
	a.Walk(func(int) int { return 1 })
	if a.Len() != 1 {
		t.Error(a.Slice())
	}
}
func TestSliceBounds(t *testing.T) {
	a := NewIntArrayFrom([]int{1, 2, 3}, true)
	chunks := a.Chunk(2)
	chunks[0][0] = 9
	if a.At(0) != 1 {
		t.Error("shared chunk")
	}
	if got := a.SubSlice(1, math.MaxInt); !slices.Equal(got, []int{2, 3}) {
		t.Fatal(got)
	}
}
func TestArrayMutations(t *testing.T) {
	a := NewStrArray(true)
	a.Append("a", "b", "b")
	a.Unique()
	a.PushLeft("0")
	if !a.RemoveValue("a") || a.RemoveValue("missing") || a.Join(",") != "0,b" {
		t.Fatal(a)
	}
	b := NewArray(true)
	b.Append(1, 2, 3)
	if !b.RemoveValue(2) || b.Contains(2) || b.Len() != 2 {
		t.Fatal(b)
	}
}
