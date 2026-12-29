package gmd5

import (
	"path/filepath"
	"testing"
)

func TestDigest(t *testing.T) {
	got, err := EncryptString("abc")
	if err != nil || got != "900150983cd24fb0d6963f7d28e17f72" {
		t.Fatal(got, err)
	}
	if _, err = EncryptFile(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("missing file")
	}
}
