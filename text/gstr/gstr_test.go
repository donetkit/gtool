package gstr

import (
	"testing"
)

func TestUnicode(t *testing.T) {
	s := "A\u4e2d\U0001f680"
	if LenRune(s) != 3 || Reverse(Reverse(s)) != s || SubStrRune(s, 1, 1) != "\u4e2d" {
		t.Fatal(s)
	}
}

func TestMask(t *testing.T) {
	if HideStr("ab@host", 110, "*") != "**@host" || HideStr("ab", -10, "*") != "ab" || HideStr("abcdef", 50, "*") != "ab***f" {
		t.Fatal("mask bounds")
	}
}
func TestDistance(t *testing.T) {
	if Levenshtein("kitten", "sitting", 1, 1, 1) != 3 || Levenshtein("", "ab", 2, 1, 1) != 4 {
		t.Fatal("distance")
	}
}
