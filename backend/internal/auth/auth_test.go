package auth_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"github.com/Autornas/Eneba/backend/internal/auth"
	"github.com/Autornas/Eneba/backend/internal/database/dbtest"
	"github.com/Autornas/Eneba/backend/internal/httpx"
)

// newAPI builds the /api router like production (RequireJSON + LoadUser), with a fast bcrypt
// cost and a configurable rate limit.
func newAPI(t *testing.T, pool *pgxpool.Pool, ratePerMin int) http.Handler {
	t.Helper()
	svc := auth.NewService(auth.NewStore(pool), auth.NewHasher(bcrypt.MinCost))
	h := auth.NewHandler(svc, true, httpx.NewRateLimiter(ratePerMin, time.Minute), 0)
	r := chi.NewRouter()
	r.Route("/api", func(r chi.Router) {
		r.Use(httpx.RequireJSON)
		r.Use(auth.LoadUser(svc))
		h.Register(r)
	})
	return r
}

type call struct {
	status int
	body   string
	cookie *http.Cookie // the session cookie set by the response, if any
}

func do(t *testing.T, api http.Handler, method, path, body string, cookie *http.Cookie, contentType string) call {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	api.ServeHTTP(rec, req)
	var c *http.Cookie
	for _, ck := range rec.Result().Cookies() {
		if ck.Name == auth.CookieName {
			c = ck
		}
	}
	return call{status: rec.Code, body: rec.Body.String(), cookie: c}
}

func post(t *testing.T, api http.Handler, path string, v any, cookie *http.Cookie) call {
	t.Helper()
	b, _ := json.Marshal(v)
	return do(t, api, http.MethodPost, path, string(b), cookie, "application/json")
}

func creds(email, pw string) map[string]string {
	return map[string]string{"email": email, "password": pw}
}

