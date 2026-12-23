// Copyright 2026 SGNL.ai, Inc.

package mysql

import (
	"context"
	"testing"

	framework "github.com/sgnl-ai/adapter-framework"
	"github.com/stretchr/testify/require"
)

func validRequest() *Request {
	return &Request{
		Username: "u", Password: "p", BaseURL: "db.example.com:3306", Database: "sgnl",
		UniqueAttributeExternalID: "id", EntityConfig: framework.EntityConfig{ExternalId: "users"},
	}
}

func TestSimpleSQLValidationRejectsInvalidAddress(t *testing.T) {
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

// Values that would inject driver options into a DSN string must stay in their own
// fields, because the config is passed to the driver as a struct.
func TestDriverConfigKeepsInjectedValuesInTheirFields(t *testing.T) {
	r := validRequest()
	r.Username = "u:x@tcp(rogue:3306)/y?allowAllFiles=true#"
	r.Password = "p@tcp(rogue:3306)/x?allowAllFiles=true"
	r.Database = "x?allowAllFiles=true&multiStatements=true"

	cfg := r.DriverConfig()

	require.Equal(t, r.Username, cfg.User)
	require.Equal(t, r.Password, cfg.Passwd)
	require.Equal(t, r.Database, cfg.DBName)
	require.Equal(t, "tcp", cfg.Net)
	require.Equal(t, "db.example.com:3306", cfg.Addr)
	require.False(t, cfg.AllowAllFiles)
	require.False(t, cfg.AllowCleartextPasswords)
	require.False(t, cfg.AllowFallbackToPlaintext)
	require.False(t, cfg.MultiStatements)
	require.False(t, cfg.InterpolateParams)
}

func TestConfigValidateAcceptsDatabaseNamesWithDotsAndHyphens(t *testing.T) {
	for _, db := range []string{"my-db", "app.prod"} {
		c := &Config{Database: db}
		require.NoError(t, c.Validate(context.Background()), db)
	}
}
