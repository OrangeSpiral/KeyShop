package catalog

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"slices"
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
		{"bigger typo", "q=witcehr", "witcher-steam witcher-xbox"},
		{"bigger typo with extra words", "q=witcehr+key", "witcher-steam witcher-xbox"},
		{"bigger typo with a platform word", "q=witcehr+xbox", "witcher-xbox"},
		{"spaces around it", "q=+witcher+", "witcher-steam witcher-xbox"},
		{"alias", "q=tw3", "witcher-steam witcher-xbox"},
		{"start of an alias", "q=tw", "witcher-steam witcher-xbox"},
		{"not for sale", "q=nfs", ""},
		{"nothing found", "q=zzqxv", ""},
		{"with a platform", "q=witcher&platform=xbox", "witcher-xbox"},
		{"platform word", "q=witcher+xbox", "witcher-xbox"},
		{"the platform filter wins over the word", "q=witcher+xbox&platform=steam", "witcher-steam"},
		{"platform word, not sold there", "q=witcher+nintendo", ""},
		{"extra word", "q=tw3+key", "witcher-steam witcher-xbox"},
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

// The page uses searchedAs to tick the platform's box.
func TestListSearchedAs(t *testing.T) {
	tx := withFixture(t)
	_, body := get(t, tx, "q=Witcher+XBOX")
	want := &searchedAs{Text: "Witcher", Platforms: []string{"xbox"}}
	if !reflect.DeepEqual(body.SearchedAs, want) {
		t.Errorf("searchedAs = %+v, want %+v", body.SearchedAs, want)
	}
	for _, query := range []string{"", "q=witcher", "q=xbox", "q=witcher+xbox&platform=xbox"} {
		if _, body := get(t, tx, query); body.SearchedAs != nil {
			t.Errorf("%q: searchedAs = %+v, want none", query, body.SearchedAs)
		}
	}
}

// The page uses similar to say that there was no exact match.
func TestListSimilar(t *testing.T) {
	tx := withFixture(t)
	for query, want := range map[string]bool{
		"q=witcehr":      true, // only the second try finds it
		"q=witcehr+xbox": true,
		"q=witcher":      false,
		"q=witchr":       false, // a typo the normal search forgives
		"q=zzqxv":        false, // finds nothing at all
		"":               false,
	} {
		if _, body := get(t, tx, query); body.Similar != want {
			t.Errorf("%q: similar = %v, want %v", query, body.Similar, want)
		}
	}
}

func TestSplitPlatforms(t *testing.T) {
	tests := []struct {
		text, rest string
		platforms  []string
	}{
		{"hades steam key", "hades", []string{"steam"}},
		{"PS5  Elden Ring", "Elden Ring", []string{"psn"}},
		{"elden ring ps4 ps5 xbox", "elden ring", []string{"psn", "xbox"}},
		{"gta 5 steam", "gta 5", []string{"steam"}},
		{"steamworld", "steamworld", nil}, // only whole words
		{"hades key", "hades key", nil},   // no platform: nothing is left out yet
		{"ea sports fc 26", "ea sports fc 26", nil},
		// No title left: searched as typed.
		{"steam", "steam", nil},
		{"steam key", "steam key", nil},
		{"playstation 5", "playstation 5", nil},
		{"nintendo switch", "nintendo switch", nil},
		{"", "", nil},
	}
	for _, tt := range tests {
		rest, platforms := splitPlatforms(tt.text)
		if rest != tt.rest || !slices.Equal(platforms, tt.platforms) {
			t.Errorf("%q: got %q %v, want %q %v", tt.text, rest, platforms, tt.rest, tt.platforms)
		}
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
