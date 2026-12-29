package gconv

import (
	"github.com/donetkit/gtool/encoding/gbinary"
	"reflect"

	"testing"
)

func TestScanFields(t *testing.T) {
	var dst struct {
		ID   int `json:"id"`
		Name string
	}
	if err := Scan(map[string]any{"id": "42", "Name": "item"}, &dst); err != nil || dst.ID != 42 || dst.Name != "item" {
		t.Fatal(dst, err)
	}
	if Bytes(map[string]any{"f": func() {}}) != nil {
		t.Fatal("unexpected encoding")
	}
}

func TestInvalidScan(t *testing.T) {
	for _, target := range []any{nil, (*int)(nil), reflect.Value{}, 42} {
		if err := Scan(1, target); err == nil {
			t.Error("invalid destination", target)
		}
	}
}
func TestNumericConversions(t *testing.T) {
	if Int64(gbinary.EncodeInt64(42)) != 42 || Float64(gbinary.EncodeFloat64(42)) != 42 || String([]byte("42")) != "42" {
		t.Fatal("binary conversions")
	}
	for _, v := range []any{42, "42", uint(42), int64(42), float64(42), float32(42), int32(42), uint16(42), uint64(42)} {
		if Int(v) != 42 || Uint(v) != 42 || Int64(v) != 42 || Uint64(v) != 42 || Float64(v) != 42 || String(v) != "42" {
			t.Errorf("%T: %v", v, v)
		}
	}
}
