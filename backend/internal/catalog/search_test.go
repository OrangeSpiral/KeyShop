package catalog

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// Adds to the fixture in catalog_test.go: nicknames, and a second, cheaper
// listing of Elden in Latin America.
const searchFixtureSQL = `
INSERT INTO catalog.product_aliases (product_id, alias) VALUES (1, 'tw3'), (2, 'tw3'), (7, 'nfs');
INSERT INTO catalog.products (id, slug, title, platform, region, type, release_date, cover_url) VALUES
	(8, 'elden-latam', 'Elden', 'steam', 'latam', 'game', '2022-01-01', '/c/8'),
	(9, 'elden-dlc', 'Elden: Shadow', 'steam', 'global', 'dlc', '2024-01-01', '/c/9');
INSERT INTO catalog.offers (product_id, seller_id, price_cents) VALUES (8, 1, 2000), (9, 1, 100);`

func TestListWithSearch(t *testing.T) {
	tx := withFixture(t)
	if _, err := tx.Exec(context.Background(), searchFixtureSQL); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, query string
		want        string // slugs, in order
	}{
		{"whole title before longer titles", "q=elden", "elden-steam elden-psn elden-latam elden-dlc"},
		{"typo", "q=witchr", "witcher-steam witcher-xbox"},
		{"spaces around it", "q=+witcher+", "witcher-steam witcher-xbox"},
		{"alias", "q=tw3", "witcher-steam witcher-xbox"},
		{"start of an alias", "q=tw", "witcher-steam witcher-xbox"},
		{"not for sale", "q=nfs", ""},
		{"nothing found", "q=zzqxv", ""},
		{"with a platform", "q=witcher&platform=xbox", "witcher-xbox"},
		{"with a price", "q=elden&price_max=25", "elden-latam elden-dlc"},
		{"another sort", "q=elden&sort=price_asc", "elden-dlc elden-latam elden-steam elden-psn"},
		{"blank is no search", "q=+&platform=xbox", "witcher-xbox"},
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
			if body.Total != len(body.Items) {
				t.Errorf("total = %d, but there are %d items", body.Total, len(body.Items))
			}
		})
	}

	_, body := get(t, tx, "q=witcher&platform=xbox")
	if len(body.Facets.Platform) != 2 { // only where Witcher is sold
		t.Errorf("platform facet = %v, want steam and xbox", body.Facets.Platform)
	}
}

func suggest(t *testing.T, db DB, query string) (*httptest.ResponseRecorder, suggestResponse) {
	t.Helper()
	rec := httptest.NewRecorder()
	SuggestHandler(db)(rec, httptest.NewRequest("GET", "/api/search/suggest?"+query, nil))
	var body suggestResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not JSON: %v", err)
	}
	return rec, body
}

func TestSuggest(t *testing.T) {
	tx := withFixture(t)
	if _, err := tx.Exec(context.Background(), searchFixtureSQL); err != nil {
		t.Fatal(err)
	}

	// Witcher: the global listing. Elden has none, so the cheapest one.
	for query, want := range map[string]string{
		"q=witcher": "witcher-steam",
		"q=elden":   "elden-latam elden-dlc",
		"q=zzqxv":   "",
		"q=":        "",
	} {
		rec, body := suggest(t, tx, query)
		if rec.Code != http.StatusOK || slugs(body.Items) != want {
			t.Errorf("%s: got %d %q, want 200 %q", query, rec.Code, slugs(body.Items), want)
		}
		if body.Items == nil {
			t.Errorf("%s: items is null, want []", query)
		}
	}

	_, err := tx.Exec(context.Background(), `
		INSERT INTO catalog.products (id, slug, title, platform, region, type, cover_url)
		SELECT n, 'zelda-' || n, 'Zelda ' || n, 'nintendo', 'global', 'game', '' FROM generate_series(101, 110) n;
		INSERT INTO catalog.offers (product_id, seller_id, price_cents)
		SELECT n, 1, 1000 FROM generate_series(101, 110) n;`)
	if err != nil {
		t.Fatal(err)
	}
	if _, body := suggest(t, tx, "q=zelda"); len(body.Items) != maxSuggestions {
		t.Errorf("got %d suggestions, want %d", len(body.Items), maxSuggestions)
	}
}

func TestSearchTextIsChecked(t *testing.T) {
	tests := []struct {
		name, text string
		ok         bool
	}{
		{"longest allowed, in characters and not bytes", strings.Repeat("é", 100), true},
		{"too long", strings.Repeat("a", 101), false},
		{"null character", "a\x00b", false},
		{"broken encoding", "\xff", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parseSearchText(url.Values{"q": {tt.text}}); (err == nil) != tt.ok {
				t.Errorf("err = %v, want ok = %v", err, tt.ok)
			}
		})
	}

	bad := "q=" + strings.Repeat("a", 101)
	if rec, _ := get(t, brokenDB{}, bad); rec.Code != http.StatusBadRequest {
		t.Errorf("products: status = %d, want 400", rec.Code)
	}
	if rec, _ := suggest(t, brokenDB{}, bad); rec.Code != http.StatusBadRequest {
		t.Errorf("suggest: status = %d, want 400", rec.Code)
	}
}
