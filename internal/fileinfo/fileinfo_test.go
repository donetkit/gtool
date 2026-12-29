package fileinfo

import (
	"os"
	"testing"
	"time"
)

func TestDirectory(t *testing.T) {
	now := time.Now()
	i := New("folder", 42, os.ModeDir|0755, now)
	if !i.IsDir() || i.Size() != 42 || i.Name() != "folder" || !i.ModTime().Equal(now) {
		t.Fatal(i)
	}
}
