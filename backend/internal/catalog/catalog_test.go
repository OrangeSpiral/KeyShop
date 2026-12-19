package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"marketplace/internal/platform/testdb"
)

// Lowest active prices: witcher-steam 7.50, witcher-xbox 10.00, elden-steam 30.00,
// elden-psn 30.00, dlc-steam 5.00, card-psn 20.00. Nobody sells not-for-sale.
const fixtureSQL = `
TRUNCATE catalog.product_aliases, catalog.offers, catalog.products, catalog.sellers;
INSERT INTO catalog.sellers (id, name, rating, sales_count, joined_at) VALUES
	(1, 'A', 4.5, 10, now()), (2, 'B', 4.0, 20, now()), (3, 'C', 3.9, 30, now());
INSERT INTO catalog.products (id, slug, title, platform, region, type, genres, release_date, cover_url) VALUES
	(1, 'witcher-steam', 'Witcher', 'steam', 'global', 'game', '{rpg,adventure}', '2015-01-01', '/c/1'),
	(2, 'witcher-xbox', 'Witcher', 'xbox', 'eu', 'game', '{rpg,adventure}', '2015-01-01', '/c/2'),
	(3, 'elden-steam', 'Elden', 'steam', 'eu', 'game', '{action,rpg}', '2022-01-01', '/c/3'),
	(4, 'elden-psn', 'Elden', 'psn', 'eu', 'game', '{action,rpg}', '2022-01-01', '/c/4'),
	(5, 'dlc-steam', 'Extra', 'steam', 'global', 'dlc', '{adventure}', '2016-01-01', '/c/5'),
	(6, 'card-psn', 'Card', 'psn', 'na', 'gift_card', '{}', NULL, '/c/6'),
	(7, 'not-for-sale', 'Not For Sale', 'steam', 'global', 'game', '{action}', '2026-01-01', '/c/7');
INSERT INTO catalog.offers (product_id, seller_id, price_cents, is_active) VALUES
	(1, 1, 900, true), (1, 2, 750, true), (1, 3, 100, false),
	(2, 1, 1000, true),
	(3, 1, 3000, true), (3, 2, 4000, true),
	(4, 1, 3000, true),
	(5, 1, 500, true),
	(6, 2, 2000, true),
	(7, 3, 1000, false);`

func withFixture(t *testing.T) pgx.Tx {
	t.Helper()
	tx := testdb.Begin(t)
	if _, err := tx.Exec(context.Background(), fixtureSQL); err != nil {
		t.Fatalf("insert fixture: %v", err)
	}
	return tx
}

// fakeSales is a sales counter with a fixed answer.
type fakeSales []int64

func (s fakeSales) BestSelling(context.Context) ([]int64, error) { return s, nil }

// get calls GET /api/products with the given query string.
func get(t *testing.T, db DB, query string) (*httptest.ResponseRecorder, listResponse) {
	t.Helper()
	rec := httptest.NewRecorder()
	ListHandler(db, fakeSales{5, 7, 2})(rec, httptest.NewRequest("GET", "/api/products?"+query, nil))
	var body listResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not JSON: %v", err)
	}
	return rec, body
}

func slugs(products []Product) string {
	var out []string
	for _, p := range products {
		out = append(out, p.Slug)
	}
	return strings.Join(out, " ")
}

func TestListFiltersAndSorts(t *testing.T) {
	tx := withFixture(t)
	tests := []struct {
		name, query string
		want        string // slugs, in order
	}{
		{"newest first, undated last, unsold left out", "sort=newest",
			"elden-steam elden-psn dlc-steam witcher-steam witcher-xbox card-psn"},
		{"one platform", "platform=xbox", "witcher-xbox"},
		{"two platforms are either-or", "platform=xbox&platform=psn", "witcher-xbox elden-psn card-psn"},
		{"platform and region must both match", "platform=steam&region=eu", "elden-steam"},
		{"type", "type=dlc&type=gift_card", "dlc-steam card-psn"},
		{"genre", "genre=adventure", "dlc-steam witcher-xbox witcher-steam"},
		{"two genres are either-or", "genre=action&genre=adventure",
			"dlc-steam witcher-xbox elden-steam elden-psn witcher-steam"},
		{"unknown genre matches nothing", "genre=nope", ""},
		// 7.50 is the lowest active offer of witcher-steam: not 1.00 (inactive) or 9.00.
		{"price uses the lowest active offer", "price_min=7&price_max=8", "witcher-steam"},
		{"price limits are inclusive", "price_min=10&price_max=20", "witcher-xbox card-psn"},
		{"all filters together", "platform=steam&platform=xbox&region=global&type=game&genre=rpg&price_max=10",
			"witcher-steam"},
		// The two 30.00 products tie: newest first, then by id.
		{"cheapest first", "sort=price_asc",
			"dlc-steam witcher-steam witcher-xbox card-psn elden-steam elden-psn"},
		{"most expensive first", "sort=price_desc",
			"elden-steam elden-psn card-psn witcher-xbox witcher-steam dlc-steam"},
		// Sold most: 5, 7 (not for sale now) and 2. The rest never sold: newest first.
		{"most popular first, which is the default", "",
			"dlc-steam witcher-xbox elden-steam elden-psn witcher-steam card-psn"},
		{"most popular, filtered", "sort=popular&platform=steam", "dlc-steam elden-steam witcher-steam"},
		{"past the last page", "page=2", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec, body := get(t, tx, tt.query)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d: %s", rec.Code, rec.Body)
			}
			if got := slugs(body.Items); got != tt.want {
				t.Errorf("got  %s\nwant %s", got, tt.want)
			}
		})
	}
}

