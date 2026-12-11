package session

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"sync"
	"time"
)

var (
	ErrNotFound = errors.New("session: not found")
	ErrExpired  = errors.New("session: expired")
	ErrRevoked  = errors.New("session: revoked")
)

type Session struct {
	ID        string
	UserID    string
	CreatedAt time.Time
	ExpiresAt time.Time
	RevokedAt *time.Time
	IP        string
	UserAgent string
}

type Store interface {
	Create(userID, ip, userAgent string, ttl time.Duration) (rawToken string, sess Session, err error)
	Resolve(rawToken string) (Session, error)
	Revoke(rawToken string) error
	RevokeUser(userID string) error
	Cleanup() int
}

// MemoryStore is a framework-provided in-memory session store.
// It stores only a hash of the raw token.
type MemoryStore struct {
	mu    sync.Mutex
	byKey map[string]Session
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{byKey: map[string]Session{}}
}

func (s *MemoryStore) Create(userID, ip, userAgent string, ttl time.Duration) (string, Session, error) {
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	raw, err := randomToken(32)
	if err != nil {
		return "", Session{}, err
	}
	now := time.Now().UTC()
	sess := Session{
		ID:        randomID(),
		UserID:    userID,
		CreatedAt: now,
		ExpiresAt: now.Add(ttl),
		IP:        ip,
		UserAgent: userAgent,
	}
	s.mu.Lock()
	s.byKey[hashToken(raw)] = sess
	s.mu.Unlock()
	return raw, sess, nil
}

func (s *MemoryStore) Resolve(rawToken string) (Session, error) {
	s.mu.Lock()
	sess, ok := s.byKey[hashToken(rawToken)]
	s.mu.Unlock()
	if !ok {
		return Session{}, ErrNotFound
	}
	if sess.RevokedAt != nil {
		return Session{}, ErrRevoked
	}
	if time.Now().UTC().After(sess.ExpiresAt) {
		return Session{}, ErrExpired
	}
	return sess, nil
}

func (s *MemoryStore) Revoke(rawToken string) error {
	k := hashToken(rawToken)
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.byKey[k]
	if !ok {
		return ErrNotFound
	}
	now := time.Now().UTC()
	sess.RevokedAt = &now
	s.byKey[k] = sess
	return nil
}

func (s *MemoryStore) RevokeUser(userID string) error {
	now := time.Now().UTC()
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, sess := range s.byKey {
		if sess.UserID == userID && sess.RevokedAt == nil {
			sess.RevokedAt = &now
			s.byKey[k] = sess
		}
	}
	return nil
}

func (s *MemoryStore) Cleanup() int {
	now := time.Now().UTC()
	n := 0
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, sess := range s.byKey {
		if sess.RevokedAt != nil || now.After(sess.ExpiresAt) {
			delete(s.byKey, k)
			n++
		}
	}
	return n
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func randomToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func randomID() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
