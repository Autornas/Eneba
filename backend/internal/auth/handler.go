package auth

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/Autornas/Eneba/backend/internal/httpx"
)

// CookieName is the session cookie. Its value is the raw token; it is never logged.
const CookieName = "session"

type Handler struct {
	svc          *Service
	cookieSecure bool
	limiter      *httpx.RateLimiter
	trustedHops  int
}

func NewHandler(svc *Service, cookieSecure bool, limiter *httpx.RateLimiter, trustedHops int) *Handler {
	return &Handler{svc: svc, cookieSecure: cookieSecure, limiter: limiter, trustedHops: trustedHops}
}

// Register mounts /auth/* on the /api router.
func (h *Handler) Register(r chi.Router) {
	r.Route("/auth", func(r chi.Router) {
		r.With(h.limiter.Middleware(h.trustedHops)).Post("/register", h.register)
		r.With(h.limiter.Middleware(h.trustedHops)).Post("/login", h.login)
		r.Post("/logout", h.logout)
		r.Get("/me", h.me) // 200 for everyone: {"user": null} when signed out
	})
}

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type userResponse struct {
	User User `json:"user"`
}

func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if err := httpx.ReadJSON(w, r, &in); err != nil {
		httpx.WriteError(w, err)
		return
	}
	u, token, err := h.svc.Register(r.Context(), in.Email, in.Password)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	h.setCookie(w, token)
	httpx.WriteJSON(w, http.StatusCreated, userResponse{User: u})
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if err := httpx.ReadJSON(w, r, &in); err != nil {
		httpx.WriteError(w, err)
		return
	}
	u, token, err := h.svc.Login(r.Context(), in.Email, in.Password)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	h.setCookie(w, token)
	httpx.WriteJSON(w, http.StatusOK, userResponse{User: u})
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(CookieName); err == nil {
		if err := h.svc.Logout(r.Context(), c.Value); err != nil {
			httpx.WriteError(w, err)
			return
		}
	}
	h.clearCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

// me answers "who is signed in?". Being signed out is a normal answer, not an error, so it is a
// 200 with "user": null rather than a 401: every first visit asks, and a 401 there showed up as
// a red network error in the browser console (and in Lighthouse's best-practices audit).
func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	res := meResponse{}
	if u, ok := UserFrom(r.Context()); ok {
		res.User = &u
	}
	httpx.WriteJSON(w, http.StatusOK, res)
}

type meResponse struct {
	User *User `json:"user"` // null when signed out
}

// setCookie: HttpOnly (JavaScript can't read it, so XSS can't steal it), Secure (HTTPS only;
// off for local http via COOKIE_SECURE=false), SameSite=Lax (not sent on cross-site POSTs),
// Path=/ (whole site; the API is same-origin under /api), and a Max-Age matching the session.
func (h *Handler) setCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(SessionTTL / time.Second),
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *Handler) clearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

type ctxKey struct{}

// LoadUser reads the session cookie and, if it is valid, puts the user in the request context.
// It never rejects a request: anonymous users simply have no user in the context.
func LoadUser(svc *Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, err := r.Cookie(CookieName)
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}
			u, err := svc.UserFromToken(r.Context(), c.Value)
			if err != nil {
				if !errors.Is(err, errNotFound) {
					httpx.WriteError(w, err) // database down etc.
					return
				}
				next.ServeHTTP(w, r) // unknown or expired session: treat as anonymous
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, u)))
		})
	}
}

// UserFrom returns the signed-in user put there by LoadUser.
func UserFrom(ctx context.Context) (User, bool) {
	u, ok := ctx.Value(ctxKey{}).(User)
	return u, ok
}

// RequireAuth answers 401 when no user is signed in. Use it on protected routes.
func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := UserFrom(r.Context()); !ok {
			httpx.WriteError(w, httpx.Unauthorized("sign in required"))
			return
		}
		next.ServeHTTP(w, r)
	})
}
