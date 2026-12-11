package session

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/lokago/lokago/pkg/database"
)

// DBStore persists sessions in a database table.
// Expected table: sessions(id,user_id,token_hash,ip,user_agent,created_at,expires_at,revoked_at)
type DBStore struct {
	db    *database.DB
	table string
}

func NewDBStore(db *database.DB) *DBStore {
	return &DBStore{db: db, table: "sessions"}
}

func (s *DBStore) Create(userID, ip, userAgent string, ttl time.Duration) (string, Session, error) {
	if s.db == nil {
		return "", Session{}, errors.New("session: db is nil")
	}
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
	row := map[string]any{
		"id":         sess.ID,
		"user_id":    sess.UserID,
		"token_hash": hashToken(raw),
		"ip":         sess.IP,
		"user_agent": sess.UserAgent,
		"created_at": sess.CreatedAt,
		"expires_at": sess.ExpiresAt,
		"revoked_at": nil,
	}
	if err := s.db.Table(s.table).Insert(context.Background(), row); err != nil {
		return "", Session{}, fmt.Errorf("session: insert: %w", err)
	}
	return raw, sess, nil
}

func (s *DBStore) Resolve(rawToken string) (Session, error) {
	if s.db == nil {
		return Session{}, ErrNotFound
	}
	row, err := s.db.Table(s.table).Where("token_hash", hashToken(rawToken)).First(context.Background())
	if err != nil {
		return Session{}, err
	}
	if row == nil {
		return Session{}, ErrNotFound
	}
	sess, err := scanSession(row)
	if err != nil {
		return Session{}, err
	}
	if sess.RevokedAt != nil {
		return Session{}, ErrRevoked
	}
	if time.Now().UTC().After(sess.ExpiresAt) {
		return Session{}, ErrExpired
	}
	return sess, nil
}

func (s *DBStore) Revoke(rawToken string) error {
	if s.db == nil {
		return ErrNotFound
	}
	now := time.Now().UTC()
	_, err := s.db.SQL.ExecContext(context.Background(), rebind(s.db.Driver, "UPDATE "+s.table+" SET revoked_at=? WHERE token_hash=? AND revoked_at IS NULL"), now, hashToken(rawToken))
	return err
}

func (s *DBStore) RevokeUser(userID string) error {
	if s.db == nil {
		return nil
	}
	now := time.Now().UTC()
	_, err := s.db.SQL.ExecContext(context.Background(), rebind(s.db.Driver, "UPDATE "+s.table+" SET revoked_at=? WHERE user_id=? AND revoked_at IS NULL"), now, userID)
	return err
}

func (s *DBStore) Cleanup() int {
	if s.db == nil {
		return 0
	}
	res, err := s.db.SQL.ExecContext(context.Background(), rebind(s.db.Driver, "DELETE FROM "+s.table+" WHERE revoked_at IS NOT NULL OR expires_at < ?"), time.Now().UTC())
	if err != nil {
		return 0
	}
	n, _ := res.RowsAffected()
	return int(n)
}

func scanSession(row map[string]any) (Session, error) {
	sess := Session{
		ID:        asString(row["id"]),
		UserID:    asString(row["user_id"]),
		IP:        asString(row["ip"]),
		UserAgent: asString(row["user_agent"]),
	}
	var err error
	if sess.CreatedAt, err = asTime(row["created_at"]); err != nil {
		return Session{}, err
	}
	if sess.ExpiresAt, err = asTime(row["expires_at"]); err != nil {
		return Session{}, err
	}
	if v := row["revoked_at"]; v != nil {
		t, err := asTime(v)
		if err == nil {
			sess.RevokedAt = &t
		}
	}
	if sess.ID == "" || sess.UserID == "" {
		return Session{}, fmt.Errorf("session: invalid row")
	}
	return sess, nil
}

func asString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case []byte:
		return string(x)
	default:
		if v == nil {
			return ""
		}
		return fmt.Sprint(v)
	}
}

func asTime(v any) (time.Time, error) {
	switch x := v.(type) {
	case time.Time:
		return x.UTC(), nil
	case string:
		t, err := time.Parse(time.RFC3339Nano, x)
		if err == nil {
			return t.UTC(), nil
		}
		t2, err2 := time.Parse("2006-01-02 15:04:05", x)
		if err2 == nil {
			return t2.UTC(), nil
		}
		return time.Time{}, fmt.Errorf("session: parse time %q: %w", x, err)
	case []byte:
		return asTime(string(x))
	default:
		return time.Time{}, fmt.Errorf("session: unsupported time type %T", v)
	}
}

// rebind converts '?' placeholders to $n for postgres drivers.
func rebind(driver, query string) string {
	if driver != "postgres" && driver != "pgx" && driver != "postgresql" {
		return query
	}
	out := make([]byte, 0, len(query)+8)
	n := 1
	for i := 0; i < len(query); i++ {
		if query[i] == '?' {
			out = append(out, '$')
			out = append(out, fmt.Sprint(n)...)
			n++
			continue
		}
		out = append(out, query[i])
	}
	return string(out)
}


