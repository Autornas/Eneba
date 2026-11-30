package auth

import (
	"errors"
	"net/mail"
	"strings"
	"sync"

	"golang.org/x/crypto/bcrypt"

	"github.com/Autornas/Eneba/backend/internal/httpx"
)

const (
	MinPasswordBytes = 8
	// bcrypt only looks at the first 72 bytes of a password: anything after that is ignored, so
	// "<72 bytes>A" and "<72 bytes>B" would hash the same. Rather than silently accept a longer
	// password that's effectively truncated, we reject it. 72 *bytes*, not characters: "ą" is
	// 2 bytes in UTF-8, so the limit is checked on len([]byte(pw)).
	MaxPasswordBytes = 72
	maxEmailLen      = 254
)

// normalizeEmail trims spaces and checks the format. The original casing is kept for display;
// uniqueness and lookups are case-insensitive in the database (lower(email) index).
func normalizeEmail(raw string) (string, error) {
	email := strings.TrimSpace(raw)
	if email == "" {
		return "", httpx.BadRequest("email is required")
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || len(email) > maxEmailLen || !strings.Contains(email[strings.LastIndex(email, "@"):], ".") {
		return "", httpx.BadRequest("enter a valid email address")
	}
	return email, nil
}

func validatePassword(pw string) error {
	switch n := len(pw); {
	case n < MinPasswordBytes:
		return httpx.BadRequest("password must be at least %d characters", MinPasswordBytes)
	case n > MaxPasswordBytes:
		return httpx.BadRequest("password must be at most %d bytes (bcrypt ignores anything longer)", MaxPasswordBytes)
	}
	return nil
}

// Hasher wraps bcrypt with a configurable cost and a dummy hash for timing-safe logins.
type Hasher struct {
	cost      int
	dummyOnce sync.Once
	dummy     []byte
}

func NewHasher(cost int) *Hasher { return &Hasher{cost: cost} }

func (h *Hasher) Hash(pw string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(pw), h.cost)
	return string(b), err
}

// Matches reports whether pw matches hash. Only a mismatch returns false with a nil error.
func (h *Hasher) Matches(hash, pw string) (bool, error) {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw))
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return false, nil
	}
	return err == nil, err
}

// BurnTime runs one bcrypt comparison against a dummy hash of the same cost. Login calls it for
// unknown emails so they take as long as a wrong password: otherwise a fast "no such user" vs a
// slow "wrong password" response would tell an attacker which emails have accounts.
func (h *Hasher) BurnTime(pw string) {
	h.dummyOnce.Do(func() {
		h.dummy, _ = bcrypt.GenerateFromPassword([]byte("dummy password for timing"), h.cost)
	})
	_ = bcrypt.CompareHashAndPassword(h.dummy, []byte(pw))
}
