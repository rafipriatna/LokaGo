package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrInvalidToken = errors.New("auth: invalid token")
	ErrExpiredToken = errors.New("auth: token expired")
)

// Claims are JWT claims.
type Claims struct {
	Subject   string         `json:"sub,omitempty"`
	Issuer    string         `json:"iss,omitempty"`
	IssuedAt  int64          `json:"iat,omitempty"`
	ExpiresAt int64          `json:"exp,omitempty"`
	NotBefore int64          `json:"nbf,omitempty"`
	Extra     map[string]any `json:"-"`
}

// MarshalJSON merges standard and extra claims.
func (c Claims) MarshalJSON() ([]byte, error) {
	m := map[string]any{}
	for k, v := range c.Extra {
		m[k] = v
	}
	if c.Subject != "" {
		m["sub"] = c.Subject
	}
	if c.Issuer != "" {
		m["iss"] = c.Issuer
	}
	if c.IssuedAt != 0 {
		m["iat"] = c.IssuedAt
	}
	if c.ExpiresAt != 0 {
		m["exp"] = c.ExpiresAt
	}
	if c.NotBefore != 0 {
		m["nbf"] = c.NotBefore
	}
	return json.Marshal(m)
}

func (c *Claims) UnmarshalJSON(b []byte) error {
	m := map[string]any{}
	if err := json.Unmarshal(b, &m); err != nil {
		return err
	}
	if v, _ := m["sub"].(string); v != "" {
		c.Subject = v
	}
	if v, _ := m["iss"].(string); v != "" {
		c.Issuer = v
	}
	c.IssuedAt = toInt64(m["iat"])
	c.ExpiresAt = toInt64(m["exp"])
	c.NotBefore = toInt64(m["nbf"])
	delete(m, "sub")
	delete(m, "iss")
	delete(m, "iat")
	delete(m, "exp")
	delete(m, "nbf")
	c.Extra = m
	return nil
}

func toInt64(v any) int64 {
	switch n := v.(type) {
	case float64:
		return int64(n)
	case int64:
		return n
	case int:
		return int64(n)
	case json.Number:
		i, _ := n.Int64()
		return i
	default:
		return 0
	}
}

// SignJWT signs claims with HS256.
func SignJWT(claims Claims, secret []byte) (string, error) {
	return SignJWTWithKeyID(claims, secret, "")
}

func SignJWTWithKeyID(claims Claims, secret []byte, keyID string) (string, error) {
	header := map[string]string{"alg": "HS256", "typ": "JWT"}
	if strings.TrimSpace(keyID) != "" {
		header["kid"] = strings.TrimSpace(keyID)
	}
	hb, err := json.Marshal(header)
	if err != nil {
		return "", err
	}
	pb, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	enc := base64.RawURLEncoding
	unsigned := enc.EncodeToString(hb) + "." + enc.EncodeToString(pb)
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write([]byte(unsigned))
	sig := enc.EncodeToString(mac.Sum(nil))
	return unsigned + "." + sig, nil
}

type KeySet struct {
	Active  string
	Secrets map[string][]byte
}

func (k KeySet) ActiveSecret() []byte {
	if len(k.Secrets) == 0 {
		return nil
	}
	if k.Active != "" {
		if s, ok := k.Secrets[k.Active]; ok {
			return s
		}
	}
	for _, s := range k.Secrets {
		return s
	}
	return nil
}

type ParseOptions struct {
	Issuer   string
	Audience string
	Now      func() time.Time
	Leeway   time.Duration
	// Secrets is an optional key-id -> secret map for rotation.
	Secrets map[string][]byte
	// DefaultKeyID selects a secret from Secrets when token header has no kid.
	DefaultKeyID string
	// RevokedTokens optionally rejects tokens by jti/subject-token-id.
	RevokedTokens map[string]bool
}

// ParseJWT verifies and parses an HS256 token.
func ParseJWT(token string, secret []byte) (*Claims, error) {
	return ParseJWTWithOptions(token, secret, ParseOptions{})
}

// ParseJWTWithOptions verifies and parses an HS256 token with optional claim checks.
func ParseJWTWithOptions(token string, secret []byte, opts ParseOptions) (*Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, ErrInvalidToken
	}

	// Validate header explicitly to avoid alg confusion.
	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, ErrInvalidToken
	}
	var header map[string]any
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		return nil, ErrInvalidToken
	}
	if alg, _ := header["alg"].(string); alg != "HS256" {
		return nil, ErrInvalidToken
	}
	if typ, ok := header["typ"].(string); ok && typ != "" && !strings.EqualFold(typ, "JWT") {
		return nil, ErrInvalidToken
	}

	unsigned := parts[0] + "." + parts[1]
	secretToUse := secret
	if len(opts.Secrets) > 0 {
		kid, _ := header["kid"].(string)
		if kid == "" {
			kid = opts.DefaultKeyID
		}
		if kid != "" {
			if s, ok := opts.Secrets[kid]; ok {
				secretToUse = s
			}
		}
		// If no kid match and no explicit secret, try all configured secrets (small set) for rotation.
		if len(secretToUse) == 0 {
			for _, s := range opts.Secrets {
				if verifyHS256(unsigned, parts[2], s) {
					secretToUse = s
					break
				}
			}
		}
	}
	if !verifyHS256(unsigned, parts[2], secretToUse) {
		return nil, ErrInvalidToken
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, ErrInvalidToken
	}
	var claims Claims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, ErrInvalidToken
	}
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	now := nowFn().Unix()
	leeway := int64(opts.Leeway.Seconds())
	if leeway < 0 {
		leeway = 0
	}
	if claims.Subject == "" {
		return nil, ErrInvalidToken
	}
	if claims.ExpiresAt == 0 {
		return nil, ErrInvalidToken
	}
	if now > claims.ExpiresAt+leeway {
		return nil, ErrExpiredToken
	}
	if claims.NotBefore != 0 && now+leeway < claims.NotBefore {
		return nil, ErrInvalidToken
	}
	if opts.Issuer != "" && claims.Issuer != opts.Issuer {
		return nil, ErrInvalidToken
	}
	if opts.Audience != "" {
		if !audienceMatches(claims.Extra["aud"], opts.Audience) {
			return nil, ErrInvalidToken
		}
	}
	if len(opts.RevokedTokens) > 0 {
		if jti, _ := claims.Extra["jti"].(string); jti != "" && opts.RevokedTokens[jti] {
			return nil, ErrInvalidToken
		}
	}
	return &claims, nil
}

func audienceMatches(v any, want string) bool {
	switch aud := v.(type) {
	case string:
		return aud == want
	case []any:
		for _, it := range aud {
			if s, ok := it.(string); ok && s == want {
				return true
			}
		}
	case []string:
		for _, s := range aud {
			if s == want {
				return true
			}
		}
	}
	return false
}

func verifyHS256(unsigned, sigPart string, secret []byte) bool {
	if len(secret) == 0 {
		return false
	}
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write([]byte(unsigned))
	expected := mac.Sum(nil)
	sig, err := base64.RawURLEncoding.DecodeString(sigPart)
	if err != nil {
		return false
	}
	return hmac.Equal(sig, expected)
}

func NewClaims(subject string, ttl time.Duration) Claims {
	now := time.Now()
	return Claims{Subject: subject, IssuedAt: now.Unix(), ExpiresAt: now.Add(ttl).Unix()}
}

func (c Claims) String() string { return fmt.Sprintf("sub=%s exp=%d", c.Subject, c.ExpiresAt) }
