package main

// What the homepage shows in the demo. All of it ends up in the database, so it
// can be changed there without touching the code or the frontend.

// The blocks of the homepage, from top to bottom.
var layout = []struct{ blockType, title, config string }{
	{"hero_banner", "Featured", `{}`},
	{"deals", "Deals ending soon", `{"limit": 8}`},
	{"best_sellers", "Best sellers", `{"limit": 8}`},
}

// The first banner is shown larger than the others.
var banners = []struct{ title, subtitle, imageURL, ctaURL string }{
	{"Return to the Lands Between", "Elden Ring keys for Steam, Xbox and PlayStation",
		"/api/covers/elden-ring-steam-global.svg", "/search?q=elden+ring"},
	{"Night City is waiting", "Cyberpunk 2077 and its expansion, Phantom Liberty",
		"/api/covers/cyberpunk-2077-steam-global.svg", "/search?q=cyberpunk+2077"},
	{"The gift that always fits", "Gift cards for every platform",
		"/api/covers/steam-wallet-gift-card-20-eur-steam-eu.svg", "/store?type=gift_card"},
}

// Some end within days, to show the countdown. The others run for months, so
// the demo doesn't run out of deals.
var discounts = []struct {
	slug      string
	pct, days int
}{
	{"hades-steam-global", 40, 2},
	{"cyberpunk-2077-steam-global", 55, 4},
	{"the-witcher-3-wild-hunt-steam-global", 70, 7},
	{"doom-eternal-xbox-global", 65, 14},
	{"hogwarts-legacy-steam-global", 60, 30},
	{"red-dead-redemption-2-steam-global", 50, 90},
	{"it-takes-two-ea-global", 45, 120},
	{"stardew-valley-nintendo-global", 25, 150},
	{"resident-evil-4-steam-global", 35, 180},
	{"forza-horizon-5-xbox-global", 50, 180},
	{"god-of-war-steam-global", 40, 180},
}
