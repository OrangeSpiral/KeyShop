package health

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type fakePinger func(ctx context.Context) error

func (f fakePinger) Ping(ctx context.Context) error { return f(ctx) }

func TestHealth(t *testing.T) {
	tests := []struct {
		name   string
		pinger fakePinger
		wantDB string
	}{
		{"db up", func(context.Context) error { return nil }, "ok"},
		{"db error", func(context.Context) error { return errors.New("refused") }, "unavailable"},
		{"db hangs past timeout", func(ctx context.Context) error {
			<-ctx.Done() // a ping that only returns when the deadline hits
			return ctx.Err()
		}, "unavailable"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Now()
			rec := httptest.NewRecorder()
			Handler(tt.pinger, 50*time.Millisecond)(rec, httptest.NewRequest("GET", "/api/health", nil))

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200 (health stays 200 even when the DB is down)", rec.Code)
			}
			var got Response
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if got.Status != "ok" || got.DB != tt.wantDB {
				t.Errorf("got %+v, want status=ok db=%s", got, tt.wantDB)
			}
			if time.Since(start) > time.Second {
				t.Errorf("handler took %v; the DB timeout was not applied", time.Since(start))
			}
		})
	}
}
