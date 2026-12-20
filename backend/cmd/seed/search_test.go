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
	if err := write(context.Background(), tx, generate(), testCipher(t)); err != nil {
		t.Fatal(err)
	}
	return tx
}

// search returns the first page of the store for a search.
func search(t *testing.T, tx pgx.Tx, text string, f catalog.Filter) []catalog.Product {
	t.Helper()
	found, err := catalog.Search(context.Background(), tx, text)
	if err != nil {
		t.Fatal(err)
	}
	f.IDs = found.IDs
	if f.Platforms == nil {
		f.Platforms = found.Platforms
	}
	products, err := catalog.List(context.Background(), tx, f, catalog.SortRelevance, found.IDs, 1)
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
		// Bigger typos, which only the second try finds.
		{"mincraft", "Minecraft"},
		{"minecarft", "Minecraft"},
		{"hadse", "Hades"},
		{"starfeild", "Starfield"},
		{"wicher", "The Witcher 3: Wild Hunt"},
		{"stardw valey", "Stardew Valley"},
		{"ha", "Hades"}, // two letters, the least the dropdown asks for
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
	// The words are games we don't sell: the second try may not find something else for them.
	for _, query := range []string{"zzqxv", "qwrtpsdf", "!!!", "'", "%", "_", "fortnite", "valorant", "rocket league"} {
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

// S7: a platform word filters, and words like "key" don't get in the way.
func TestSearchWithExtraWords(t *testing.T) {
	tx := seeded(t)
	tests := []struct{ query, wantFirst, wantPlatform string }{
		{"hades steam key", "Hades", "steam"},
		{"Hades Steam", "Hades", "steam"},
		{"elden ring xbox", "Elden Ring", "xbox"},
		{"elden ring steam key cheap", "Elden Ring", "steam"},
		{"gta 5 steam", "Grand Theft Auto V", "steam"}, // alias
		{"ps5 eldn ring", "Elden Ring", "psn"},         // typo, and the platform first
		{"steam gift card", "Steam Wallet Gift Card 10 EUR", "steam"},
		{"xbox game pass", "Xbox Game Pass Ultimate 1 Month", "xbox"},
		{"mincraft xbox", "Minecraft", "xbox"}, // bigger typo
		{"nintendo switch online", "Nintendo Switch Online 1 Month", "nintendo"},
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			products := search(t, tx, tt.query, catalog.Filter{})
			if len(products) == 0 || products[0].Title != tt.wantFirst {
				t.Fatalf("got %q, want %q first", titles(products), tt.wantFirst)
			}
			suggestions, err := catalog.Suggest(context.Background(), tx, tt.query)
			if err != nil {
				t.Fatal(err)
			}
			if len(suggestions) == 0 || suggestions[0].Title != tt.wantFirst {
				t.Errorf("suggestions: got %q, want %q first", titles(suggestions), tt.wantFirst)
			}
			for _, p := range append(products, suggestions...) {
				if p.Platform != tt.wantPlatform {
					t.Errorf("found %s on %s, want only %s", p.Title, p.Platform, tt.wantPlatform)
				}
			}
		})
	}

	// "key" without a platform, and "EA" as part of a title: every platform.
	for _, query := range []string{"gta 5 key", "ea sports fc 26"} {
		platforms := map[string]bool{}
		for _, p := range search(t, tx, query, catalog.Filter{}) {
			platforms[p.Platform] = true
		}
		if len(platforms) < 2 {
			t.Errorf("%q: found platforms %v, want more than one", query, platforms)
		}
	}

	for _, query := range []string{"zzqxv steam key", "zzqxv key", "minecraft steam"} {
		if got := search(t, tx, query, catalog.Filter{}); len(got) != 0 {
			t.Errorf("%q found %q, want nothing", query, titles(got))
		}
	}
}
