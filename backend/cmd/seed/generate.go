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
	return data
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
