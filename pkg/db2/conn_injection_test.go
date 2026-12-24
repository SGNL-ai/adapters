// Copyright 2026 SGNL.ai, Inc.

package db2

import "testing"

func TestValidateNoConnStringDelimiters(t *testing.T) {
	ok := &Request{BaseURL: "h:50000", Database: "db", Username: "u", Password: "p=w"}
	if err := validateNoConnStringDelimiters(ok); err != nil {
		t.Fatalf("unexpected error: %v", err.Message)
	}

	for _, r := range []*Request{
		{BaseURL: "h;SECURITY=x", Database: "db", Username: "u", Password: "p"},
		{BaseURL: "h", Database: "db;TRACE=1", Username: "u", Password: "p"},
		{BaseURL: "h", Database: "db", Username: "u;X=1", Password: "p"},
		{BaseURL: "h", Database: "db", Username: "u", Password: "p;X=1"},
	} {
		if validateNoConnStringDelimiters(r) == nil {
			t.Errorf("expected rejection for %+v", r)
		}
	}
}
