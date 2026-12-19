package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"marketplace/internal/platform/testdb"
)

// browser calls the API like a browser does: it remembers the session cookie.
type browser struct {
	t      *testing.T
	mux    *http.ServeMux
	cookie *http.Cookie
}

func newBrowser(t *testing.T, db DB) *browser {
	mux := http.NewServeMux()
	mux.Handle("POST /api/auth/register", RegisterHandler(db))
	mux.Handle("POST /api/auth/login", LoginHandler(db))
	mux.Handle("POST /api/auth/logout", LogoutHandler(db))
	mux.Handle("GET /api/auth/me", Require(db, MeHandler))
	return &browser{t: t, mux: mux}
}

func (b *browser) do(method, path, body string) *httptest.ResponseRecorder {
	b.t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if b.cookie != nil {
		r.AddCookie(b.cookie)
	}
	rec := httptest.NewRecorder()
	b.mux.ServeHTTP(rec, r)
	for _, c := range rec.Result().Cookies() {
		b.cookie = c
	}
	return rec
}

// want calls the API and checks the status.
func (b *browser) want(status int, method, path, body string) *httptest.ResponseRecorder {
	b.t.Helper()
	rec := b.do(method, path, body)
	if rec.Code != status {
		b.t.Fatalf("%s %s %s: got %d %s, want %d", method, path, body, rec.Code, rec.Body, status)
	}
	return rec
}

func emptyDB(t *testing.T) pgx.Tx {
	t.Helper()
	tx := testdb.Begin(t)
	if _, err := tx.Exec(context.Background(), `TRUNCATE identity.sessions, identity.users`); err != nil {
		t.Fatal(err)
	}
	return tx
}

const ann = `{"email": "ann@example.com", "password": "correct horse"}`

func TestRegisterLoginLogout(t *testing.T) {
	tx := emptyDB(t)
	b := newBrowser(t, tx)
	b.want(401, "GET", "/api/auth/me", "")

	// Registering signs you in.
	rec := b.want(201, "POST", "/api/auth/register", ann)
	if strings.Contains(rec.Body.String(), "argon2") {
		t.Errorf("the answer contains the password hash: %s", rec.Body)
	}
	var me User
	if err := json.Unmarshal(b.want(200, "GET", "/api/auth/me", "").Body.Bytes(), &me); err != nil {
		t.Fatal(err)
	}
	if me.Email != "ann@example.com" || me.ID == 0 || me.CreatedAt.IsZero() {
		t.Errorf("me = %+v", me)
	}

	// After signing out, the old cookie is worthless too, not just deleted.
	old := *b.cookie
	b.want(204, "POST", "/api/auth/logout", "")
	if b.cookie.Value != "" || b.cookie.MaxAge > 0 || b.cookie.Expires.Year() != 1970 {
		t.Errorf("logout didn't clear the cookie: %+v", b.cookie)
	}
	b.cookie = &old
	b.want(401, "GET", "/api/auth/me", "")

	b.want(200, "POST", "/api/auth/login", ann)
	b.want(200, "GET", "/api/auth/me", "")
	b.cookie = nil
	b.want(204, "POST", "/api/auth/logout", "") // without a session
}

func TestLoginMistakes(t *testing.T) {
	b := newBrowser(t, emptyDB(t))
	b.want(201, "POST", "/api/auth/register", ann)
	b.cookie = nil

	wrongPassword := b.want(401, "POST", "/api/auth/login", `{"email": "ann@example.com", "password": "wrong horse"}`)
	unknownEmail := b.want(401, "POST", "/api/auth/login", `{"email": "bob@example.com", "password": "correct horse"}`)
	if wrongPassword.Body.String() != unknownEmail.Body.String() {
		t.Error("the answer tells which of the two was wrong")
	}
	if b.cookie != nil {
		t.Error("a failed login set a cookie")
	}

	b.want(200, "POST", "/api/auth/login", `{"email": " ANN@Example.com ", "password": "correct horse"}`)
	b.want(409, "POST", "/api/auth/register", `{"email": "Ann@example.com", "password": "another one"}`)
	b.want(200, "POST", "/api/auth/login", ann) // the old password still works
}

func TestRegisterChecksInput(t *testing.T) {
	b := newBrowser(t, emptyDB(t))
	for _, body := range []string{
		``, `{}`, `[]`, `email=ann@example.com`,
		`{"email": "", "password": "correct horse"}`,
		`{"email": "ann", "password": "correct horse"}`,
		`{"email": "Ann <ann@example.com>", "password": "correct horse"}`,
		`{"email": "ann@example.com\u0000", "password": "correct horse"}`,
		`{"email": "` + strings.Repeat("a", 250) + `@example.com", "password": "correct horse"}`,
		`{"email": "ann@example.com", "password": "1234567"}`,
		`{"email": "ann@example.com", "password": "` + strings.Repeat("a", 129) + `"}`,
		`{"email": "ann@example.com", "password": "` + strings.Repeat("a", 5000) + `"}`,
	} {
		b.want(400, "POST", "/api/auth/register", body)
	}
	b.want(201, "POST", "/api/auth/register", `{"email": "ann@example.com", "password": "éééééééé"}`)
}

func TestExpiredSession(t *testing.T) {
	tx := emptyDB(t)
	b := newBrowser(t, tx)
	b.want(201, "POST", "/api/auth/register", ann)
	if _, err := tx.Exec(context.Background(), `UPDATE identity.sessions SET expires_at = now() - interval '1 second'`); err != nil {
		t.Fatal(err)
	}
	b.want(401, "GET", "/api/auth/me", "")

	// The next login clears it.
	b.want(200, "POST", "/api/auth/login", ann)
	var n int
	if err := tx.QueryRow(context.Background(), `SELECT count(*) FROM identity.sessions`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("%d sessions, want only the new one", n)
	}
}

func TestCookieAndStorage(t *testing.T) {
	tx := emptyDB(t)
	b := newBrowser(t, tx)
	b.want(201, "POST", "/api/auth/register", ann)
	if c := b.cookie; !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode || c.Path != "/" {
		t.Errorf("cookie = %+v", c)
	}

	var passwordHash string
	var tokenStored bool
	err := tx.QueryRow(context.Background(), `
		SELECT password_hash, EXISTS (SELECT FROM identity.sessions WHERE token_hash = convert_to($1, 'UTF8'))
		FROM identity.users`, b.cookie.Value).Scan(&passwordHash, &tokenStored)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(passwordHash, "$argon2id$") || strings.Contains(passwordHash, "horse") {
		t.Errorf("stored password: %s", passwordHash)
	}
	if tokenStored {
		t.Error("the session token is stored as it is, not hashed")
	}
}

func TestPasswordHash(t *testing.T) {
	a, b := hashPassword("secret"), hashPassword("secret")
	if a == b {
		t.Error("the same password gave the same hash twice, so there is no salt")
	}
	for _, stored := range []string{"", "secret", "$argon2id$v=19$m=x$a$b", "$argon2id$v=19$m=8,t=1,p=1$!$!"} {
		if ok, err := checkPassword("secret", stored); ok || err == nil {
			t.Errorf("%q: got %v, %v; want an error", stored, ok, err)
		}
	}
	for password, want := range map[string]bool{"secret": true, "Secret": false, "": false} {
		if ok, err := checkPassword(password, a); ok != want || err != nil {
			t.Errorf("%q: got %v, %v; want %v", password, ok, err, want)
		}
	}
}
