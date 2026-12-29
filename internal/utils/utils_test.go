package utils

import (
	"io"
	"testing"
	"testing/iotest"
)

func TestReader(t *testing.T) {
	r := NewReadCloser([]byte("data"), true)
	for range 2 {
		b, err := io.ReadAll(r)
		if err != nil || string(b) != "data" {
			t.Fatal(b, err)
		}
	}
	bad := &failedReader{Reader: iotest.ErrReader(io.ErrUnexpectedEOF)}
	if _, err := NewReadCloserWithReadCloser(bad, false); err == nil || !bad.closed {
		t.Fatal("read failure must close source")
	}
}

type failedReader struct {
	io.Reader
	closed bool
}

func (r *failedReader) Close() error { r.closed = true; return nil }
