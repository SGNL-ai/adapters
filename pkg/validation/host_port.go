// Copyright 2026 SGNL.ai, Inc.

// ABOUTME: Provides strict host[:port] validation for datasource addresses.
// ABOUTME: Used to stop address values from injecting driver DSN or connection-string syntax.

package validation

import (
	"net"
	"regexp"
	"strconv"
	"strings"
)

// validHostname matches a DNS name or IPv4 address, or a bracketed IPv6 literal.
var validHostname = regexp.MustCompile(
	`^([a-zA-Z0-9]([a-zA-Z0-9._-]{0,253}[a-zA-Z0-9])?|\[[0-9a-fA-F:.]+\])$`)

// IsValidHostPort reports whether address is a plain hostname, IPv4 address or
// bracketed IPv6 literal, with an optional port in the range 1-65535.
// Any other character (e.g. '/', '?', '@', '(', ')', whitespace) is rejected.
func IsValidHostPort(address string) bool {
	host := address

	if h, port, err := net.SplitHostPort(address); err == nil {
		p, err := strconv.Atoi(port)
		if err != nil || p < 1 || p > 65535 {
			return false
		}

		host = h
		if strings.HasPrefix(address, "[") {
			host = "[" + h + "]"
		}
	}

	return len(host) <= 255 && validHostname.MatchString(host)
}
