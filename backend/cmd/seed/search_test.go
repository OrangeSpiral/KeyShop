package main

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"

	"marketplace/internal/catalog"
	"marketplace/internal/platform/testdb"
)

// The search criteria in PLAN.md §4 are about the demo catalog, so they are
// tested here, next to the code that creates it.

func seeded(t *testing.T) pgx.Tx {
	t.Helper()
	tx := testdb.Begin(t)
	if err := write(context.Background(), tx, generate()); err != nil {
		t.Fatal(err)
	}
	return tx
}

// search returns the first page of the store for a search.
func search(t *testing.T, tx pgx.Tx, text string, f catalog.Filter) []catalog.Product {
	t.Helper()
	ids, err := catalog.Search(context.Background(), tx, text)
	if err != nil {
		t.Fatal(err)
	}
	f.IDs = ids
	products, err := catalog.List(context.Background(), tx, f, catalog.SortRelevance, 1)
	if err != nil {
		t.Fatal(err)
	}
	return products
}

func titles(products []catalog.Product) []string {
	var out []string
	for _, p := range products {
		out = append(out, p.Title)
	}
	return out
}

func inTop3(titles []string, want string) bool {
	for i, title := range titles {
		if i < 3 && title == want {
			return true
		}
	}
	return false
}

// S1: the expected product is in the top 3, on the results page and in the dropdown.
func TestSearchFindsTheRightGame(t *testing.T) {
	tx := seeded(t)
	tests := []struct{ query, want string }{
		{"eldn ring", "Elden Ring"},                     // missing letter
		{"cyberpnk", "Cyberpunk 2077"},                  // missing letter
		{"witcher", "The Witcher 3: Wild Hunt"},         // skips the article
		{"minecr", "Minecraft"},                         // start of a word
		{"red ded", "Red Dead Redemption 2"},            // typo across words
		{"gta 5", "Grand Theft Auto V"},                 // alias
		{"POKEMON", "Pokémon Scarlet"},                  // case and accent
		{"pokémon violet", "Pokémon Violet"},            // accent typed
		{"baldurs gate", "Baldur's Gate 3"},             // apostrophe left out
		{"spiderman", "Marvel's Spider-Man Remastered"}, // hyphen left out
		{"rdr2", "Red Dead Redemption 2"},               // alias
		{"ha", "Hades"},                                 // two letters, the least the dropdown asks for
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			if got := titles(search(t, tx, tt.query, catalog.Filter{})); !inTop3(got, tt.want) {
				t.Errorf("results: %q is not in the top 3 of %q", tt.want, got)
			}
			suggestions, err := catalog.Suggest(context.Background(), tx, tt.query)
			if err != nil {
				t.Fatal(err)
			}
			if got := titles(suggestions); !inTop3(got, tt.want) {
				t.Errorf("suggestions: %q is not in the top 3 of %q", tt.want, got)
			}
		})
	}
}

// S2: nonsense finds nothing.
func TestSearchNonsenseFindsNothing(t *testing.T) {
	tx := seeded(t)
	for _, query := range []string{"zzqxv", "qwrtpsdf", "!!!", "'", "%", "_"} {
		if got := search(t, tx, query, catalog.Filter{}); len(got) != 0 {
			t.Errorf("%q found %q", query, titles(got))
		}
	}
}

// S5: a search combines with the store's filters.
func TestSearchWithPlatform(t *testing.T) {
	products := search(t, seeded(t), "witcher", catalog.Filter{Platforms: []string{"xbox"}})
	if len(products) == 0 {
		t.Fatal("found nothing")
	}
	witcher := map[string]bool{"The Witcher 3: Wild Hunt": true, "The Witcher 3: Wild Hunt - Blood and Wine": true}
	for _, p := range products {
		if p.Platform != "xbox" || !witcher[p.Title] {
			t.Errorf("unexpected %s on %s", p.Title, p.Platform)
		}
	}
}