func TestAuthFlow(t *testing.T) {
	pool := dbtest.New(t)
	api := newAPI(t, pool, 1000)

	t.Run("register -> me -> logout -> me is 401", func(t *testing.T) {
		reg := post(t, api, "/api/auth/register", creds("Ann@Example.com", "correct horse"), nil)
		if reg.status != http.StatusCreated || reg.cookie == nil {
			t.Fatalf("register: %d %s (cookie %v)", reg.status, reg.body, reg.cookie)
		}
		if strings.Contains(reg.body, "password") || strings.Contains(reg.body, reg.cookie.Value) {
			t.Fatalf("register response leaks the hash or token: %s", reg.body)
		}

		me := do(t, api, http.MethodGet, "/api/auth/me", "", reg.cookie, "")
		if me.status != http.StatusOK || !strings.Contains(me.body, `"email":"Ann@Example.com"`) {
			t.Fatalf("me: %d %s", me.status, me.body)
		}

		out := post(t, api, "/api/auth/logout", struct{}{}, reg.cookie)
		if out.status != http.StatusNoContent || out.cookie == nil || out.cookie.MaxAge >= 0 {
			t.Fatalf("logout: %d, cookie %+v (want deletion)", out.status, out.cookie)
		}
		// The old cookie value is now useless: the session row is gone server-side.
		if me := do(t, api, http.MethodGet, "/api/auth/me", "", reg.cookie, ""); !signedOut(me) {
			t.Fatalf("me after logout: %d %s", me.status, me.body)
		}
	})

	t.Run("cookie flags", func(t *testing.T) {
		c := post(t, api, "/api/auth/register", creds("flags@example.com", "password123"), nil).cookie
		if c == nil {
			t.Fatal("no cookie")
		}
		if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode || c.Path != "/" {
			t.Errorf("flags: HttpOnly=%v Secure=%v SameSite=%v Path=%q", c.HttpOnly, c.Secure, c.SameSite, c.Path)
		}
		if c.MaxAge != int(auth.SessionTTL/time.Second) {
			t.Errorf("MaxAge = %d, want %d (30 days)", c.MaxAge, int(auth.SessionTTL/time.Second))
		}
		if len(c.Value) < 43 { // 32 random bytes, base64url without padding
			t.Errorf("token too short: %d chars", len(c.Value))
		}
	})

	t.Run("the database stores only the token's hash", func(t *testing.T) {
		c := post(t, api, "/api/auth/register", creds("hash@example.com", "password123"), nil).cookie
		var stored []byte
		if err := pool.QueryRow(context.Background(), `
			SELECT s.token_hash FROM sessions s JOIN users u ON u.id = s.user_id
			WHERE u.email = 'hash@example.com'`).Scan(&stored); err != nil {
			t.Fatal(err)
		}
		want := sha256.Sum256([]byte(c.Value))
		if !bytes.Equal(stored, want[:]) {
			t.Error("stored value is not SHA-256(token)")
		}
		if bytes.Contains(stored, []byte(c.Value)) {
			t.Error("raw token found in the sessions table")
		}
	})

	t.Run("duplicate email is 409, case-insensitively", func(t *testing.T) {
		post(t, api, "/api/auth/register", creds("dup@example.com", "password123"), nil)
		again := post(t, api, "/api/auth/register", creds("DUP@example.com", "password456"), nil)
		if again.status != http.StatusConflict {
			t.Errorf("duplicate: %d %s", again.status, again.body)
		}
	})

	t.Run("validation errors are 400", func(t *testing.T) {
		for _, c := range []map[string]string{
			creds("not-an-email", "password123"),
			creds("", "password123"),
			creds("a@b", "password123"), // no dot in the domain
			creds("short@example.com", "1234567"),
			creds("long@example.com", strings.Repeat("x", 73)), // over bcrypt's 72 bytes
			creds("utf8@example.com", strings.Repeat("ą", 37)), // 37 chars but 74 bytes
		} {
			if r := post(t, api, "/api/auth/register", c, nil); r.status != http.StatusBadRequest {
				t.Errorf("%v: %d %s", c, r.status, r.body)
			}
		}
		if r := do(t, api, http.MethodPost, "/api/auth/register", "{not json", nil, "application/json"); r.status != http.StatusBadRequest {
			t.Errorf("bad JSON: %d", r.status)
		}
	})

	t.Run("login: right password works, wrong password and unknown email look the same", func(t *testing.T) {
		post(t, api, "/api/auth/register", creds("login@example.com", "right password"), nil)

		ok := post(t, api, "/api/auth/login", creds("LOGIN@example.com", "right password"), nil)
		if ok.status != http.StatusOK || ok.cookie == nil {
			t.Fatalf("login: %d %s", ok.status, ok.body)
		}
		wrong := post(t, api, "/api/auth/login", creds("login@example.com", "wrong password"), nil)
		unknown := post(t, api, "/api/auth/login", creds("nobody@example.com", "right password"), nil)
		for name, r := range map[string]call{"wrong password": wrong, "unknown email": unknown} {
			if r.status != http.StatusUnauthorized || !strings.Contains(r.body, "invalid email or password") || r.cookie != nil {
				t.Errorf("%s: %d %s", name, r.status, r.body)
			}
		}
		if wrong.body != unknown.body {
			t.Errorf("error bodies differ: %q vs %q", wrong.body, unknown.body)
		}
	})

	t.Run("expired session is 401 and is cleaned up on the next login", func(t *testing.T) {
		c := post(t, api, "/api/auth/register", creds("old@example.com", "password123"), nil).cookie
		ctx := context.Background()
		if _, err := pool.Exec(ctx, `UPDATE sessions SET expires_at = now() - interval '1 second'
		                             WHERE user_id = (SELECT id FROM users WHERE email = 'old@example.com')`); err != nil {
			t.Fatal(err)
		}
		if me := do(t, api, http.MethodGet, "/api/auth/me", "", c, ""); !signedOut(me) {
			t.Fatalf("expired session: %d %s", me.status, me.body)
		}
		post(t, api, "/api/auth/login", creds("old@example.com", "password123"), nil)
		var expired int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM sessions WHERE expires_at <= now()`).Scan(&expired); err != nil {
			t.Fatal(err)
		}
		if expired != 0 {
			t.Errorf("%d expired sessions left after login", expired)
		}
	})

	t.Run("garbage cookie is treated as signed out", func(t *testing.T) {
		me := do(t, api, http.MethodGet, "/api/auth/me", "", &http.Cookie{Name: auth.CookieName, Value: "forged"}, "")
		if !signedOut(me) {
			t.Errorf("forged cookie: %d %s", me.status, me.body)
		}
	})

	t.Run("non-JSON POSTs are 415 (CSRF guard)", func(t *testing.T) {
		form := "email=a%40b.com&password=password123"
		for _, ct := range []string{"application/x-www-form-urlencoded", "text/plain", "multipart/form-data; boundary=x", ""} {
			r := do(t, api, http.MethodPost, "/api/auth/login", form, nil, ct)
			if r.status != http.StatusUnsupportedMediaType {
				t.Errorf("Content-Type %q: %d", ct, r.status)
			}
		}
		// Parameters on the JSON media type are fine.
		b, _ := json.Marshal(creds("x@example.com", "password123"))
		if r := do(t, api, http.MethodPost, "/api/auth/login", string(b), nil, "application/json; charset=utf-8"); r.status == http.StatusUnsupportedMediaType {
			t.Error("application/json; charset=utf-8 rejected")
		}
	})
}

func TestAuthRateLimit(t *testing.T) {
	pool := dbtest.New(t)
	api := newAPI(t, pool, 3)
	body, _ := json.Marshal(creds("nobody@example.com", "whatever123"))

	for i := 1; i <= 3; i++ {
		if r := do(t, api, http.MethodPost, "/api/auth/login", string(body), nil, "application/json"); r.status != http.StatusUnauthorized {
			t.Fatalf("attempt %d: %d", i, r.status)
		}
	}
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	api.ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("4th attempt: %d, Retry-After %q", rec.Code, rec.Header().Get("Retry-After"))
	}
	// With 0 trusted hops a forged X-Forwarded-For doesn't give a fresh bucket.
	req = httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Forwarded-For", "203.0.113.7")
	rec = httptest.NewRecorder()
	api.ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests {
		t.Errorf("spoofed X-Forwarded-For bypassed the limit: %d", rec.Code)
	}
	// /me isn't rate limited.
	if r := do(t, api, http.MethodGet, "/api/auth/me", "", nil, ""); !signedOut(r) {
		t.Errorf("me: %d %s", r.status, r.body)
	}
}

// signedOut: GET /api/auth/me answered "nobody is signed in" (200 with a null user).
func signedOut(c call) bool {
	return c.status == http.StatusOK && strings.Contains(c.body, `"user":null`)
}
