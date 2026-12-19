package homepage

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"marketplace/internal/platform/testdb"
)

// stub is a provider that does whatever the test says.
type stub func(ctx context.Context) (any, error)

func (s stub) Fetch(ctx context.Context, _ json.RawMessage) (any, error) { return s(ctx) }

var works = stub(func(context.Context) (any, error) { return "content", nil })

func withLayout(t *testing.T) pgx.Tx {
	t.Helper()
	tx := testdb.Begin(t)
	exec(t, tx, `
		TRUNCATE homepage.homepage_layout;
		INSERT INTO homepage.homepage_layout (id, position, block_type, title, enabled) VALUES
			(1, 30, 'a', 'Third', true), (2, 10, 'a', 'First', true),
			(3, 20, 'b', 'Second', true), (4, 5, 'a', 'Hidden', false);`)
	return tx
}

func exec(t *testing.T, tx pgx.Tx, sql string) {
	t.Helper()
	if _, err := tx.Exec(context.Background(), sql); err != nil {
		t.Fatal(err)
	}
}

// get calls GET /api/homepage and returns the titles of its blocks.
func get(t *testing.T, db DB, providers map[string]BlockProvider) []string {
	t.Helper()
	rec := httptest.NewRecorder()
	Handler(db, providers)(rec, httptest.NewRequest("GET", "/api/homepage", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}
	var body response
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return titles(body.Blocks)
}

func titles(blocks []Block) []string {
	out := []string{}
	for _, b := range blocks {
		out = append(out, b.Title)
	}
	return out
}

func check(t *testing.T, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("got blocks %q, want %q", got, want)
	}
}

// H1, H2 and H3: the layout table decides what is shown and in what order.
func TestLayoutDecidesTheBlocks(t *testing.T) {
	tx := withLayout(t)
	providers := map[string]BlockProvider{"a": works, "b": works}
	check(t, get(t, tx, providers), "First", "Second", "Third")

	exec(t, tx, `UPDATE homepage.homepage_layout SET enabled = false WHERE id = 3`)
	check(t, get(t, tx, providers), "First", "Third")

	exec(t, tx, `UPDATE homepage.homepage_layout SET position = 1 WHERE id = 1`)
	check(t, get(t, tx, providers), "Third", "First")
}

func TestEmptyLayoutIsAnEmptyList(t *testing.T) {
	tx := withLayout(t)
	exec(t, tx, `DELETE FROM homepage.homepage_layout`)
	rec := httptest.NewRecorder()
	Handler(tx, nil)(rec, httptest.NewRequest("GET", "/api/homepage", nil))
	if got := rec.Body.String(); got != `{"blocks":[]}`+"\n" {
		t.Errorf("body = %s", got)
	}
}

// H4: a block that fails in any way is left out and logged with its ID.
func TestFailingBlockIsLeftOut(t *testing.T) {
	var logs bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })

	providers := map[string]BlockProvider{
		"works":  works,
		"fails":  stub(func(context.Context) (any, error) { return nil, errors.New("no connection") }),
		"panics": stub(func(context.Context) (any, error) { panic("bug") }),
	}
	layout := []layoutRow{
		{ID: 11, Type: "works", Title: "One"}, {ID: 12, Type: "fails"}, {ID: 13, Type: "panics"},
		{ID: 14, Type: "unknown"}, {ID: 15, Type: "works", Title: "Two"},
	}
	check(t, titles(fetchBlocks(context.Background(), layout, providers)), "One", "Two")

	for _, want := range []string{"block_id=12", "block_id=13", "block_id=14", "no connection"} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("the log doesn't contain %q:\n%s", want, &logs)
		}
	}
}

// H5: blocks load at the same time, and one that hangs is given up on.
func TestSlowBlocks(t *testing.T) {
	slow := stub(func(context.Context) (any, error) {
		time.Sleep(BlockTimeout / 2)
		return "content", nil
	})
	stop := make(chan struct{})
	defer close(stop)
	hangs := stub(func(context.Context) (any, error) { <-stop; return nil, nil }) // doesn't even look at ctx

	layout := []layoutRow{
		{Type: "slow", Title: "One"}, {Type: "slow", Title: "Two"}, {Type: "slow", Title: "Three"},
		{Type: "hangs", Title: "Never"}, {Type: "hangs", Title: "Never"},
	}
	start := time.Now()
	blocks := fetchBlocks(context.Background(), layout, map[string]BlockProvider{"slow": slow, "hangs": hangs})
	took := time.Since(start)

	check(t, titles(blocks), "One", "Two", "Three")
	if max := BlockTimeout + 100*time.Millisecond; took > max {
		t.Errorf("took %v, want at most %v", took, max)
	}
}

type brokenDB struct{}

func (brokenDB) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, errors.New("secret connection details")
}

func TestLayoutErrorIsHidden(t *testing.T) {
	rec := httptest.NewRecorder()
	Handler(brokenDB{}, nil)(rec, httptest.NewRequest("GET", "/api/homepage", nil))
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "secret") {
		t.Errorf("got %d %s", rec.Code, rec.Body)
	}
}

func TestLimit(t *testing.T) {
	tests := []struct {
		config string
		want   int
		ok     bool
	}{
		{`{}`, defaultLimit, true}, {`{"limit": 3}`, 3, true}, {`{"limit": 24}`, 24, true},
		{`{"limit": 0}`, 0, false}, {`{"limit": 25}`, 0, false}, {`{"limit": "many"}`, 0, false},
	}
	for _, tt := range tests {
		got, err := Limit(json.RawMessage(tt.config))
		if got != tt.want || (err == nil) != tt.ok {
			t.Errorf("%s: got %d, %v", tt.config, got, err)
		}
	}
}
