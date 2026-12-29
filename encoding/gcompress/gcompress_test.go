package gcompress

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestCompression(t *testing.T) {
	for _, s := range []string{"x", "hello world", "this input exceeds the zlib threshold"} {
		z, err := Zlib([]byte(s))
		if err != nil {
			t.Fatal(err)
		}
		b, err := UnZlib(z)
		if err != nil || string(b) != s {
			t.Fatal(b, err)
		}
		z, err = Gzip([]byte(s))
		if err != nil {
			t.Fatal(err)
		}
		b, err = UnGzip(z)
		if err != nil || string(b) != s {
			t.Fatal(b, err)
		}
	}
	path := filepath.Join(t.TempDir(), "source")
	if err := os.WriteFile(path, []byte("data"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := ZipPathWriter(path, failedWriter{}); err == nil {
		t.Fatal("lost zip finalization error")
	}
}

type failedWriter struct{}

func (failedWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
