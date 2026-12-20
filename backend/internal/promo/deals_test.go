package promo

import (
	"context"
	"encoding/json"
	"testing"

	"marketplace/internal/catalog"
	"marketplace/internal/platform/testdb"
)

func TestDeals(t *testing.T) {
	tx := testdb.Begin(t)
	_, err := tx.Exec(context.Background(), `
		TRUNCATE catalog.product_aliases, catalog.offers, catalog.products, catalog.sellers;
		TRUNCATE promo.deals;
		INSERT INTO catalog.sellers (id, name, rating, sales_count, joined_at) VALUES (1, 'A', 4.5, 10, now());
		INSERT INTO catalog.products (id, slug, title, platform, region, type, cover_url)
			SELECT n, 'p' || n, 'P', 'steam', 'global', 'game', '' FROM generate_series(1, 4) n;
		INSERT INTO catalog.offers (id, product_id, seller_id, price_cents, is_active)
			SELECT n + 10, n, 1, n * 1000, n <> 4 FROM generate_series(1, 4) n;
		INSERT INTO promo.deals (offer_id, discount_pct, ends_at) VALUES
			(11, 50, now() + interval '2 days'),
			(12, 20, now() + interval '1 day'),
			(13, 10, now() - interval '1 second'), -- H7: over
			(14, 10, now() + interval '1 hour');   -- the offer isn't active`)
	if err != nil {
		t.Fatal(err)
	}
	block := Deals{DB: tx, Catalog: catalog.Reader{DB: tx}}
	fetch := func(config string) []Deal {
		t.Helper()
		data, err := block.Fetch(context.Background(), json.RawMessage(config))
		if err != nil {
			t.Fatal(err)
		}
		return data.(dealsData).Deals
	}

	got := fetch(`{}`)
	if len(got) != 2 || got[0].Product.Slug != "p2" || got[1].Product.Slug != "p1" {
		t.Fatalf("got %+v, want p2 and p1", got)
	}
	// The offer's price is the real one; the old price is worked out from it.
	if d := got[0]; d.PriceCents != 2000 || d.OldPriceCents != 2500 || d.DiscountPct != 20 {
		t.Errorf("got %+v, want 2000 instead of 2500", d)
	}
	if got := fetch(`{"limit": 1}`); len(got) != 1 {
		t.Errorf("limit 1 gave %d deals", len(got))
	}

	// The product page asks about its own offers: 12 has a deal, 13's is over and 99 has none.
	deals, err := block.DealsFor(context.Background(), map[int64]int64{12: 2000, 13: 3000, 99: 500})
	if err != nil {
		t.Fatal(err)
	}
	if d := deals[12]; len(deals) != 1 || d.OldPriceCents != 2500 || d.DiscountPct != 20 || !d.EndsAt.Equal(got[0].EndsAt) {
		t.Errorf("got %+v, want only offer 12, the same as on the homepage", deals)
	}
}
