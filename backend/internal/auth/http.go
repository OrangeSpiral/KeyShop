package auth

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"marketplace/internal/platform/httpx"
)

const (
	cookieName  = "session"
	maxBody     = 4 << 10 // 4 KB, far more than an email and a password need
	maxEmail    = 254     // the longest address email allows
	minPassword = 8       // characters
	maxPassword = 128
)

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// RegisterHandler serves POST /api/auth/register. A new user is signed in right away.
func RegisterHandler(db DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, ok := readCredentials(w, r)
		if !ok {
			return
		}
		if problem := checkNewCredentials(c); problem != "" {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_input", problem)
			return
		}
		user, err := register(r.Context(), db, c.Email, c.Password)
		if errors.Is(err, ErrEmailTaken) {
			httpx.WriteError(w, http.StatusConflict, "email_taken", "There is already an account with this email address.")
			return
		}
		if err != nil {
			writeInternalError(w, r, err)
			return
		}
		signIn(w, r, db, user, http.StatusCreated)
	}
}

// LoginHandler serves POST /api/auth/login.
func LoginHandler(db DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, ok := readCredentials(w, r)
		if !ok {
			return
		}
		user, err := checkLogin(r.Context(), db, c.Email, c.Password)
		if errors.Is(err, ErrWrongLogin) {
			httpx.WriteError(w, http.StatusUnauthorized, "wrong_login", "Wrong email address or password.")
			return
		}
		if err != nil {
			writeInternalError(w, r, err)
			return
		}
		signIn(w, r, db, user, http.StatusOK)
	}
}

// LogoutHandler serves POST /api/auth/logout.
func LogoutHandler(db DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if cookie, err := r.Cookie(cookieName); err == nil {
			if err := endSession(r.Context(), db, cookie.Value); err != nil {
				writeInternalError(w, r, err)
				return
			}
		}
		setCookie(w, "", time.Unix(0, 0)) // a date in the past makes the browser delete it
		w.WriteHeader(http.StatusNoContent)
	}
}

// MeHandler serves GET /api/auth/me. It has to be wrapped in Require.
func MeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	httpx.WriteJSON(w, http.StatusOK, UserFrom(r.Context()))
}

type ctxKey struct{}

// Require only lets signed-in users through to next, which gets the user with
// UserFrom. Everyone else gets a 401.
func Require(db DB, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, err := currentUser(r, db)
		if errors.Is(err, ErrNoSession) {
			httpx.WriteError(w, http.StatusUnauthorized, "not_signed_in", "You are not signed in.")
			return
		}
		if err != nil {
			writeInternalError(w, r, err)
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, user)))
	}
}

// UserFrom returns the signed-in user. Only call it behind Require.
func UserFrom(ctx context.Context) User {
	return ctx.Value(ctxKey{}).(User)
}

func currentUser(r *http.Request, db DB) (User, error) {
	cookie, err := r.Cookie(cookieName)
	if err != nil {
		return User{}, ErrNoSession
	}
	return userBySession(r.Context(), db, cookie.Value)
}

// signIn starts a session, sets the cookie and answers with the user.
func signIn(w http.ResponseWriter, r *http.Request, db DB, user User, status int) {
	token, expires, err := startSession(r.Context(), db, user.ID)
	if err != nil {
		writeInternalError(w, r, err)
		return
	}
	setCookie(w, token, expires)
	httpx.WriteJSON(w, status, user)
}

func setCookie(w http.ResponseWriter, value string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    value,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true, // JavaScript can't read it
		Secure:   true, // only over HTTPS; browsers make an exception for localhost
		// Not sent with a POST from another site, so that site can't act as our user.
		SameSite: http.SameSiteLaxMode,
	})
}

// readCredentials reads the JSON body. If that fails it has already answered,
// and ok is false.
func readCredentials(w http.ResponseWriter, r *http.Request) (c credentials, ok bool) {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&c); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_json", "The request must be JSON with an email and a password.")
		return c, false
	}
	c.Email = strings.TrimSpace(c.Email)
	// Postgres can't store this character, so it would answer with an error.
	if strings.Contains(c.Email, "\x00") {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_input", "Enter a valid email address.")
		return c, false
	}
	return c, true
}

// checkNewCredentials returns what is wrong, written for the user, or "".
func checkNewCredentials(c credentials) string {
	// ParseAddress also accepts "Ann <ann@x.com>", so compare with what it found.
	address, err := mail.ParseAddress(c.Email)
	if err != nil || address.Address != c.Email || len(c.Email) > maxEmail {
		return "Enter a valid email address."
	}
	if n := utf8.RuneCountInString(c.Password); n < minPassword || n > maxPassword {
		return "The password must be 8 to 128 characters long."
	}
	return ""
}

// writeInternalError logs the real error and sends the client a generic one.
func writeInternalError(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("auth", "err", err, "path", r.URL.Path, "request_id", httpx.RequestIDFrom(r.Context()))
	httpx.WriteError(w, http.StatusInternalServerError, "internal", "Something went wrong. Please try again.")
}
