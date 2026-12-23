// Copyright 2026 SGNL.ai, Inc.

package ldap

import (
	"sync"
	"time"

	"crypto/tls"

	ldap_v3 "github.com/go-ldap/ldap/v3"
	"github.com/sgnl-ai/adapters/pkg/ldap/internal/sessionkey"
)

// identityOf maps a request to the connection identity that scopes pooled sessions.
func identityOf(request *Request) sessionkey.Identity {
	return sessionkey.Identity{
		Address:          request.BaseURL,
		BindDN:           request.BindDN,
		BindPassword:     request.BindPassword,
		CertificateChain: request.CertificateChain,
		IsLDAPS:          request.IsLDAPS,
	}
}

// identityFingerprint returns the identity fingerprint for a request.
func identityFingerprint(request *Request) string {
	return sessionkey.Fingerprint(identityOf(request))
}

// sessionKey builds the pool key for a request and paging cookie.
func sessionKey(request *Request, cookie []byte) string {
	return sessionkey.Key(identityOf(request), cookie)
}

type Session struct {
	conn     interface{ Close() error }
	boundID  string // identity fingerprint the connection was bound with
	lastUsed time.Time
	mu       sync.Mutex
}

func (s *Session) GetOrCreateConn(
	address string,
	tlsConfig *tls.Config,
	bindDN, bindPassword string,
	identity string,
) (*ldap_v3.Conn, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Defense in depth: never hand out a connection bound under a different identity,
	// even if a pool key were ever built incorrectly.
	if c, ok := s.conn.(*ldap_v3.Conn); ok && c != nil && s.boundID != identity {
		c.Close()

		s.conn = nil
	}

	if c, ok := s.conn.(*ldap_v3.Conn); ok && c != nil {
		// Health check: WhoAmI
		_, err := c.WhoAmI(nil)
		if err == nil {
			s.lastUsed = time.Now()

			return c, nil
		}
		// If WhoAmI fails, close and reset
		c.Close()

		s.conn = nil
	}

	// Dial and bind new connection
	conn, err := ldap_v3.DialURL(
		address,
		ldap_v3.DialWithTLSConfig(tlsConfig),
	)
	if err != nil {
		return nil, err
	}

	if err := conn.Bind(bindDN, bindPassword); err != nil {
		conn.Close()

		return nil, err
	}

	s.conn = conn
	s.boundID = identity
	s.lastUsed = time.Now()

	return conn, nil
}

type SessionPool struct {
	mu              sync.Mutex
	pool            map[string]*Session
	ttl             time.Duration
	cleanupInterval time.Duration
}

func NewSessionPool(ttl, cleanupInterval time.Duration) *SessionPool {
	sp := &SessionPool{
		pool:            make(map[string]*Session),
		ttl:             ttl,
		cleanupInterval: cleanupInterval,
	}
	sp.startCleanupLoop()

	return sp
}

func (sp *SessionPool) Get(key string) (*Session, bool) {
	sp.mu.Lock()
	defer sp.mu.Unlock()

	s, ok := sp.pool[key]
	if ok {
		if s == nil || s.conn == nil {
			delete(sp.pool, key)

			return nil, false
		}

		s.lastUsed = time.Now()
	}

	return s, ok
}

func (sp *SessionPool) Set(key string, session *Session) {
	sp.mu.Lock()
	defer sp.mu.Unlock()

	if old, ok := sp.pool[key]; ok && old != nil && old.conn != nil {
		old.conn.Close()
	}

	sp.pool[key] = session
}

func (sp *SessionPool) Delete(key string) {
	sp.mu.Lock()
	defer sp.mu.Unlock()

	if s, ok := sp.pool[key]; ok {
		if s.conn != nil {
			s.conn.Close()
		}

		delete(sp.pool, key)
	}
}

func (sp *SessionPool) startCleanupLoop() {
	go func() {
		ticker := time.NewTicker(sp.cleanupInterval)
		defer ticker.Stop()

		for range ticker.C {
			now := time.Now()

			sp.mu.Lock()

			for key, session := range sp.pool {
				if now.Sub(session.lastUsed) > sp.ttl {
					if session.conn != nil {
						session.conn.Close()
					}

					delete(sp.pool, key)
				}
			}

			sp.mu.Unlock()
		}
	}()
}

func (sp *SessionPool) UpdateKey(oldKey, newKey string) {
	sp.mu.Lock()
	defer sp.mu.Unlock()

	s, ok := sp.pool[oldKey]
	if ok {
		sp.pool[newKey] = s
		delete(sp.pool, oldKey)
	}
}

func (sp *SessionPool) SessionCount() int {
	sp.mu.Lock()
	defer sp.mu.Unlock()

	return len(sp.pool)
}

// Example usage:
//   pool := NewSessionPool(10 * time.Minute)
//   key := sessionKey(request, cookie)
//   session, found := pool.Get(key)
//   ...
