package auth

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/Autornas/Eneba/backend/internal/httpx"
)

// SessionTTL is how long a session (and its cookie) lives. Fixed, not sliding.
const SessionTTL = 30 * 24 * time.Hour

// errInvalidCredentials is the only login error clients see: it never says whether the email
// exists or the password was wrong.
var errInvalidCredentials = httpx.Unauthorized("invalid email or password")

type Service struct {
	store  *Store
	hasher *Hasher
	now    func() time.Time
}

func NewService(store *Store, hasher *Hasher) *Service {
	return &Service{store: store, hasher: hasher, now: time.Now}
}

// Register creates the account and signs it in (returns a new session token).
func (s *Service) Register(ctx context.Context, email, password string) (User, string, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return User{}, "", err
	}
	if err := validatePassword(password); err != nil {
		return User{}, "", err
	}
	hash, err := s.hasher.Hash(password)
	if err != nil {
		return User{}, "", err
	}
	u, err := s.store.CreateUser(ctx, email, hash)
	if errors.Is(err, errEmailTaken) {
		// Telling the user is the normal sign-up UX; it does reveal that the address has an
		// account, which the per-IP rate limit makes expensive to abuse.
		return User{}, "", httpx.Conflict("an account with this email already exists")
	}
	if err != nil {
		return User{}, "", err
	}
	token, err := s.startSession(ctx, u.ID)
	return u, token, err
}

// Login checks the password and starts a new session. Unknown emails and wrong passwords give
// the same error after the same amount of bcrypt work.
func (s *Service) Login(ctx context.Context, email, password string) (User, string, error) {
	email, err := normalizeEmail(email)
	if err != nil || password == "" || len(password) > MaxPasswordBytes {
		s.hasher.BurnTime(password) // keep timing uniform even for malformed input
		return User{}, "", errInvalidCredentials
	}

	u, hash, err := s.store.UserByEmail(ctx, email)
	if errors.Is(err, errNotFound) {
		s.hasher.BurnTime(password)
		return User{}, "", errInvalidCredentials
	}
	if err != nil {
		return User{}, "", err
	}
	ok, err := s.hasher.Matches(hash, password)
	if err != nil {
		return User{}, "", err
	}
	if !ok {
		return User{}, "", errInvalidCredentials
	}

	if n, err := s.store.DeleteExpiredSessions(ctx); err != nil {
		slog.Warn("session cleanup failed", "err", err) // housekeeping must not block a login
	} else if n > 0 {
		slog.Info("expired sessions removed", "count", n)
	}
	token, err := s.startSession(ctx, u.ID)
	return u, token, err
}

func (s *Service) startSession(ctx context.Context, userID int64) (string, error) {
	token, err := newToken()
	if err != nil {
		return "", err
	}
	if err := s.store.CreateSession(ctx, userID, hashToken(token), s.now().Add(SessionTTL)); err != nil {
		return "", err
	}
	return token, nil
}

// Logout deletes the session server-side, so the cookie is useless even if it was copied.
func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return s.store.DeleteSession(ctx, hashToken(token))
}

// UserFromToken resolves a cookie value to its user (errNotFound for unknown/expired).
func (s *Service) UserFromToken(ctx context.Context, token string) (User, error) {
	if token == "" {
		return User{}, errNotFound
	}
	return s.store.UserBySession(ctx, hashToken(token))
}
