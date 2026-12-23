// Copyright 2026 SGNL.ai, Inc.

package sessionkey_test

import (
	"strings"
	"testing"

	"github.com/sgnl-ai/adapters/pkg/ldap/internal/sessionkey"
	"github.com/stretchr/testify/require"
)

func baseIdentity() sessionkey.Identity {
	return sessionkey.Identity{
		Address:          "ldap://server.com",
		BindDN:           "cn=a",
		BindPassword:     "pw",
		CertificateChain: "chain",
	}
}

func TestKey_Format(t *testing.T) {
	id := baseIdentity()

	require.True(t, strings.HasSuffix(sessionkey.Key(id, nil), "|"))
	require.Equal(t, sessionkey.Key(id, nil), sessionkey.Key(id, []byte{}))
	require.True(t, strings.HasSuffix(sessionkey.Key(id, []byte{1, 2, 3}), "|AQID"))
}

func TestKey_Deterministic(t *testing.T) {
	require.Equal(t, sessionkey.Key(baseIdentity(), []byte("c")), sessionkey.Key(baseIdentity(), []byte("c")))
}

func TestKey_EachIdentityFieldChangesKey(t *testing.T) {
	orig := baseIdentity()

	mutations := map[string]func(i *sessionkey.Identity){
		"address":     func(i *sessionkey.Identity) { i.Address = "ldap://other.com" },
		"bind DN":     func(i *sessionkey.Identity) { i.BindDN = "cn=b" },
		"password":    func(i *sessionkey.Identity) { i.BindPassword = "other" },
		"cert chain":  func(i *sessionkey.Identity) { i.CertificateChain = "other" },
		"ldaps":       func(i *sessionkey.Identity) { i.IsLDAPS = true },
		"field shift": func(i *sessionkey.Identity) { i.BindDN, i.BindPassword = "cn=apw", "" },
	}

	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			id := baseIdentity()
			mutate(&id)
			require.NotEqual(t, sessionkey.Key(orig, nil), sessionkey.Key(id, nil))
		})
	}
}

func TestKey_PasswordNotPresent(t *testing.T) {
	require.NotContains(t, sessionkey.Key(baseIdentity(), nil), "pw")
}
