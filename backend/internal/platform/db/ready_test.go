package db

import (
	"context"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"marketplace/internal/platform/testdb"
)

func TestReadyOpensConnections(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := Open(ctx, testdb.URL(t))
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	ready := NewReady(pool)

	if err := ready.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	if n := pool.Stat().IdleConns(); n != readyConns {
		t.Errorf("%d connections are open and free, want %d", n, readyConns)
	}

	// Many visitors at once must not block each other.
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if err := ready.Ping(ctx); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()

	// Connections that the database closed, as Neon does when it goes to sleep,
	// are replaced.
	var closed []*pgx.Conn
	var pids []uint32
	for _, conn := range pool.AcquireAllIdle(ctx) {
		closed = append(closed, conn.Conn())
		pids = append(pids, conn.Conn().PgConn().PID())
		conn.Release()
	}
	other, err := pgx.Connect(ctx, testdb.URL(t))
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close(ctx)
	if _, err := other.Exec(ctx, `SELECT pg_terminate_backend(pid) FROM unnest($1::int[]) AS pid`, pids); err != nil {
		t.Fatal(err)
	}
	time.Sleep(1100 * time.Millisecond) // the pool only checks connections that were idle for a second
	if err := ready.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	conns := pool.AcquireAllIdle(ctx)
	if len(conns) != readyConns {
		t.Errorf("%d connections are open and free, want %d", len(conns), readyConns)
	}
	for _, conn := range conns {
		if slices.Contains(closed, conn.Conn()) {
			t.Error("a closed connection is still in the pool")
		}
		if err := conn.Ping(ctx); err != nil {
			t.Error(err)
		}
		conn.Release()
	}
}

func TestReadyWithoutDatabase(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := Open(ctx, "postgres://nobody@localhost:1/none?sslmode=disable") // nothing listens there
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := NewReady(pool).Ping(ctx); err == nil {
		t.Error("want an error")
	}
}
