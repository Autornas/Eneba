package httpx

import (
	"fmt"
	"net/http"
	"time"
)

// CachePublic marks a successful response as cacheable by the browser for d.
//
// Use it only on responses that are the same for every visitor (no per-user data, no
// Set-Cookie): "public" allows shared caches too. Call it just before writing a 2xx body,
// never on errors, so a failure is not remembered for a minute.
func CachePublic(w http.ResponseWriter, d time.Duration) {
	w.Header().Set("Cache-Control", fmt.Sprintf("public, max-age=%d", int(d.Seconds())))
}
