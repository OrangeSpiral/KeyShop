package db

import (
	"context"
	"fmt"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
)

// readyConns is one connection for each block of the homepage, because the
// blocks load at the same time.
const readyConns = 3

// Ready is the health check's view of the database. Its Ping succeeds once
// readyConns connections are open.
//
// Opening a connection to Neon takes a while, above all when it was asleep. A
// homepage block has only 300 ms, so if it had to open one first, it could be
// too late and be left out. The frontend loads nothing until the health check
// says the database is ready, so this is the moment to open them.
type Ready struct {
	pool *pgxpool.Pool
	mu   sync.Mutex
}

func NewReady(pool *pgxpool.Pool) *Ready { return &Ready{pool: pool} }

// Ping takes readyConns connections from the pool at once, which makes the pool
// open the ones it doesn't have yet. It also replaces connections that Neon
// closed while it slept: the pool checks an idle connection before handing it out.
func (r *Ready) Ping(ctx context.Context) error {
	// One at a time: several Pings could otherwise each hold a part of the pool
	// and wait for each other.
	r.mu.Lock()
	defer r.mu.Unlock()

	conns := make([]*pgxpool.Conn, readyConns)
	errs := make([]error, readyConns)
	var wg sync.WaitGroup
	for i := range readyConns {
		wg.Go(func() { conns[i], errs[i] = r.pool.Acquire(ctx) })
	}
	wg.Wait() // only give them back when we have all of them, or we'd get the same one again

	for _, conn := range conns {
		if conn != nil {
			conn.Release()
		}
	}
	for _, err := range errs {
		if err != nil {
			return fmt.Errorf("open connections: %w", err)
		}
	}
	return nil
}
