// Copyright 2026 SGNL.ai, Inc.

package ldap

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"hash"
)

// sessionKeySecret is a per-process random key used to fingerprint connection identities.
// Keying the hash means the (low entropy) bind password cannot be recovered or confirmed
// from pool keys, logs or heap dumps, and keys are not stable across restarts.
var sessionKeySecret = func() []byte {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic("ldap: failed to initialise session key secret: " + err.Error())
	}

	return b
}()

// identityFingerprint returns a hex HMAC-SHA256 over every input that determines which
// authenticated connection a request may use: server address, bind DN, bind password,
// transport security and the trusted CA chain. Two requests share a fingerprint only if
// they would produce an identical bound connection, so a pooled connection can never be
// handed to a caller presenting different credentials or trust anchors.
func identityFingerprint(request *Request) string {
	mac := hmac.New(sha256.New, sessionKeySecret)

	writeField(mac, request.BaseURL)
	writeField(mac, request.BindDN)
	writeField(mac, request.BindPassword)
	writeField(mac, request.CertificateChain)

	if request.IsLDAPS {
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

// sessionKey builds the pool key as "<identity fingerprint>|<base64 paging cookie>".
// The fingerprint is hex, so it never contains '|'. A key ending in "|" still means
// "no cookie" (non-paged / first page), which the pool relies on.
func sessionKey(request *Request, cookie []byte) string {
	return identityFingerprint(request) + "|" + base64.StdEncoding.EncodeToString(cookie)
}
