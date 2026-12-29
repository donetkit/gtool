package gfile

import (
	"strings"

	"os"
	"path/filepath"
	"testing"
)

func TestContents(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")
	if err := PutContents(path, "a"); err != nil {
		t.Fatal(err)
	}
	if err := PutContentsAppend(path, "b"); err != nil {
		t.Fatal(err)
	}
	if got := GetContents(path); got != "ab" {
		t.Fatal(got)
	}
}

func TestCopyAliases(t *testing.T) {
	d := t.TempDir()
	path := filepath.Join(d, "source")
	if err := os.WriteFile(path, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(d, "alias")
	if err := os.Link(path, alias); err != nil {
		t.Skip(err)
	}
	if err := CopyFile(path, alias); err != nil || GetContents(path) != "keep" {
		t.Fatal("copy truncated source", err)
	}
}
func TestNestedCopy(t *testing.T) {
	d := t.TempDir()
	if err := CopyDir(d, filepath.Join(d, "child")); err == nil || Exists(filepath.Join(d, "child")) {
		t.Fatal("nested copy must fail before creating destination")
	}
}

func TestLineErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data")
	if err := PutContents(path, strings.Repeat("x", 100000)); err != nil {
		t.Fatal(err)
	}
	n := 0
	if err := ReadLines(path, func(s string) error { n += len(s); return nil }); err == nil && n != 100000 {
		t.Error("silent truncation")
	}
	if b := GetBytesByTwoOffsetsByPath(path, 5, 1); b != nil {
		t.Fatal(b)
	}
}
