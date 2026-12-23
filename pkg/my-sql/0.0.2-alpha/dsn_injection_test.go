// Copyright 2026 SGNL.ai, Inc.

package mysql

import (
	framework "github.com/sgnl-ai/adapter-framework"
	"strings"
	"testing"
)

func validRequest() *Request {
	return &Request{
		Username: "u", Password: "p", BaseURL: "db.example.com:3306", Database: "sgnl",
		UniqueAttributeExternalID: "id", EntityConfig: framework.EntityConfig{ExternalId: "users"},
	}
}

func TestSimpleSQLValidationRejectsDSNInjection(t *testing.T) {
	for _, db := range []string{
		"x?allowAllFiles=true",
		"y@tcp(rogue:3306)/x?allowAllFiles=true",
		"x/y", "x y", "x;y", "",
	} {
		r := validRequest()
		r.Database = db

		if err := r.SimpleSQLValidation(); err == nil {
			t.Errorf("database %q: expected validation error", db)
		}
	}

	for _, addr := range []string{
		"h/x?allowAllFiles=true", "h:3306)/x?a=b", "h)/x", "h:99999", "h:abc", "", "a b", "h@tcp(rogue",
	} {
		r := validRequest()
		r.BaseURL = addr

		if err := r.SimpleSQLValidation(); err == nil {
			t.Errorf("address %q: expected validation error", addr)
		}
	}
}

func TestSimpleSQLValidationAcceptsValidTargets(t *testing.T) {
	for _, addr := range []string{"localhost", "db.example.com:3306", "10.0.0.1:3306", "[::1]:3306"} {
		r := validRequest()
		r.BaseURL = addr

		if err := r.SimpleSQLValidation(); err != nil {
			t.Errorf("address %q: unexpected error %v", addr, err.Message)
		}
	}
}

func TestDatasourceNameDisablesDangerousOptions(t *testing.T) {
	dsn := validRequest().DatasourceName()

	for _, bad := range []string{"allowAllFiles=true", "multiStatements=true", "allowCleartextPasswords=true"} {
		if strings.Contains(dsn, bad) {
			t.Errorf("dsn %q contains %s", dsn, bad)
		}
	}
}

func TestConfigValidateRejectsInvalidDatabase(t *testing.T) {
	c := &Config{Database: "x?allowAllFiles=true"}
	if err := c.Validate(nil); err == nil { //nolint:staticcheck
		t.Error("expected error")
	}
}
