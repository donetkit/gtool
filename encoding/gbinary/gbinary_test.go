package gbinary

import (
	"bytes"
	"math"
	"testing"
)

func TestEndian(t *testing.T) {
	for _, n := range []int64{0, -1, 1, math.MinInt64, math.MaxInt64} {
		if BeDecodeToInt64(BeEncodeInt64(n)) != n || LeDecodeToInt64(LeEncodeInt64(n)) != n {
			t.Fatal(n)
		}
	}
	if !bytes.Equal(BeEncodeUint16(0x1234), []byte{0x12, 0x34}) {
		t.Fatal("byte order")
	}
}
