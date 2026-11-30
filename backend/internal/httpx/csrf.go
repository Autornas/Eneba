package httpx

import (
	"mime"
	"net/http"
)

// RequireJSON rejects state-changing requests (POST/PUT/PATCH/DELETE) unless they are
// Content-Type: application/json, with 415 Unsupported Media Type.
//
// Why this blocks CSRF here: a cross-site attacker can make the victim's browser send a
// request with cookies only through "simple" requests — HTML forms and simple fetches — whose
// Content-Type can only be text/plain, multipart/form-data or application/x-www-form-urlencoded.
// Sending application/json cross-site needs a CORS preflight, and this API never answers
// preflights with Access-Control-Allow-* headers, so the browser stops it. On top of that the
// session cookie is SameSite=Lax, so it isn't attached to cross-site POSTs at all. Two
// independent layers; either alone would stop a classic form-post CSRF.
func RequireJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
			mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if err != nil || mt != "application/json" {
				WriteError(w, UnsupportedMediaType("requests must be sent as application/json"))
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
