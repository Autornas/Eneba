package httpx

import (
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ClientIP returns the caller's IP for rate limiting.
//
// Chain in production: browser -> Vercel (rewrite proxy) -> Render's load balancer -> our app.
// Each proxy appends the address it received the request from to X-Forwarded-For, so the
// rightmost entries were written by proxies we trust, and anything further left could have been
// sent by the client itself (spoofed). With trustedHops proxies in front, the client is the
// entry trustedHops places from the right. With 0 (local dev, tests) we use the TCP peer.
//
// Limits: the hop count must match the real deployment (wrong count = wrong IP: either a proxy's
// IP, so everyone shares one bucket, or a spoofable one); many users behind one NAT share a
// bucket; IPv6 users can rotate addresses within their prefix.
func ClientIP(r *http.Request, trustedHops int) string {
	if trustedHops > 0 {
		var parts []string
		for _, h := range r.Header.Values("X-Forwarded-For") {
			for _, p := range strings.Split(h, ",") {
				if p = strings.TrimSpace(p); p != "" {
					parts = append(parts, p)
				}
			}
		}
		if i := len(parts) - trustedHops; i >= 0 && i < len(parts) {
			return parts[i]
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// RateLimiter is a fixed-window counter per key, in memory. Good enough for a single instance;
// several instances would each count separately (then use Redis or the database instead), and a
// restart resets all counters.
type RateLimiter struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	hits   map[string]*windowCount
	now    func() time.Time
}

type windowCount struct {
	start time.Time
	n     int
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{limit: limit, window: window, hits: map[string]*windowCount{}, now: time.Now}
}

// Allow records a hit for key and reports whether it's within the limit, plus the time until
// the window resets.
func (l *RateLimiter) Allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if len(l.hits) > 10_000 { // bound memory: drop finished windows
		for k, c := range l.hits {
			if now.Sub(c.start) >= l.window {
				delete(l.hits, k)
			}
		}
	}
	c, ok := l.hits[key]
	if !ok || now.Sub(c.start) >= l.window {
		c = &windowCount{start: now}
		l.hits[key] = c
	}
	c.n++
	return c.n <= l.limit, c.start.Add(l.window).Sub(now)
}

// Middleware limits requests per client IP; over the limit it answers 429 with Retry-After.
func (l *RateLimiter) Middleware(trustedHops int) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ok, retry := l.Allow(ClientIP(r, trustedHops))
			if !ok {
				w.Header().Set("Retry-After", strconv.Itoa(int(retry.Seconds())+1))
				WriteError(w, TooManyRequests("too many attempts, try again in a minute"))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
