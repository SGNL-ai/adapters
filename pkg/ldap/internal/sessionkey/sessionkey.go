// Copyright 2026 SGNL.ai, Inc.

// Package sessionkey builds LDAP session pool keys that are scoped to the identity of
// the connection, shared by all LDAP adapter versions.
package sessionkey

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"hash"
)

// Identity holds every input that determines which authenticated connection a request
// may use. Per-request fields (page size, entity, cursor, base DN, ...) must not be added
// here, otherwise the key would change between pages of one sync.
type Identity struct {
	Address          string
	BindDN           string
	BindPassword     string
	CertificateChain string
	IsLDAPS          bool
}

// secret is a per-process random key used to fingerprint identities. Keying the hash
// means the (low entropy) bind password cannot be recovered or confirmed from pool keys,
// logs or heap dumps, and keys are not stable across restarts.
var secret = func() []byte {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic("sessionkey: failed to initialise secret: " + err.Error())
	}

	return b
}()

// Fingerprint returns a hex HMAC-SHA256 over the identity. Two identities share a
// fingerprint only if they would produce an identical bound connection.
func Fingerprint(id Identity) string {
	mac := hmac.New(sha256.New, secret)

	writeField(mac, id.Address)
	writeField(mac, id.BindDN)
	writeField(mac, id.BindPassword)
	writeField(mac, id.CertificateChain)

	if id.IsLDAPS {
		writeField(mac, "ldaps")
	} else {
		writeField(mac, "ldap")
	}

	return hex.EncodeToString(mac.Sum(nil))
}

// writeField writes a length-prefixed field so that field boundaries are unambiguous
// (e.g. "ab"+"c" never collides with "a"+"bc").
func writeField(h hash.Hash, s string) {
	var l [8]byte

	binary.BigEndian.PutUint64(l[:], uint64(len(s)))
	h.Write(l[:])
	h.Write([]byte(s))
}

// Key builds the pool key as "<identity fingerprint>|<base64 paging cookie>".
// The fingerprint is hex, so it never contains '|'. A key ending in "|" means
// "no cookie" (non-paged / first page), which the pool relies on.
func Key(id Identity, cookie []byte) string {
	return Fingerprint(id) + "|" + base64.StdEncoding.EncodeToString(cookie)
}
