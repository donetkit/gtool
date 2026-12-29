package gipv4

import (
	"testing"
)

func TestAddresses(t *testing.T) {
	if Long2ip(Ip2long("192.168.1.2")) != "192.168.1.2" || !IsIntranet("172.31.1.2") || IsIntranet("172.32.1.2") || IsIntranet("10.999.a.b") {
		t.Error("address classification")
	}
	if Ip2long("::1") != 0 {
		t.Error("IPv6 converted")
	}
}
func TestInvalidAddress(t *testing.T) {
	if host, port := ParseAddress("bad"); host != "" || port != 0 {
		t.Fatal(host, port)
	}
}
