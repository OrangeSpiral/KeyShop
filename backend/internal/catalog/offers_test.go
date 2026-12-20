package catalog

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOffers(t *testing.T) {
	tx := withFixture(t)
	// Offer 101 is for sale, 102 is sold out and 103 isn't active.
	_, err := tx.Exec(context.Background(), `
		DELETE FROM catalog.offers;
		INSERT INTO catalog.offers (id, product_id, seller_id, price_cents, is_active) VALUES
			(101, 1, 1, 900, true), (102, 2, 2, 750, true), (103, 3, 3, 100, false);`)
	if err != nil {
		t.Fatal(err)
	}
	get := func(query string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		OffersHandler(tx, fakeStock{101: 3})(rec, httptest.NewRequest("GET", "/api/offers"+query, nil))
		return rec
	}

	var body struct{ Items []cartOffer }
	rec := get("?ids=102,103,101,999")
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || rec.Code != 200 {
		t.Fatalf("got %d %s", rec.Code, rec.Body)
	}
	if len(body.Items) != 2 {
		t.Fatalf("got %d offers, want only 102 and 101: %s", len(body.Items), rec.Body)
	}
	if o := body.Items[0]; o.ID != 102 || o.Product.Slug != "witcher-xbox" || o.SellerName != "B" || o.PriceCents != 750 || o.Stock != 0 {
		t.Errorf("first offer = %+v", o)
	}
	if o := body.Items[1]; o.ID != 101 || o.Stock != 3 {
		t.Errorf("second offer = %+v", o)
	}

	for _, query := range []string{"", "?ids=", "?ids=1,x", "?ids=1;2", "?ids=1" + strings.Repeat(",1", 20)} {
		if rec := get(query); rec.Code != 400 {
			t.Errorf("%q: got %d, want 400", query, rec.Code)
		}
	}
}

func TestProductShowsStock(t *testing.T) {
	tx := withFixture(t)
	if _, err := tx.Exec(context.Background(), `UPDATE catalog.offers SET id = 500 WHERE product_id = 2`); err != nil {
		t.Fatal(err)
	}
	for _, stock := range []int{0, 7} {
		rec := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "/", nil)
		r.SetPathValue("slug", "witcher-xbox")
		ProductHandler(tx, fakeStock{500: stock}, fakeDeals{})(rec, r)
		var product ProductDetails
		if err := json.Unmarshal(rec.Body.Bytes(), &product); err != nil {
			t.Fatal(err)
		}
		if got := product.Offers[0].Stock; got != stock {
			t.Errorf("stock = %d, want %d", got, stock)
		}
	}
}
