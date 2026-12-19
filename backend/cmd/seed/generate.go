package main

import (
	"fmt"
	"math/rand/v2"
	"regexp"
	"strings"
	"time"
)

type catalogData struct {
	sellers  []seller
	products []product
	offers   []offer
	aliases  []alias
	sales    []int64 // units sold, per product in the same order
	deals    []deal
	keys     []key
}

type seller struct {
	name       string
	rating     float64
	salesCount int
	joinedAt   time.Time
}

type product struct {
	slug, title, platform, region, kind, description string
	genres                                           []string
	released                                         *time.Time // nil for gift cards and subscriptions
	basePriceCents                                   int64      // offers are priced around this; not stored
}

type offer struct {
	productID, sellerID int64 // position in the products/sellers list + 1
	priceCents          int64
}

type deal struct {
	offerID     int64 // position in the offers list + 1
	discountPct int
	days        int // how long it runs, counted from the moment of seeding
}

type key struct {
	offerID int64 // position in the offers list + 1
	code    string
}

type alias struct {
	productID int64
	alias     string
}

// Which regions a game is listed in, per platform.
var gameRegions = map[string][]string{
	"steam":    {"global", "eu"},
	"xbox":     {"global", "na"},
	"psn":      {"eu"},
	"nintendo": {"global", "eu"},
	"ea":       {"global"},
	"ubisoft":  {"global", "eu"},
}

// Price level per region, in percent of the base price.
var regionPricePct = map[string]int64{"global": 100, "eu": 95, "na": 100, "latam": 75}

// generate builds the whole demo catalog in memory. The random numbers start
// from a fixed seed, so every run gives exactly the same data.
func generate() catalogData {
	rng := rand.New(rand.NewPCG(2027, 1))
	data := catalogData{sellers: makeSellers(rng), products: makeProducts()}

	for i, p := range data.products {
		count := 2 + rng.IntN(5) // 2 to 6 sellers
		for _, s := range rng.Perm(len(data.sellers))[:count] {
			pct := 85 + rng.Int64N(31) // each seller asks 85% to 115% of the base price
			data.offers = append(data.offers, offer{
				productID:  int64(i + 1),
				sellerID:   int64(s + 1),
				priceCents: p.basePriceCents * regionPricePct[p.region] / 100 * pct / 100,
			})
		}
		for _, a := range aliases[p.title] { // every listing of the game gets its nicknames
			data.aliases = append(data.aliases, alias{productID: int64(i + 1), alias: a})
		}
	}

	// A second source of numbers: one more number from rng would change every
	// price after it.
	salesRng := rand.New(rand.NewPCG(2027, 2))
	for _, p := range data.products {
		most := int64(500)
		if p.kind == "game" {
			most = 5000
		}
		data.sales = append(data.sales, salesRng.Int64N(most))
	}
	data.deals = makeDeals(data)
	data.keys = makeKeys(len(data.offers))
	return data
}

// makeKeys gives every offer 2 to 20 keys. They start with DEMO, so nobody can
// mistake them for real ones.
func makeKeys(offers int) []key {
	const letters = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // without I, O, 0 and 1, which look alike
	rng := rand.New(rand.NewPCG(2027, 3))
	var keys []key
	for i := range offers {
		for range 2 + rng.IntN(19) {
			code := "DEMO"
			for range 3 {
				code += "-"
				for range 4 {
					code += string(letters[rng.IntN(len(letters))])
				}
			}
			keys = append(keys, key{offerID: int64(i + 1), code: code})
		}
	}
	return keys
}

// makeDeals puts each discount from content.go on the product's cheapest offer.
func makeDeals(data catalogData) []deal {
	cheapest := map[string]int{} // slug → position in data.offers
	for i, o := range data.offers {
		slug := data.products[o.productID-1].slug
		if best, ok := cheapest[slug]; !ok || o.priceCents < data.offers[best].priceCents {
			cheapest[slug] = i
		}
	}
	var deals []deal
	for _, d := range discounts {
		i, ok := cheapest[d.slug]
		if !ok {
			panic("content.go: no product " + d.slug) // a typo in our own list
		}
		deals = append(deals, deal{offerID: int64(i + 1), discountPct: d.pct, days: d.days})
	}
	return deals
}

func makeSellers(rng *rand.Rand) []seller {
	firstDay := time.Date(2018, 1, 1, 0, 0, 0, 0, time.UTC)
	var sellers []seller
	for _, name := range sellerNames {
		sellers = append(sellers, seller{
			name:       name,
			rating:     float64(38+rng.IntN(13)) / 10, // 3.8 to 5.0
			salesCount: 100 + rng.IntN(50_000),
			joinedAt:   firstDay.AddDate(0, 0, rng.IntN(7*365)),
		})
	}
	return sellers
}

func makeProducts() []product {
	var products []product
	add := func(p product) {
		p.slug = slugify(p.title) + "-" + p.platform + "-" + p.region
		if p.genres == nil {
			p.genres = []string{} // nil would be stored as NULL, which the column doesn't allow
		}
		products = append(products, p)
	}

	for i, g := range games {
		for _, platform := range g.platforms {
			regions := gameRegions[platform]
			if platform == "steam" && i%3 == 0 { // every third game also has a Latin America listing
				regions = []string{"global", "eu", "latam"}
			}
			for _, region := range regions {
				add(g.product("game", platform, region))
			}
		}
	}
	for _, d := range dlcs {
		for _, platform := range d.platforms {
			add(d.product("dlc", platform, "global"))
		}
	}
	for _, c := range giftCards {
		for _, amount := range []int64{10, 20, 50} {
			add(product{title: fmt.Sprintf("%s %d EUR", c.name, amount), platform: c.platform,
				region: "eu", kind: "gift_card", description: descriptions[c.name], basePriceCents: amount * 100})
			add(product{title: fmt.Sprintf("%s %d USD", c.name, amount), platform: c.platform,
				region: "na", kind: "gift_card", description: descriptions[c.name], basePriceCents: amount * 90}) // 1 USD is roughly 0.90 EUR
		}
	}
	for _, s := range subscriptions {
		for _, months := range []int64{1, 3, 12} {
			unit := "Months"
			if months == 1 {
				unit = "Month"
			}
			add(product{title: fmt.Sprintf("%s %d %s", s.name, months, unit), platform: s.platform,
				region: "global", kind: "subscription", description: descriptions[s.name], basePriceCents: s.monthlyCents * months})
		}
	}
	return products
}

// product turns a title into one listing of it.
func (t title) product(kind, platform, region string) product {
	released, err := time.Parse(time.DateOnly, t.released)
	if err != nil {
		panic(fmt.Sprintf("titles.go: bad date for %s: %v", t.name, err)) // a typo in our own list
	}
	return product{title: t.name, platform: platform, region: region, kind: kind,
		description: descriptions[t.name], genres: t.genres, released: &released, basePriceCents: t.priceCents}
}

var (
	slugLetters = strings.NewReplacer("é", "e", "ö", "o", "'", "")
	notSlugChar = regexp.MustCompile(`[^a-z0-9]+`)
)

// slugify turns "Baldur's Gate 3" into "baldurs-gate-3".
func slugify(s string) string {
	s = slugLetters.Replace(strings.ToLower(s))
	return strings.Trim(notSlugChar.ReplaceAllString(s, "-"), "-")
}
