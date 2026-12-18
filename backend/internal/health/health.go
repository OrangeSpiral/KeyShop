// Package health serves GET /api/health.
//
// It always answers 200 while the process is up, so Render's health check
// passes even if the database is briefly unreachable (e.g. Neon waking up).
// The "db" field tells the frontend whether data requests will work yet.
package health

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"marketplace/internal/platform/httpx"
)

// Pinger is the one thing health needs from the database.
// *pgxpool.Pool satisfies it; tests use a fake.
type Pinger interface {
	Ping(ctx context.Context) error
}

type Response struct {
	Status string `json:"status"` // always "ok" if you got a response
	DB     string `json:"db"`     // "ok" or "unavailable"
}

// Handler returns the health endpoint. dbTimeout caps how long the DB ping may take.
func Handler(db Pinger, dbTimeout time.Duration) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), dbTimeout)
		defer cancel()

		resp := Response{Status: "ok", DB: "ok"}
		if err := db.Ping(ctx); err != nil {
			resp.DB = "unavailable"
			slog.Warn("health: database ping failed", "err", err)
		}
		w.Header().Set("Cache-Control", "no-store")
		httpx.WriteJSON(w, http.StatusOK, resp)
	}
}
