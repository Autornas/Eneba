package health

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// /api/livez must answer without a database: the handler has none here (nil pool), so any
// query would panic. That is the point of the endpoint (Neon can sleep while Render probes it).
func TestLiveNeedsNoDatabase(t *testing.T) {
	h := NewHandler(nil)
	rec := httptest.NewRecorder()
	h.Live(rec, httptest.NewRequest(http.MethodGet, "/api/livez", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var body struct {
		Status    string `json:"status"`
		UptimeSec int64  `json:"uptime_sec"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Status != "ok" || body.UptimeSec < 0 {
		t.Fatalf("body %s (%v)", rec.Body, err)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", cc)
	}
}
