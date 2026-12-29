package gjson

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadFiles(t *testing.T) {
	dir := t.TempDir()
	for ext, data := range map[string]string{"JSON": "\ufeff{\"key\":\"value\"}", "yaml": "key: value", "toml": "key = \"value\"", "properties": "key=value", "xml": "<root><key>value</key></root>"} {
		t.Run(ext, func(t *testing.T) {
			path := filepath.Join(dir, "config."+ext)
			if err := os.WriteFile(path, []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
			j, err := Load(path, true)
			if err != nil {
				t.Fatal(err)
			}
			key := "key"
			if ext == "xml" {
				key = "root.key"
			}
			if got := j.Get(key).String(); got != "value" {
				t.Fatalf("got %q from %v", got, j)
			}
		})
	}
	if _, err := Load(dir); err == nil {
		t.Fatal("expected read error")
	}
}
func TestBOM(t *testing.T) {
	for _, data := range []string{"\xef", "\xef\xbb"} {
		if _, err := LoadContentType("json", data); err == nil {
			t.Fatal("expected malformed input error")
		}
	}
	j, err := LoadContent("\ufeff{\"a\":42}")
	if err != nil || j.Get("a").Int() != 42 {
		t.Fatal(j, err)
	}
}
