// Copyright 2026 SGNL.ai, Inc.

package validation

import "testing"

func TestIsValidHostPort(t *testing.T) {
	for addr, want := range map[string]bool{
		"localhost":           true,
		"db.example.com:3306": true,
		"10.0.0.1:3306":       true,
		"[::1]:3306":          true,
		"":                    false,
		"a b":                 false,
		"h:0":                 false,
		"h:99999":             false,
		"h:abc":               false,
		"h/x?allowAllFiles=1": false,
		"h:3306)/x?a=b":       false,
		"h@tcp(rogue":         false,
	} {
		if got := IsValidHostPort(addr); got != want {
			t.Errorf("IsValidHostPort(%q) = %v, want %v", addr, got, want)
		}
	}
}
