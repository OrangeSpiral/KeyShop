package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"

	"marketplace/internal/platform/testdb"
)

// Four products: two released games, one gift card with no release date, and
// one game whose only offer is inactive.
const fixtureSQL = `
TRUNCATE catalog.offers, catalog.products, catalog.sellers;
INSERT INTO catalog.sellers (id, name, rating, sales_count, joined_at) VALUES
	(1, 'A', 4.5, 10, now()), (2, 'B', 4.0, 20, now()), (3, 'C', 3.9, 30, now());
INSERT INTO catalog.products (id, slug, title, platform, region, type, release_date) VALUES
	(1, 'old-game', 'Old Game', 'steam', 'global', 'game', '2015-01-01'),
	(2, 'new-game', 'New Game', 'xbox', 'eu', 'game', '2025-01-01'),
	(3, 'gift-card', 'Gift Card', 'psn', 'na', 'gift_card', NULL),
	(4, 'not-for-sale', 'Not For Sale', 'steam', 'global', 'game', '2026-01-01');
INSERT INTO catalog.offers (product_id, seller_id, price_cents, is_active) VALUES
	(1, 1, 900, true), (1, 2, 750, true), (1, 3, 100, false),
	(2, 1, 5000, true),
	(3, 2, 2000, true),
	(4, 3, 1000, false);`

func withFixture(t *testing.T) pgx.Tx {
	t.Helper()
	tx := testdb.Begin(t)
	if _, err := tx.Exec(context.Background(), fixtureSQL); err != nil {
		t.Fatalf("insert fixture: %v", err)
	}
	return tx
}

func slugs(products []Product) []string {
	out := []string{}
	for _, p := range products {
		out = append(out, p.Slug)
	}
	return out
}

func TestNewest(t *testing.T) {
	tx := withFixture(t)
	tests := []struct {
		name  string
		limit int
		want  []string
	}{
		// not-for-sale is the newest, but nobody has an active offer for it.
		{"newest first, undated last, inactive left out", 10, []string{"new-game", "old-game", "gift-card"}},
		{"limit", 1, []string{"new-game"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Newest(context.Background(), tx, tt.limit)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(slugs(got), tt.want) {
				t.Errorf("got %v, want %v", slugs(got), tt.want)
			}
		})
	}
}

func TestNewestUsesOnlyActiveOffersForPrice(t *testing.T) {
	products, err := Newest(context.Background(), withFixture(t), 10)
	if err != nil {
		t.Fatal(err)
	}
	// The 100-cent offer is cheaper but inactive, so it must not count.
	want := Product{ID: 1, Slug: "old-game", Title: "Old Game", Platform: "steam", Region: "global",
		Type: "game", MinPriceCents: 750, Currency: "EUR", OffersCount: 2}
	if products[1] != want {
		t.Errorf("got  %+v\nwant %+v", products[1], want)
	}
}

func TestListHandler(t *testing.T) {
	rec := httptest.NewRecorder()
	ListHandler(withFixture(t))(rec, httptest.NewRequest("GET", "/api/products", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var got listResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Total != 3 || len(got.Items) != 3 {
		t.Errorf("total = %d, items = %d; want 3 and 3", got.Total, len(got.Items))
	}
}

func TestListHandlerEmptyCatalog(t *testing.T) {
	tx := testdb.Begin(t)
	if _, err := tx.Exec(context.Background(), `TRUNCATE catalog.offers, catalog.products, catalog.sellers`); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	ListHandler(tx)(rec, httptest.NewRequest("GET", "/api/products", nil))

	if got, want := rec.Body.String(), `{"items":[],"total":0}`+"\n"; got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

// brokenDB fails every query, like a database that is down.
type brokenDB struct{}

func (brokenDB) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, errors.New("secret connection details")
}
func (brokenDB) QueryRow(context.Context, string, ...any) pgx.Row { return nil }

func TestListHandlerHidesDatabaseErrors(t *testing.T) {
	rec := httptest.NewRecorder()
	ListHandler(brokenDB{})(rec, httptest.NewRequest("GET", "/api/products", nil))

	want := `{"error":{"code":"internal","message":"could not load products"}}` + "\n"
	if rec.Code != http.StatusInternalServerError || rec.Body.String() != want {
		t.Errorf("got %d %q, want 500 %q", rec.Code, rec.Body.String(), want)
	}
}
