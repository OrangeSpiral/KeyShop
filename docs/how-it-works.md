# How the store works

What happens between ticking a filter and seeing the products, as the code was on 2026-12-19
(day 3). The example used in the first part: you are on `/store` and tick **Xbox**.
After that come [search](#how-search-works) and [the product page](#how-the-product-page-works).

## The short version

1. Ticking the box changes the page's **URL** to `/store?platform=xbox`.
2. The page reads the URL and asks the API for `/api/products?platform=xbox`.
3. The Go API checks the request and asks Postgres for the matching products.
4. Postgres finds them, works out each one's lowest price, and returns the first 24.
5. The API sends them back as JSON, and React draws the cards.

The main idea: **the URL is the only place the filters are stored.** The checkboxes don't
remember anything themselves. They show what the URL says. That is why reloading, sharing a
link and the Back button all work without extra code.

```
 tick Xbox
    │
    ▼
 URL: /store?platform=xbox ◄───── Back button, shared link, page link
    │
    ▼
 StorePage ── GET /api/products?platform=xbox ──► Go API ── SQL ──► Postgres
    ▲                                               │
    └────────────── JSON: products + counts ────────┘
```

## Step by step

### In the browser

**1. You tick the box.**
[FiltersSidebar.tsx](../frontend/src/features/catalog/FiltersSidebar.tsx), `CheckboxGroup`

The sidebar adds `xbox` to the list of chosen platforms and calls `onChange` with the new list:
`{ platforms: ['xbox'] }`. It doesn't know about URLs or the API. It only reports what changed.

**2. The URL changes.**
[StorePage.tsx](../frontend/src/features/catalog/StorePage.tsx), `change`

`change` takes the current filters, applies your change, sets the page back to 1 (it's a
different list now), and goes to the new URL. `toQueryString` in
[storeQuery.ts](../frontend/src/features/catalog/storeQuery.ts) builds that URL and leaves out
defaults, so you get `/store?platform=xbox` and not `/store?platform=xbox&sort=newest&page=1`.

**3. The page reads the URL again.**
[storeQuery.ts](../frontend/src/features/catalog/storeQuery.ts), `parseStoreQuery`

React Router sees the new URL and React runs `StorePage` again. `parseStoreQuery` turns the
text in the URL into a typed object. Anyone can edit a URL, so it drops values it doesn't know,
such as `platform=sega`. The Xbox box now shows as ticked, because the URL says so.

**4. The page asks for the products.**
[StorePage.tsx](../frontend/src/features/catalog/StorePage.tsx), `useQuery`, then
[products.ts](../frontend/src/api/products.ts) and [client.ts](../frontend/src/api/client.ts)

TanStack Query stores each answer under its query string, here `platform=xbox`. This is a new
one, so it calls `fetchProducts`, which sends `GET /api/products?platform=xbox`. The old
products stay on screen, faded, until the answer arrives.

**5. The request travels to the API.**
[vercel.json](../frontend/vercel.json) when live, [vite.config.ts](../frontend/vite.config.ts) locally

The browser sends the request to our own site. Vercel passes everything under `/api/` on to
Render, where the Go API runs. On your computer, Vite does the same job.

### In the Go API

**6. The right function is picked.**
[main.go](../backend/cmd/api/main.go)

The line `mux.Handle("GET /api/products", catalog.ListHandler(pool))` says which code answers
this address. Every request first passes through small helpers that give it an ID, log it and
catch crashes ([httpx.go](../backend/internal/platform/httpx/httpx.go)).

**7. The request is checked.**
[http.go](../backend/internal/catalog/http.go), `parseListQuery`

It turns the query string into a `Filter`. Here the API is strict: an unknown platform gets a
`400` error. The page already dropped bad values in step 3, but other programs can call the API
directly, so it can't rely on that.

A filter you didn't use stays `nil`, which means "don't filter on this". Prices are changed
from euros to cents, because all prices are stored as whole cents.

**8. The database is asked five questions.**
[http.go](../backend/internal/catalog/http.go), `ListHandler`, which calls these functions in
[catalog.go](../backend/internal/catalog/catalog.go):

| Function | Question | Answer for Xbox |
|---|---|---|
| `List` | Which products go on this page? | the 24 newest |
| `Count` | How many match in total? | 70, so 3 pages |
| `PlatformFacet` | How many are there per platform? | Steam 124, Xbox 70, Nintendo 48, … |
| `RegionFacet` | How many are there per region? | Global 36, North America 31, Europe 3 |
| `Genres` | Which genres exist? | 13 genres |

### In Postgres

**9. The products are found.**
[catalog.go](../backend/internal/catalog/catalog.go), `filteredSQL` and `listSQL`

The first four questions start with the same piece of SQL, `filteredSQL`. It:

1. joins products to their active offers, so a product nobody sells is left out
2. keeps the rows that match the filters
3. groups the offers per product and takes the lowest price, which is the "From" price
4. applies the price filter to that lowest price

Each filter is one line like this:

```sql
($1::text[] IS NULL OR p.platform = ANY($1))
```

In words: "either no platform was chosen, or this product's platform is one of the chosen ones".
So the same SQL works for every combination of filters. `$1` is a placeholder: the value is sent
separately from the SQL, so nothing typed into a URL can ever run as SQL.

`listSQL` then sorts the result and takes one page: `LIMIT 24 OFFSET 0`. Page 2 would be
`OFFSET 24`, meaning "skip the first 24".

### Back in the browser

**10. The cards are drawn.**
[StorePage.tsx](../frontend/src/features/catalog/StorePage.tsx), `Products`, and
[ProductCard.tsx](../frontend/src/design/ProductCard.tsx)

The JSON arrives and React draws one `ProductCard` per product. The sidebar gets the new counts,
and [Pagination.tsx](../frontend/src/features/catalog/Pagination.tsx) gets 70 ÷ 24, rounded up
to 3 pages.

**11. The covers load.**
[cover.go](../backend/internal/catalog/cover.go)

Each card has an image address like `/api/covers/ea-sports-fc-26-xbox-global.svg`. The browser
asks for each one separately as you scroll near it. The API looks up the title and draws an SVG:
a gradient with the title on it. The colour is calculated from the title, so a game looks the
same on every platform. The browser may keep a cover for a day, so it isn't fetched every time.

## How search works

Example: you type `eldn ring`, with a letter missing.

### Finding the products

[search.go](../backend/internal/catalog/search.go), `searchSQL`

Postgres cuts every word into groups of three letters, called **trigrams**. "elden" has `eld`,
`lde`, `den` and a few for the start and end of the word. "eldn" shares some of those, and "ring"
shares all of its own. So the two texts still look alike, even though they aren't equal.

1. Both texts are first simplified by `search_text`
   ([the migration](../backend/migrations/000004_search.up.sql)): lower case, no accents, no
   apostrophes. That is how `POKEMON` finds "Pokémon".
2. `q.text <% p.search_title` keeps titles where some part looks enough like your text: a score of
   at least 0.6 out of 1. Nonsense stays below that, so it finds nothing.
3. Nicknames come from their own table, `product_aliases`. "gta 5" and "Grand Theft Auto V" share
   almost no letters, so no comparison of letters could ever find it.
4. The order is: titles that **start with** your text, then the best matching part, then the best
   matching whole title. The last one puts "Elden Ring" above "Elden Ring: Shadow of the Erdtree".

The result is only a list of product IDs, best first.

### The results page

`/search?q=witcher` is the store page with a search applied. `ListHandler` runs the search first
and puts the IDs in the `Filter`, as one more condition next to platform and region:

```sql
($7::bigint[] IS NULL OR p.id = ANY($7))
```

That one line is why filters, counts, prices and pages all work on search results. The sort "Best
match" puts the products in the order of that list.

### The suggestions

[SearchBar.tsx](../frontend/src/features/search/SearchBar.tsx)

While you type, the bar waits until you stop for 200 ms and then asks
`/api/search/suggest?q=eldn+ring`. The API runs the same search, but returns one row per game and at
most 6. The row opens the Global version, or the cheapest if there is none.

## How the product page works

[ProductPage.tsx](../frontend/src/features/product/ProductPage.tsx) and
[product.go](../backend/internal/catalog/product.go)

The address `/products/elden-ring-steam-global` ends in the product's **slug**, its readable unique
name. The page asks for `/api/products/elden-ring-steam-global`, and `Get` runs three queries:

| Query | Gives |
|---|---|
| `productSQL` | The product itself, or nothing: then the API answers `404` and the page says "Product not found" |
| `offersSQL` | Its active offers with their sellers, cheapest first |
| `versionsSQL` | Products with the same title on other platforms and in other regions |

There is no "Add to cart" or stock yet. Those come with the keys table on day 5.

## Questions worth being able to answer

**Why does Steam still say 124 when only Xbox is ticked?**
The platform counts ignore the platform filter. They tell you what you would get by ticking that
box too. If they didn't, every platform except Xbox would say 0. `PlatformFacet` does this by
setting `f.Platforms = nil` before counting. The region counts do follow the platform filter.

**What happens if I tick both Xbox and Steam, and then Europe?**
Inside one group it means "or", and between groups it means "and": (Xbox or Steam) and Europe.

**What if I tick boxes quickly and an old answer arrives late?**
It can't replace the new one. Each answer is stored under its own query string, and the page
only shows the one that matches the current URL. The old request is also cancelled.

**What if a slow answer for "eld" arrives after the one for "elden"?**
The same thing protects the suggestions: each answer is stored under its own text.

**Why is `search_title` a generated column?**
Postgres fills it in from the title by itself, so the two can never be out of step.

**What can't search find?**
Long searches with extra words, such as "hades steam key". Less than 60% of that looks like
"Hades". Searching for the title and ticking a platform works.

**Why does the sorting end with `id`?**
Many products share a date or a price. Without a final tie-breaker, Postgres may order them
differently each time, and a product could show up on two pages or on none.

**Why isn't the lowest price stored on the product?**
It would have to be updated every time an offer changes, and could be wrong if we missed one.
Calculating it is always right, and fast enough with about 1,200 offers.

**Why is one game shown on several cards?**
A key only works on one platform and in one region, so each combination is its own product with
its own price. Eneba does the same.

**What if the API is asleep?**
Render's free server sleeps when nobody uses it. The page waits for `/api/health` to say it's
awake before asking for products, and shows grey boxes and a banner meanwhile
([wake.ts](../frontend/src/api/wake.ts), [WakeUpBanner.tsx](../frontend/src/app/WakeUpBanner.tsx)).

## See it yourself

1. Open the store, press F12 and choose the **Network** tab.
2. Tick a filter. The URL changes, and a `products?platform=…` request appears.
3. Click that request and open **Response** to see the JSON the cards are made from.
4. Change the URL by hand to `/store?platform=sega`. The page ignores it and shows everything.
5. Now open `/api/products?platform=sega`. The API answers with an error instead.

For search: type a game with a typo and watch the `suggest?q=…` requests. There is one per pause,
not one per letter.

## Where the tests are

| Test file | What it proves |
|---|---|
| [catalog_test.go](../backend/internal/catalog/catalog_test.go) | Filters, counts, sorting and pages, against a real Postgres |
| [search_test.go (catalog)](../backend/internal/catalog/search_test.go) | Order, nicknames, search with filters, one suggestion per game |
| [search_test.go (seed)](../backend/cmd/seed/search_test.go) | The example searches in PLAN.md (S1, S2, S5), on the real demo catalog |
| [product_test.go](../backend/internal/catalog/product_test.go) | The product page's data, and the 404 |
| [cover_test.go](../backend/internal/catalog/cover_test.go) | Covers are valid, and the same for every version of a game |
| [storeQuery.test.ts](../frontend/src/features/catalog/storeQuery.test.ts) | Reading and building the URL, including bad values |
| [moveSelection.test.ts](../frontend/src/features/search/moveSelection.test.ts) | The arrow keys in the suggestions |
| [pageNumbers.test.ts](../frontend/src/features/catalog/pageNumbers.test.ts) | Which page numbers are shown |
