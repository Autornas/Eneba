package httpx

import (
	"net/http/httptest"
	"testing"
	"time"
)

func TestClientIP(t *testing.T) {
	cases := []struct {
		name string
		xff  []string
		hops int
		want string
	}{
		{"no proxies: TCP peer", []string{"203.0.113.9"}, 0, "192.0.2.1"},
		{"production chain (4 entries, measured): client is 4th from right", []string{"198.51.100.4, 10.0.0.1, 10.0.0.2, 10.0.0.5"}, 4, "198.51.100.4"},
		{"2 trusted hops: client is 2nd from right", []string{"198.51.100.4, 10.0.0.5"}, 2, "198.51.100.4"},
		{"spoofed leftmost entry is ignored", []string{"6.6.6.6, 198.51.100.4, 10.0.0.5"}, 2, "198.51.100.4"},
		{"multiple header lines are joined", []string{"6.6.6.6", "198.51.100.4, 10.0.0.5"}, 2, "198.51.100.4"},
		{"fewer entries than hops: fall back to peer", []string{"10.0.0.5"}, 2, "192.0.2.1"},
	}
	for _, tc := range cases {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = "192.0.2.1:5555"
		for _, h := range tc.xff {
			r.Header.Add("X-Forwarded-For", h)
		}
		if got := ClientIP(r, tc.hops); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestRateLimiterWindow(t *testing.T) {
	now := time.Unix(0, 0)
	l := NewRateLimiter(2, time.Minute)
	l.now = func() time.Time { return now }

	for i, want := range []bool{true, true, false} {
		if ok, _ := l.Allow("ip"); ok != want {
			t.Fatalf("hit %d: %v", i+1, ok)
		}
	}
	if ok, _ := l.Allow("other-ip"); !ok {
		t.Error("separate keys must have separate counters")
	}
	now = now.Add(time.Minute) // next window
	if ok, _ := l.Allow("ip"); !ok {
		t.Error("counter should reset after the window")
	}
}
