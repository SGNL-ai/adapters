// Copyright 2026 SGNL.ai, Inc.

package ldap

import (
	"crypto/tls"
	"net"
	"testing"
	"time"

	ldap_v3 "github.com/go-ldap/ldap/v3"
	"github.com/stretchr/testify/require"
)

type fingerprintFakeConn struct{ closed bool }

func (f *fingerprintFakeConn) Close() error {
	f.closed = true

	return nil
}

func baseIdentityRequest() *Request {
	return &Request{
		BaseURL: "ldaps://dc01.example.com:636",
		ConnectionParams: ConnectionParams{
			BindDN: "cn=svc,dc=example,dc=com", BindPassword: "pw",
			CertificateChain: "chain", IsLDAPS: true, BaseDN: "dc=example,dc=com",
		},
		PageSize:         100,
		EntityExternalID: "User",
	}
}

// The fingerprint must depend only on connection identity. Per-page and per-entity
// fields changing between pages of one sync must not change the key.
func TestIdentityFingerprint_IgnoresNonIdentityFields(t *testing.T) {
	orig := baseIdentityRequest()
	want := identityFingerprint(orig)

	mutations := map[string]func(r *Request){
		"page size":         func(r *Request) { r.PageSize = 7 },
		"entity":            func(r *Request) { r.EntityExternalID = "Group" },
		"base DN":           func(r *Request) { r.BaseDN = "ou=other,dc=example,dc=com" },
		"unique id attr":    func(r *Request) { r.UniqueIDAttribute = "objectGUID" },
		"request timeout":   func(r *Request) { r.RequestTimeoutSeconds = 99 },
		"host":              func(r *Request) { r.Host = "renamed" },
		"nil cursor to set": func(r *Request) { r.Cursor = nil },
	}

	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			r := baseIdentityRequest()
			mutate(r)
			require.Equal(t, want, identityFingerprint(r))
		})
	}
}

// Same identity must yield the same key on every call within a process.
func TestSessionKey_Deterministic(t *testing.T) {
	a, b := baseIdentityRequest(), baseIdentityRequest()
	cookie := []byte("cookie")

	require.Equal(t, sessionKey(a, nil), sessionKey(b, nil))
	require.Equal(t, sessionKey(a, cookie), sessionKey(b, cookie))
}

// Simulates one sync: page 1 (no cookie) -> UpdateKey -> page 2 with a different
// request object and page size must find the same session, with no new connection.
func TestSessionKey_StableAcrossPages(t *testing.T) {
	pool := NewSessionPool(time.Hour, time.Hour)
	defer pool.Close()

	page1 := baseIdentityRequest()
	key1 := sessionKey(page1, nil)
	session := &Session{conn: &fingerprintFakeConn{}}
	pool.Set(key1, session)

	cookie := []byte{0x01, 0x02}
	pool.UpdateKey(key1, sessionKey(page1, cookie))

	page2 := baseIdentityRequest()
	page2.PageSize = 50

	got, found := pool.Get(sessionKey(page2, cookie))
	require.True(t, found, "page 2 must reuse the session created on page 1")
	require.Same(t, session, got)
	require.Equal(t, 1, pool.UniqueSessionCount())
}

// A different identity presenting the same cookie must not reach the session.
func TestSessionKey_SameCookieDifferentIdentityMisses(t *testing.T) {
	pool := NewSessionPool(time.Hour, time.Hour)
	defer pool.Close()

	victim := baseIdentityRequest()
	cookie := []byte{0x09}
	pool.Set(sessionKey(victim, nil), &Session{conn: &fingerprintFakeConn{}})
	pool.UpdateKey(sessionKey(victim, nil), sessionKey(victim, cookie))

	attacker := baseIdentityRequest()
	attacker.BindPassword = "wrong"

	_, found := pool.Get(sessionKey(attacker, cookie))
	require.False(t, found)

	_, found = pool.Get(sessionKey(attacker, nil))
	require.False(t, found)
}

// A session must close and drop a live connection bound under a different identity
// instead of handing it out. The re-dial is pointed at a closed port so it fails fast,
// leaving the session empty.
func TestSession_BoundIdentityMismatchDropsConn(t *testing.T) {
	client, server := net.Pipe()
	defer server.Close()

	old := ldap_v3.NewConn(client, false)
	old.Start()

	s := &Session{conn: old, boundID: "identity-a"}

	_, err := s.GetOrCreateConn("ldap://127.0.0.1:1", &tls.Config{}, "cn=x", "pw", "identity-b")
	require.Error(t, err)
	require.Nil(t, s.conn, "mismatched connection must not be retained")
	require.True(t, old.IsClosing(), "mismatched connection must be closed")
}
