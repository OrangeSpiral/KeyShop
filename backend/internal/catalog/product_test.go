package catalog

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

// fakeStock has a fixed number of keys for some offers.
type fakeStock map[int64]int

func (s fakeStock) Stock(context.Context, []int64) (map[int64]int, error) { return s, nil }

// fakeDeals has a fixed deal for some offers.
type fakeDeals map[int64]Deal

func (d fakeDeals) DealsFor(context.Context, map[int64]int64) (map[int64]Deal, error) { return d, nil }

// getProduct calls GET /api/products/{slug} through a router, which fills in {slug}.
func getProduct(t *testing.T, db DB, slug string) (*httptest.ResponseRecorder, ProductDetails) {
	t.Helper()
	mux := http.NewServeMux()
	mux.Handle("GET /api/products/{slug}", ProductHandler(db, fakeStock{}, fakeDeals{}))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/products/"+slug, nil))
	var body ProductDetails
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not JSON: %v", err)
	}
	return rec, body
}

func TestProduct(t *testing.T) {
	tx := withFixture(t)
	_, err := tx.Exec(context.Background(), `UPDATE catalog.products SET description = 'Hunt monsters.' WHERE id = 1`)
	if err != nil {
		t.Fatal(err)
	}

	rec, got := getProduct(t, tx, "witcher-steam")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}
	for i := range got.Offers {
		if got.Offers[i].ID == 0 {
			t.Error("an offer has no id")
		}
		got.Offers[i].ID = 0 // given out by Postgres, different on every run
	}
	released := "2015-01-01"
	want := ProductDetails{
		ID: 1, Slug: "witcher-steam", Title: "Witcher", Platform: "steam", Region: "global", Type: "game",
		CoverURL: "/c/1", Description: "Hunt monsters.", Genres: []string{"rpg", "adventure"}, ReleaseDate: &released,
		Offers: []Offer{ // cheapest first, without seller C's inactive one
			{PriceCents: 750, Currency: "EUR", Seller: Seller{Name: "B", Rating: 4.0, SalesCount: 20}},
			{PriceCents: 900, Currency: "EUR", Seller: Seller{Name: "A", Rating: 4.5, SalesCount: 10}},
		},
		Versions: []Product{{ID: 2, Slug: "witcher-xbox", Title: "Witcher", Platform: "xbox", Region: "eu",
			Type: "game", CoverURL: "/c/2", MinPriceCents: 1000, Currency: "EUR", OffersCount: 1}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

func TestProductWithoutOffersDateOrVersions(t *testing.T) {
	tx := withFixture(t)

	rec, got := getProduct(t, tx, "not-for-sale")
	if rec.Code != http.StatusOK || got.Offers == nil || len(got.Offers) != 0 || got.Versions == nil || len(got.Versions) != 0 {
		t.Errorf("want 200 with empty lists, got %d %s", rec.Code, rec.Body)
	}
	if _, got := getProduct(t, tx, "card-psn"); got.ReleaseDate != nil {
		t.Errorf("release date = %q, want null", *got.ReleaseDate)
	}
}

func TestProductUnknownSlugIs404(t *testing.T) {
	rec, _ := getProduct(t, withFixture(t), "nope")
	want := `{"error":{"code":"not_found","message":"no such product"}}` + "\n"
	if rec.Code != http.StatusNotFound || rec.Body.String() != want {
		t.Errorf("got %d %s, want 404 %s", rec.Code, rec.Body, want)
	}
}

func TestProductShowsDeals(t *testing.T) {
	tx := withFixture(t)
	// Witcher on Steam costs 7.50 at seller B and 9.00 at seller A.
	if _, err := tx.Exec(context.Background(), `UPDATE catalog.offers SET id = price_cents WHERE product_id = 1`); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/", nil)
	r.SetPathValue("slug", "witcher-steam")
	ProductHandler(tx, fakeStock{}, fakeDeals{750: {OldPriceCents: 1000, DiscountPct: 25}})(rec, r)
	var product ProductDetails
	if err := json.Unmarshal(rec.Body.Bytes(), &product); err != nil {
		t.Fatal(err)
	}
	if deal := product.Offers[0].Deal; deal == nil || deal.OldPriceCents != 1000 || deal.DiscountPct != 25 {
		t.Errorf("first offer's deal = %+v, want 10.00 and 25%%", deal)
	}
	if deal := product.Offers[1].Deal; deal != nil {
		t.Errorf("second offer's deal = %+v, want none", deal)
	}
}
