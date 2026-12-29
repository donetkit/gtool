package gtime

import (
	"testing"
	"time"
)

func TestLeapDay(t *testing.T) {
	d := NewFromStr("2024-02-29 23:59:59")
	if d == nil || d.Add(time.Second).Format("Y-m-d H:i:s") != "2024-03-01 00:00:00" {
		t.Fatal(d)
	}
}
