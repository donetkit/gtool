package gipv6

import (
	"testing"
)

func TestAddresses(t *testing.T) {
	for _, ip := range []string{"::", "::1", "2001:db8::1", "1:2:3:4:5:6:7::", "::1:2:3:4:5:6:7"} {
		if !Validate(ip) {
			t.Error(ip)
		}
	}
	if Validate("1::2::3") || Validate("127.0.0.1") {
		t.Error("invalid address accepted")
	}
}
