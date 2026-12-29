// Copyright GoFrame Author(https://goframe.org). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf.

// Package gipv6 provides useful API for IPv6 address handling.
package gipv6

import "net/netip"

// Validate checks whether given `ip` a valid IPv6 address.
func Validate(ip string) bool {
	addr, err := netip.ParseAddr(ip)
	return err == nil && addr.Is6() && addr.Zone() == ""
}
