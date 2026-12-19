package analytics

import (
	"context"
	"encoding/json"
	"testing"

	"marketplace/internal/catalog"
	"marketplace/internal/platform/testdb"
)

func TestBestSellers(t *testing.T) {
	tx := testdb.Begin(t)
	// Product 3 sold most, but nobody sells it any more.
	_, err := tx.Exec(context.Background(), `
		TRUNCATE catalog.product_aliases, catalog.offers, catalog.products, catalog.sellers;
		TRUNCATE analytics.product_sales;
		INSERT INTO catalog.sellers (id, name, rating, sales_count, joined_at) VALUES (1, 'A', 4.5, 10, now());
		INSERT INTO catalog.products (id, slug, title, platform, region, type, cover_url)
			SELECT n, 'p' || n, 'P', 'steam', 'global', 'game', '' FROM generate_series(1, 5) n;
		INSERT INTO catalog.offers (product_id, seller_id, price_cents, is_active)
			SELECT n, 1, 1000, n <> 3 FROM generate_series(1, 5) n;
		INSERT INTO analytics.product_sales VALUES (1, 10), (2, 30), (3, 99), (4, 20), (5, 0);`)
	if err != nil {
		t.Fatal(err)
	}
	block := BestSellers{Sales: Sales{DB: tx}, Catalog: catalog.Reader{DB: tx}}
	for config, want := range map[string]string{
		`{}`:           "p2 p4 p1 ", // p5 never sold
		`{"limit": 2}`: "p2 p4 ",
	} {
		data, err := block.Fetch(context.Background(), json.RawMessage(config))
		if err != nil {
			t.Fatal(err)
		}
		got := ""
		for _, p := range data.(bestSellersData).Products {
			got += p.Slug + " "
		}
		if got != want {
			t.Errorf("%s: got %q, want %q", config, got, want)
		}
	}
	if _, err := block.Fetch(context.Background(), json.RawMessage(`{"limit": -1}`)); err == nil {
		t.Error("a bad limit should be an error")
	}
}
