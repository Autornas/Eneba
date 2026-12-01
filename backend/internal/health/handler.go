// Package health exposes two endpoints:
//
//   - GET /api/livez: "the process is up". No database. Render's health check (every ~5 s) and
//     the keep-warm cron use it, so they keep the Render instance awake WITHOUT waking Neon.
//   - GET /api/health: liveness plus a real database round-trip, for the status page and humans.
//
// Why the split: Neon's free plan has 100 compute-hours a month and suspends after 5 idle
// minutes. When Render's health check hit /api/health every 5 s, the database never idled and
// would have run ~730 h a month. A liveness check also shouldn't depend on the database: if
// Neon is down, restarting the API (what a failing health check makes Render do) won't help.
package health

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Autornas/Eneba/backend/internal/httpx"
)

type Handler struct {
	db      *pgxpool.Pool
	started time.Time
}

func NewHandler(db *pgxpool.Pool) *Handler {
	return &Handler{db: db, started: time.Now()}
}

type dbStatus struct {
	OK        bool   `json:"ok"`
	LatencyMS int64  `json:"latency_ms"`
	Version   string `json:"version,omitempty"`
	PgTrgm    bool   `json:"pg_trgm"`
	Error     string `json:"error,omitempty"`
}

type response struct {
	Status    string   `json:"status"` // "ok" | "degraded"
	UptimeSec int64    `json:"uptime_sec"`
	Time      string   `json:"time"`
	Database  dbStatus `json:"database"`
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	start := time.Now()
	var db dbStatus
	err := h.db.QueryRow(ctx, `
		SELECT current_setting('server_version'),
		       EXISTS (SELECT 1 FROM pg_extension WHERE extname = 'pg_trgm')`,
	).Scan(&db.Version, &db.PgTrgm)
	db.LatencyMS = time.Since(start).Milliseconds()

	resp := response{
		Status:    "ok",
		UptimeSec: int64(time.Since(h.started).Seconds()),
		Time:      time.Now().UTC().Format(time.RFC3339),
	}
	status := http.StatusOK
	if err != nil {
		db.Error = "database unreachable"
		resp.Status = "degraded"
		status = http.StatusServiceUnavailable
	} else {
		db.OK = true
	}
	resp.Database = db

	httpx.WriteJSON(w, status, resp)
}

type liveResponse struct {
	Status    string `json:"status"`
	UptimeSec int64  `json:"uptime_sec"`
}

// Live answers GET /api/livez without touching the database.
func (h *Handler) Live(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Cache-Control", "no-store") // a probe must reach the process, not a cache
	httpx.WriteJSON(w, http.StatusOK, liveResponse{Status: "ok", UptimeSec: int64(time.Since(h.started).Seconds())})
}