func TestListProductFields(t *testing.T) {
	_, body := get(t, withFixture(t), "platform=steam&region=global&type=game")
	want := Product{ID: 1, Slug: "witcher-steam", Title: "Witcher", Platform: "steam", Region: "global",
		Type: "game", CoverURL: "/c/1", MinPriceCents: 750, Currency: "EUR", OffersCount: 2}
	if len(body.Items) != 1 || body.Items[0] != want {
		t.Errorf("got  %+v\nwant %+v", body.Items, want)
	}
}

func TestListTotalFacetsAndGenres(t *testing.T) {
	_, body := get(t, withFixture(t), "platform=steam&region=eu")

	if body.Total != 1 || body.PageSize != PageSize {
		t.Errorf("total = %d, pageSize = %d; want 1 and %d", body.Total, body.PageSize, PageSize)
	}
	// Platforms are counted within Europe, but not only for Steam.
	wantPlatforms := []FacetValue{{"psn", 1}, {"steam", 1}, {"xbox", 1}}
	if !slices.Equal(body.Facets.Platform, wantPlatforms) {
		t.Errorf("platform facet = %v, want %v", body.Facets.Platform, wantPlatforms)
	}
	// Regions are counted within Steam, but not only for Europe.
	wantRegions := []FacetValue{{"global", 2}, {"eu", 1}}
	if !slices.Equal(body.Facets.Region, wantRegions) {
		t.Errorf("region facet = %v, want %v", body.Facets.Region, wantRegions)
	}
	if want := []string{"action", "adventure", "rpg"}; !slices.Equal(body.Genres, want) {
		t.Errorf("genres = %v, want %v", body.Genres, want)
	}
}

// 60 products with the same date and price, so only the id can order them.
func TestListPagesDontOverlap(t *testing.T) {
	tx := withFixture(t)
	_, err := tx.Exec(context.Background(), `
		INSERT INTO catalog.products (id, slug, title, platform, region, type, release_date, cover_url)
		SELECT n, 'same-' || n, 'Same', 'ea', 'global', 'game', '2020-01-01', '' FROM generate_series(101, 160) n;
		INSERT INTO catalog.offers (product_id, seller_id, price_cents)
		SELECT n, 1, 1000 FROM generate_series(101, 160) n;`)
	if err != nil {
		t.Fatal(err)
	}

	for _, sort := range sorts {
		t.Run(sort, func(t *testing.T) {
			seen := map[string]bool{}
			for i, wantItems := range []int{24, 24, 12, 0} {
				page := string(rune('1' + i))
				_, body := get(t, tx, "platform=ea&sort="+sort+"&page="+page)
				if len(body.Items) != wantItems || body.Total != 60 {
					t.Errorf("page %s: %d items, total %d; want %d and 60", page, len(body.Items), body.Total, wantItems)
				}
				for _, p := range body.Items {
					seen[p.Slug] = true
				}
			}
			if len(seen) != 60 {
				t.Errorf("saw %d different products over all pages, want 60", len(seen))
			}
		})
	}
}

func TestParseListQueryRejectsBadInput(t *testing.T) {
	for _, query := range []string{
		"platform=sega", "platform=steam&platform=", "region=moon", "type=book", "sort=best", "sort=",
		"page=0", "page=-1", "page=two", "page=10001",
		"price_min=-1", "price_min=9.99", "price_max=cheap", "price_max=1000000", "price_max=",
	} {
		t.Run(query, func(t *testing.T) {
			values, err := url.ParseQuery(query)
			if err != nil {
				t.Fatal(err)
			}
			if _, _, _, err := parseListQuery(values); err == nil {
				t.Error("want an error, got none")
			}
		})
	}
}

func TestListHandlerBadInputIs400(t *testing.T) {
	rec, _ := get(t, brokenDB{}, "platform=sega")
	want := `{"error":{"code":"invalid_parameter","message":"unknown platform \"sega\""}}` + "\n"
	if rec.Code != http.StatusBadRequest || rec.Body.String() != want {
		t.Errorf("got %d %s, want 400 %s", rec.Code, rec.Body, want)
	}
}

func TestListHandlerEmptyCatalog(t *testing.T) {
	tx := testdb.Begin(t)
	if _, err := tx.Exec(context.Background(), `TRUNCATE catalog.product_aliases, catalog.offers, catalog.products, catalog.sellers`); err != nil {
		t.Fatal(err)
	}
	rec, _ := get(t, tx, "")
	// Empty lists must be [], not null, or the frontend would crash on them.
	want := `{"items":[],"total":0,"pageSize":24,"facets":{"platform":[],"region":[]},"genres":[]}` + "\n"
	if got := rec.Body.String(); got != want {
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
	rec, _ := get(t, brokenDB{}, "")
	want := `{"error":{"code":"internal","message":"could not load products"}}` + "\n"
	if rec.Code != http.StatusInternalServerError || rec.Body.String() != want {
		t.Errorf("got %d %q, want 500 %q", rec.Code, rec.Body.String(), want)
	}
}
