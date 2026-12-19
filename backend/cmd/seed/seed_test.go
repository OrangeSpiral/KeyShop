package main

import (
	"context"
	"io"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"marketplace/internal/checkout"
	"marketplace/internal/platform/testdb"
)

func TestGenerate(t *testing.T) {
	data := generate()

	if n := len(data.products); n < 280 || n > 320 {
		t.Errorf("got %d products, want about 300", n)
	}
	if len(data.sellers) != 25 {
		t.Errorf("got %d sellers, want 25", len(data.sellers))
	}

	validSlug := regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	slugs := map[string]bool{}
	for _, p := range data.products {
		if !validSlug.MatchString(p.slug) {
			t.Errorf("bad slug %q", p.slug)
		}
		if slugs[p.slug] {
			t.Errorf("slug %q is used twice", p.slug)
		}
		if p.description == "" {
			t.Errorf("%s has no description", p.slug)
		}
		slugs[p.slug] = true
	}

	offersPerProduct := map[int64]int{}
	for _, o := range data.offers {
		offersPerProduct[o.productID]++
		base := data.products[o.productID-1].basePriceCents
		if o.priceCents <= 0 || o.priceCents > base*115/100 {
			t.Errorf("product %d: price %d is out of range for base %d", o.productID, o.priceCents, base)
		}
	}
	for i, p := range data.products {
		if n := offersPerProduct[int64(i+1)]; n < 2 || n > 6 {
			t.Errorf("%s has %d offers, want 2 to 6", p.slug, n)
		}
	}

	keysPerOffer := map[int64]int{}
	codes := map[string]bool{}
	for _, k := range data.keys {
		keysPerOffer[k.offerID]++
		if codes[k.code] {
			t.Errorf("key %s is there twice", k.code)
		}
		codes[k.code] = true
	}
	for i := range data.offers {
		if n := keysPerOffer[int64(i+1)]; n < 2 || n > 20 {
			t.Errorf("offer %d has %d keys, want 2 to 20", i+1, n)
		}
	}

	// Products that the search criteria S1 and S5 in PLAN.md need.
	for _, slug := range []string{
		"elden-ring-steam-global", "cyberpunk-2077-steam-global", "the-witcher-3-wild-hunt-xbox-global",
		"minecraft-xbox-global", "red-dead-redemption-2-steam-global", "grand-theft-auto-v-steam-global",
		"pokemon-scarlet-nintendo-global",
	} {
		if !slugs[slug] {
			t.Errorf("missing %s", slug)
		}
	}
}

// A misspelled title in texts.go would otherwise just be ignored.
func TestAliasTitlesExist(t *testing.T) {
	titles := map[string]bool{}
	for _, g := range games {
		titles[g.name] = true
	}
	for title := range aliases {
		if !titles[title] {
			t.Errorf("aliases has unknown title %q", title)
		}
	}
}

func TestGenerateIsRepeatable(t *testing.T) {
	if !reflect.DeepEqual(generate(), generate()) {
		t.Error("two runs gave different data")
	}
}

func TestIsLocal(t *testing.T) {
	tests := map[string]bool{
		"localhost": true, "127.0.0.1": true, "::1": true,
		"ep-x.eu-central-1.aws.neon.tech": false, "localhost.example.com": false, "": false,
	}
	for host, want := range tests {
		if got := isLocal(host); got != want {
			t.Errorf("isLocal(%q) = %v, want %v", host, got, want)
		}
	}
}

func TestConfirm(t *testing.T) {
	tests := []struct {
		name, input string
		want        bool
	}{
		{"database name", "neondb\n", true},
		{"Windows line ending", "neondb\r\n", true},
		{"just Enter", "\n", false},
		{"yes is not enough", "yes\n", false},
		{"another database", "eneba\n", false},
		{"no input (run from a script)", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := confirm(strings.NewReader(tt.input), io.Discard, "host", "neondb"); got != tt.want {
				t.Errorf("confirm(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func testCipher(t *testing.T) checkout.KeyCipher {
	t.Helper()
	c, err := checkout.NewKeyCipher(strings.Repeat("A", 43) + "=") // 32 zero bytes
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// Seeds twice, because the second run has to clear the first one's rows.
func TestWrite(t *testing.T) {
	ctx := context.Background()
	tx := testdb.Begin(t)
	data := generate()
	for range 2 {
		if err := write(ctx, tx, data, testCipher(t)); err != nil {
			t.Fatal(err)
		}
	}

	var products, offers, sellers, aliases int
	err := tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM catalog.products),
		(SELECT count(*) FROM catalog.offers), (SELECT count(*) FROM catalog.sellers),
		(SELECT count(*) FROM catalog.product_aliases)`).
		Scan(&products, &offers, &sellers, &aliases)
	if err != nil {
		t.Fatal(err)
	}
	if products != len(data.products) || offers != len(data.offers) || sellers != len(data.sellers) || aliases != len(data.aliases) {
		t.Errorf("got %d products, %d offers, %d sellers, %d aliases", products, offers, sellers, aliases)
	}

	var sales, deals, bannerCount, blocks int
	err = tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM analytics.product_sales),
		(SELECT count(*) FROM promo.deals), (SELECT count(*) FROM marketing.banners),
		(SELECT count(*) FROM homepage.homepage_layout)`).
		Scan(&sales, &deals, &bannerCount, &blocks)
	if err != nil {
		t.Fatal(err)
	}
	if sales != len(data.products) || deals != len(discounts) || bannerCount != len(banners) || blocks != len(layout) {
		t.Errorf("got %d sales, %d deals, %d banners, %d blocks", sales, deals, bannerCount, blocks)
	}

	// A key in the database is encrypted, and belongs to the right offer.
	first := data.keys[0]
	var encrypted []byte
	var keyCount int
	err = tx.QueryRow(ctx, `SELECT code_encrypted, (SELECT count(*) FROM commerce.keys)
		FROM commerce.keys WHERE offer_id = $1 ORDER BY id LIMIT 1`, first.offerID).Scan(&encrypted, &keyCount)
	if err != nil {
		t.Fatal(err)
	}
	if code, err := testCipher(t).Decrypt(encrypted); code != first.code || err != nil {
		t.Errorf("the first key is %q (%v), want %q", code, err, first.code)
	}
	if strings.Contains(string(encrypted), "DEMO") || keyCount != len(data.keys) {
		t.Errorf("%d keys, the first one stored as %q", keyCount, encrypted)
	}

	// Offers point at products by position, so check the IDs really line up.
	last := len(data.products)
	var slug string
	if err := tx.QueryRow(ctx, `SELECT slug FROM catalog.products WHERE id = $1`, last).Scan(&slug); err != nil {
		t.Fatal(err)
	}
	if want := data.products[last-1].slug; slug != want {
		t.Errorf("product %d is %s, want %s", last, slug, want)
	}
}
