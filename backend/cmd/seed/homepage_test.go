package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"marketplace/internal/analytics"
	"marketplace/internal/catalog"
	"marketplace/internal/homepage"
	"marketplace/internal/marketing"
	"marketplace/internal/promo"
)

// Every block of the demo homepage has something to show.
func TestSeededBlocksHaveContent(t *testing.T) {
	tx := seeded(t)
	reader := catalog.Reader{DB: tx}
	providers := map[string]homepage.BlockProvider{
		"hero_banner":  marketing.HeroBanner{DB: tx},
		"best_sellers": analytics.BestSellers{Sales: analytics.Sales{DB: tx}, Catalog: reader},
		"deals":        promo.Deals{DB: tx, Catalog: reader},
	}
	wantItems := map[string]int{"hero_banner": 3, "best_sellers": 8, "deals": 8}

	for _, block := range layout {
		data, err := providers[block.blockType].Fetch(context.Background(), json.RawMessage(block.config))
		if err != nil {
			t.Fatalf("%s: %v", block.blockType, err)
		}
		// Every item has exactly one picture, so counting those counts the items.
		body, err := json.Marshal(data)
		if err != nil {
			t.Fatal(err)
		}
		items := strings.Count(string(body), `"coverUrl"`) + strings.Count(string(body), `"imageUrl"`)
		if items != wantItems[block.blockType] {
			t.Errorf("%s has %d items, want %d", block.blockType, items, wantItems[block.blockType])
		}
	}
}

// A wrong name in content.go would show a broken picture.
func TestBannerImagesExist(t *testing.T) {
	covers := map[string]bool{}
	for _, p := range generate().products {
		covers["/api/covers/"+p.slug+".svg"] = true
	}
	for _, b := range banners {
		if !covers[b.imageURL] {
			t.Errorf("%q: no such cover %s", b.title, b.imageURL)
		}
	}
}
