// Package auth owns accounts and sessions (the "identity" schema).
//
// A session is a random token in a cookie. The database says which user it
// belongs to, so signing out really ends it: the row is deleted.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const sessionLength = 30 * 24 * time.Hour

var (
	ErrEmailTaken = errors.New("email is already registered")
	ErrWrongLogin = errors.New("wrong email or password")
	ErrNoSession  = errors.New("not signed in")
)

// DB is what auth needs from the database.
type DB interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// User is a signed-in user. It has no password hash, so that can't leak into JSON.
type User struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"createdAt"`
}

// ON CONFLICT DO NOTHING returns no row if the email exists. Checking first and
// inserting after would let two requests at the same moment both pass the check.
const insertUserSQL = `
INSERT INTO identity.users (email, password_hash) VALUES ($1, $2)
ON CONFLICT (email) DO NOTHING
RETURNING id, email, created_at`

// register creates an account, or returns ErrEmailTaken.
func register(ctx context.Context, db DB, email, password string) (User, error) {
	var u User
	err := db.QueryRow(ctx, insertUserSQL, email, hashPassword(password)).Scan(&u.ID, &u.Email, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, ErrEmailTaken
	}
	if err != nil {
		return u, fmt.Errorf("insert user: %w", err)
	}
	return u, nil
}

const userByEmailSQL = `SELECT id, email, created_at, password_hash FROM identity.users WHERE email = $1`

// checkLogin returns the user, or ErrWrongLogin. It doesn't say whether the
// email or the password was wrong.
func checkLogin(ctx context.Context, db DB, email, password string) (User, error) {
	var u User
	var hash string
	err := db.QueryRow(ctx, userByEmailSQL, email).Scan(&u.ID, &u.Email, &u.CreatedAt, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrWrongLogin
	}
	if err != nil {
		return User{}, fmt.Errorf("query user: %w", err)
	}
	ok, err := checkPassword(password, hash)
	if err != nil {
		return User{}, fmt.Errorf("check password of user %d: %w", u.ID, err)
	}
	if !ok {
		return User{}, ErrWrongLogin
	}
	return u, nil
}

// The first statement clears this user's old sessions: there is no background
// job that does it.
const insertSessionSQL = `
WITH cleanup AS (
	DELETE FROM identity.sessions WHERE user_id = $2 AND expires_at <= now()
)
INSERT INTO identity.sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)`

// startSession signs the user in and returns the token for the cookie.
func startSession(ctx context.Context, db DB, userID int64) (token string, expires time.Time, err error) {
	token = rand.Text() // 128 random bits: impossible to guess
	expires = time.Now().Add(sessionLength)
	if _, err := db.Exec(ctx, insertSessionSQL, tokenHash(token), userID, expires); err != nil {
		return "", time.Time{}, fmt.Errorf("insert session: %w", err)
	}
	return token, expires, nil
}

const userBySessionSQL = `
SELECT u.id, u.email, u.created_at
FROM identity.sessions s
JOIN identity.users u ON u.id = s.user_id
WHERE s.token_hash = $1 AND s.expires_at > now()`

// userBySession returns the user a token belongs to, or ErrNoSession.
func userBySession(ctx context.Context, db DB, token string) (User, error) {
	var u User
	err := db.QueryRow(ctx, userBySessionSQL, tokenHash(token)).Scan(&u.ID, &u.Email, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, ErrNoSession
	}
	if err != nil {
		return u, fmt.Errorf("query session: %w", err)
	}
	return u, nil
}

// endSession signs out. An unknown token is fine: then there is nothing to end.
func endSession(ctx context.Context, db DB, token string) error {
	if _, err := db.Exec(ctx, `DELETE FROM identity.sessions WHERE token_hash = $1`, tokenHash(token)); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

// tokenHash is a fast hash, unlike the one for passwords. That is enough here:
// a random token can't be found by trying likely values.
func tokenHash(token string) []byte {
	hash := sha256.Sum256([]byte(token))
	return hash[:]
}
