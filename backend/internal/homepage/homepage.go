// Package homepage builds the homepage out of blocks. Which blocks there are,
// and in what order, is in its layout table. What is in a block comes from that
// block's provider, so this package knows nothing about banners or products.
package homepage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"marketplace/internal/platform/httpx"
)

// BlockTimeout is how long one block may take before it is left out.
const BlockTimeout = 300 * time.Millisecond

// BlockProvider loads the content of one type of block. The config comes from
// the block's row in the layout.
//
// Today every provider is a module in this program. One that calls another
// service over HTTP would fit the same interface.
type BlockProvider interface {
	Fetch(ctx context.Context, config json.RawMessage) (any, error)
}

// DB is what homepage needs from the database.
type DB interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// Block is one part of the homepage, as the frontend gets it. Type tells the
// frontend how to draw Data.
type Block struct {
	ID    int64  `json:"id"`
	Type  string `json:"type"`
	Title string `json:"title"`
	Data  any    `json:"data"`
}

type response struct {
	Blocks []Block `json:"blocks"`
}

// Handler serves GET /api/homepage. The providers are listed by block type.
func Handler(db DB, providers map[string]BlockProvider) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		layout, err := loadLayout(r.Context(), db)
		if err != nil {
			slog.Error("homepage", "err", err, "request_id", httpx.RequestIDFrom(r.Context()))
			httpx.WriteError(w, http.StatusInternalServerError, "internal", "could not load the homepage")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, response{Blocks: fetchBlocks(r.Context(), layout, providers)})
	}
}

// layoutRow is a block that still has to be filled.
type layoutRow struct {
	ID     int64
	Type   string
	Title  string
	Config json.RawMessage
}

const layoutSQL = `
SELECT id, block_type, title, config
FROM homepage.homepage_layout
WHERE enabled
ORDER BY position, id`

func loadLayout(ctx context.Context, db DB) ([]layoutRow, error) {
	rows, err := db.Query(ctx, layoutSQL)
	if err != nil {
		return nil, fmt.Errorf("query layout: %w", err)
	}
	layout, err := pgx.CollectRows(rows, pgx.RowToStructByPos[layoutRow])
	if err != nil {
		return nil, fmt.Errorf("read layout: %w", err)
	}
	return layout, nil
}

// fetchBlocks fills all blocks at the same time and returns them in the order
// of the layout. A block that fails is logged and left out, so the rest of the
// page still works.
func fetchBlocks(ctx context.Context, layout []layoutRow, providers map[string]BlockProvider) []Block {
	data := make([]any, len(layout)) // each goroutine writes only its own place
	var wg sync.WaitGroup
	for i, row := range layout {
		wg.Go(func() {
			var err error
			if data[i], err = fetchBlock(ctx, providers[row.Type], row.Config); err != nil {
				slog.Error("homepage block left out", "err", err, "block_id", row.ID, "block_type", row.Type,
					"request_id", httpx.RequestIDFrom(ctx))
			}
		})
	}
	wg.Wait()

	blocks := []Block{}
	for i, row := range layout {
		if data[i] != nil {
			blocks = append(blocks, Block{ID: row.ID, Type: row.Type, Title: row.Title, Data: data[i]})
		}
	}
	return blocks
}

// fetchBlock calls a provider and waits no longer than BlockTimeout.
func fetchBlock(ctx context.Context, provider BlockProvider, config json.RawMessage) (any, error) {
	if provider == nil {
		return nil, errors.New("no provider for this block type")
	}
	ctx, cancel := context.WithTimeout(ctx, BlockTimeout)
	defer cancel()

	type result struct {
		data any
		err  error
	}
	// The provider runs on its own, so we can stop waiting even if it ignores
	// ctx. There is room for one result in the channel, so that a provider that
	// finishes too late can still deliver it and end.
	done := make(chan result, 1)
	go func() {
		defer func() {
			// A panic in a goroutine would stop the whole server, not just this request.
			if p := recover(); p != nil {
				done <- result{err: fmt.Errorf("panic: %v", p)}
			}
		}()
		data, err := provider.Fetch(ctx, config)
		done <- result{data, err}
	}()

	select {
	case r := <-done:
		if r.err != nil {
			return nil, r.err
		}
		return r.data, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

const (
	defaultLimit = 8
	maxLimit     = 24
)

// Limit reads how many items a block shows from its config: {"limit": 8}.
// Providers share it.
func Limit(config json.RawMessage) (int, error) {
	c := struct{ Limit int }{Limit: defaultLimit}
	if err := json.Unmarshal(config, &c); err != nil {
		return 0, fmt.Errorf("read config: %w", err)
	}
	if c.Limit < 1 || c.Limit > maxLimit {
		return 0, fmt.Errorf("limit is %d, but must be 1 to %d", c.Limit, maxLimit)
	}
	return c.Limit, nil
}
