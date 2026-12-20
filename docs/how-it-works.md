# How the store works

What happens between ticking a filter and seeing the products, as the code was on 2026-12-20
(day 7). The example used in the first part: you are on `/store` and tick **Xbox**.
After that come [search](#how-search-works), [the product page](#how-the-product-page-works),
[the homepage](#how-the-homepage-works), [accounts](#how-accounts-work) and
[buying](#how-buying-works).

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
defaults, so you get `/store?platform=xbox` and not `/store?platform=xbox&sort=popular&page=1`.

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

The line `mux.Handle("GET /api/products", catalog.ListHandler(pool, sales))` says which code answers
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
| `List` | Which products go on this page? | the 24 most popular |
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

For the sort "Most popular", which is the default, the catalog doesn't know what sells: that is the `analytics` module's
data. `ListHandler` asks that module for the product IDs, most sold first, and `listSQL` puts the
products in the order of that list. "Best match" works the same way, with the list from the search.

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
asks for each one separately as you scroll near it. The API looks up the title and draws an SVG: a
simple picture, such as mountains or a planet, with the title over it. The pictures are in
[cover_art.go](../backend/internal/catalog/cover_art.go). Which one it is, its colour and where
everything stands come from a random number generator that **starts from the title**. The same start
always gives the same numbers, so a game looks the same every time and on every platform. The browser may keep a cover for a day, so it isn't fetched every time.

## How search works

Example: you type `eldn ring`, with a letter missing.

### Finding the products

[search.go](../backend/internal/catalog/search.go), `findIDs` and `searchSQL`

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

### Bigger typos

One typo in a short word changes many of its trigrams: "mincraft" scores 0.58 and "hadse" 0.5. So if
nothing is found, `Search` tries once more with `typoSQL`, which accepts 0.5. It only runs after the normal
search found nothing, so a good search never gets weaker results next to it. The API's answer then has
`similar: true`, and the page says "No exact match, showing similar results" above the products.

### Words that aren't in the title

[search.go](../backend/internal/catalog/search.go), `Search` and `splitPlatforms`

Example: "hades steam key". Compared as it is, less than 60% of it looks like "Hades", so it would
find nothing. Before searching, `splitPlatforms` goes through the words:

1. "steam" is in the list `platformWords`, so it becomes the platform filter.
2. "key" is in the list `extraWords`, so it is dropped.
3. "hades" is what is left, and that is searched for.

The API's answer then has an extra field, `searchedAs: { text: "hades", platforms: ["steam"] }`.
[StorePage.tsx](../frontend/src/features/catalog/StorePage.tsx) sees it and changes the URL to
`/search?q=hades&platform=steam`. The filter is in the URL like any other one, so the Steam box is
ticked and you can untick it.

Without a platform word ("gta 5 key"), the search first runs as typed. Only if that finds nothing
is it tried again without the extra words.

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
most 6. The row opens the Global version, or the cheapest if there is none. A platform word filters
here too.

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

Each offer also has its **stock**: how many keys can be bought right now. The keys belong to the
`checkout` module, so `ProductHandler` asks that module for the numbers. An offer without keys says
"Sold out", and the price panel on the right
([BuyBox.tsx](../frontend/src/features/product/BuyBox.tsx)) shows the cheapest offer that still has one.
**Buy now** puts that offer in the cart and opens the cart.

Discounts belong to the `promo` module, so `ProductHandler` asks that one too (`DealsFor`). An offer with a
running deal gets its old price, its percentage and its end. The page shows them with the same pieces as the
homepage ([DealInfo.tsx](../frontend/src/design/DealInfo.tsx)).

## How the homepage works

The frontend doesn't know what is on the homepage. It asks `GET /api/homepage` and draws what comes
back: a list of **blocks**, each with a type, a title and data.

### In the Go API

[homepage.go](../backend/internal/homepage/homepage.go)

1. `loadLayout` reads the table `homepage.homepage_layout`: which blocks are on, and in what order.
2. `fetchBlocks` starts all blocks **at the same time**, each in its own goroutine. Each block type
   has a **provider**, a module that knows how to fill it:

   | Block | Provider | Where the data comes from |
   |---|---|---|
   | `hero_banner` | [marketing](../backend/internal/marketing/banners.go) | Banners that are active now |
   | `deals` | [promo](../backend/internal/promo/deals.go) | Discounts that haven't ended |
   | `best_sellers` | [analytics](../backend/internal/analytics/sales.go) | The sales counter |

3. `fetchBlock` waits at most 300 ms for a provider. If it is too slow, fails or crashes, that is
   logged and the block is left out. The rest of the page still works.

`promo` and `analytics` only store IDs. They get titles and prices from the catalog through
[reader.go](../backend/internal/catalog/reader.go), because a module may not read another module's
tables. [main.go](../backend/cmd/api/main.go) connects them.

An offer's price is always what you pay. A deal only stores "25% off until Friday", and the
crossed-out price is calculated back from that (`oldPrice`).

### In the browser

[BlockRenderer.tsx](../frontend/src/features/homepage/BlockRenderer.tsx) picks a component by the
block's type. It skips a type it doesn't know, so the API can get new blocks before the frontend does.

Deals and best sellers are both a [ProductRow](../frontend/src/features/homepage/ProductRow.tsx): one row of
cards that you swipe or move with the arrows. The banner has no colours of its own. Its background is its
picture again, enlarged and blurred, so a new banner always matches.

### Try it

Run this on your local database and reload the page. No code changes, no restart:

```sql
UPDATE homepage.homepage_layout SET enabled = false WHERE block_type = 'deals';
UPDATE homepage.homepage_layout SET position = 5 WHERE block_type = 'best_sellers';
```

`go run ./cmd/seed` puts everything back.

## How accounts work

### Signing in

[http.go](../backend/internal/auth/http.go) and [auth.go](../backend/internal/auth/auth.go)

1. The login form sends the email and password to `POST /api/auth/login`.
2. `checkLogin` gets the user and checks the password (see below). If it is wrong, the answer is
   "Wrong email address or password", without saying which.
3. `startSession` makes a random **token**. The browser gets it in a cookie, and the database stores
   its hash with the user's ID and an end date, 30 days later.
4. The browser sends that cookie along with every request. `Require` looks up the token, and the
   handler behind it knows who is asking. Without a valid session the answer is `401`.

Registering does the same after creating the user. Logging out deletes the session's row, so a copied
cookie stops working too.

### Passwords

[password.go](../backend/internal/auth/password.go)

The password itself is never stored, only an **Argon2id** hash of it. You can't turn a hash back into
the password. To check a login, the typed password is hashed the same way and the two are compared.
Argon2id is slow and uses a lot of memory on purpose: you don't notice that in one login, but it makes
trying millions of passwords expensive. The random **salt** gives two people with the same password
different hashes.

### Coming back to the right page

[ProtectedRoute.tsx](../frontend/src/features/auth/ProtectedRoute.tsx) and
[nextPath.ts](../frontend/src/features/auth/nextPath.ts)

`/account` is inside a `ProtectedRoute`. If you aren't signed in, it sends you to
`/login?next=%2Faccount`. [AuthPage.tsx](../frontend/src/features/auth/AuthPage.tsx) sends you to
`next` as soon as there is a user. `nextPath` only accepts paths on our own site. Otherwise someone
could share a link to our login page that leads to a fake site afterwards.

## How buying works

Example: you buy two Elden Ring keys.

```
 cart (browser) ──► POST /api/checkout ──► pay or decline ──► order page
                    order: pending         order: paid        shows the keys
                    keys:  reserved        keys:  sold
                                           or, after a decline:
                                           order: failed
                                           keys:  available again
```

### The cart

[cartStore.ts](../frontend/src/features/cart/cartStore.ts) and
[CartPage.tsx](../frontend/src/features/cart/CartPage.tsx)

The cart is a short list in the browser's `localStorage`: `[{ offerId: 3, quantity: 2 }]`. There are
no prices or titles in it. The cart page asks `GET /api/offers?ids=3` for those, so it always shows
the current price and stock. `cartLines` in [cart.ts](../frontend/src/features/cart/cart.ts) puts the
two together and marks what can't be bought, such as "Only 1 left". The panel with the total
([OrderSummary.tsx](../frontend/src/features/cart/OrderSummary.tsx)) is the same on the cart and checkout pages.

### Placing the order

[checkout.go](../backend/internal/checkout/checkout.go), `Checkout`

The page sends offer IDs and quantities, never prices. In one database **transaction** (everything is
saved, or nothing is) the API:

1. creates the order, with the prices from the database
2. copies each item's title and price into it, so a later price change doesn't change the order
3. **reserves** the keys: they now belong to this order, for 15 minutes
4. creates a payment

If there are too few keys, the transaction is undone and the answer is `409` with the items it is about.

The important part is step 3, `reserveSQL`. Two people can try to buy the last key at the same moment:

```sql
SELECT id FROM commerce.keys WHERE … LIMIT 2 FOR UPDATE SKIP LOCKED
```

`FOR UPDATE` locks the rows it finds until the transaction is done. `SKIP LOCKED` makes everyone else
pass over locked rows instead of waiting for them. So a key can only go to one buyer, and the other one
hears right away that it is sold out.

### Paying

[provider.go](../backend/internal/checkout/provider.go) and
[fulfil.go](../backend/internal/checkout/fulfil.go)

`FakeProvider` plays the payment company. Its "website" is our own page `/pay/…` with two buttons. They
report the outcome, and `Fulfil` does the rest: the keys become sold and the order paid, or the keys
become available again.

A real payment company may report the same payment twice. That is why `Fulfil` starts like this:

```sql
UPDATE commerce.payments SET status = 'succeeded' WHERE id = 1 AND status = 'pending'
```

The second time the payment isn't pending any more, so no row changes and `Fulfil` only returns the
order as it is. Something you can safely repeat like this is called **idempotent**.

### When nobody pays

Nothing runs in the background. A reserved key has a `reserved_until`, and every query that looks for
free keys also takes the ones whose time is over (`keyIsFree`). So a forgotten order costs nothing, and
the key goes to the next buyer. If the first buyer still tries to pay, `Fulfil` sees that it is too late:
the order becomes `expired` and the answer is `409`.

### Leaving the payment page

The reserved keys aren't free, so for the cart they look sold out, even to the buyer who reserved them. That is
why [useCartLines.ts](../frontend/src/features/cart/useCartLines.ts) also gets the buyer's orders. If one of them
isn't paid yet and has something from the cart in it (`findWaitingOrder`), the page links to its payment, and the
line says "Reserved for you in order 14." instead of "Sold out."

### The keys

[cipher.go](../backend/internal/checkout/cipher.go) and
[orders.go](../backend/internal/checkout/orders.go)

Keys are stored encrypted (AES-GCM). The secret is in the environment variable `KEY_ENCRYPTION_KEY`, not
in the database, so a stolen database doesn't give away any keys. Only `Order` decrypts them, and only
for the buyer of a paid order. Someone else's order gives a `404`, the same as one that doesn't exist.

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
Long searches with words we don't have in a list, such as "hades for my brother", and typos that change most
of a word, such as "sekrio". Less than half of those looks like the title.

**Why isn't the limit even lower?**
Then games we don't sell would find something unrelated. It already happens a little: "league of legends"
finds "The Legend of Zelda".

**Why isn't "ea" a platform word?**
It is part of titles. "EA Sports FC 26" would lose its Xbox and PlayStation versions.

**Why one program with modules, and not a service per homepage block?**
Each block already has its own data, and one that fails doesn't break the page. Separate services
would add deploys and, on free hosting, a wake-up time for each of them. PLAN.md §3 says more.

**Why is a session in the database, and not a signed token (JWT)?**
A signed token stays valid until it expires, even after logging out. Deleting a row works right away.

**Can JavaScript read the session cookie?**
No, it is `HttpOnly`. So the page asks `GET /api/auth/me` who is signed in. A visitor who isn't gets a
`401`, which the browser's console shows in red. That is normal.

**What protects the account page?**
The API, which checks the session on every request. `ProtectedRoute` only decides what to show:
anyone can change the code that runs in their own browser.

**What if someone changes the price in their browser?**
Nothing happens. The API doesn't read prices from the request, it only uses its own.

**Why 15 minutes?**
Long enough to pay, and short enough that a forgotten order doesn't keep the last key from others.

**Why are passwords hashed but keys encrypted?**
A password only has to be compared, so it never needs to come back. A key has to be shown to its buyer,
and you can't turn a hash back into the text.

**What happens if `KEY_ENCRYPTION_KEY` is lost or changed?**
The keys in the database can't be read any more. For the demo, seeding again makes new ones.

**Can an order be paid but not counted in the best sellers?**
No. The counter goes up in the same transaction as the payment, so both are saved or neither is.

**Why does the store still show a price for a product that is sold out?**
The store's "From" price comes from the catalog, which doesn't know the stock. The product page does. This
is a known limit.

**Why is the button on the checkout page disabled with its own flag?**
A fast double click used to place two orders. The flag changes before the browser handles the second click.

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

**Why does the health check open three database connections?**
The three homepage blocks load at the same time, so each needs its own connection. Right after a
sleep there was only one. The other blocks first had to open one, which could take longer than the
300 ms they get, and then they were left out until you reloaded. Now `/api/health` only says the
database is ready once three connections are open ([ready.go](../backend/internal/platform/db/ready.go)).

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
| [search_test.go (seed)](../backend/cmd/seed/search_test.go) | The example searches in PLAN.md (S1, S2, S5, S7, S8), on the real demo catalog |
| [product_test.go](../backend/internal/catalog/product_test.go) | The product page's data, its deals, and the 404 |
| [cover_test.go](../backend/internal/catalog/cover_test.go) | Covers are valid, and the same for every version of a game |
| [homepage_test.go (homepage)](../backend/internal/homepage/homepage_test.go) | The layout decides; failing and slow blocks are left out (H1 to H5) |
| [homepage_test.go (seed)](../backend/cmd/seed/homepage_test.go) | Every block of the demo homepage has content |
| [banners_test.go](../backend/internal/marketing/banners_test.go), [deals_test.go](../backend/internal/promo/deals_test.go), [sales_test.go](../backend/internal/analytics/sales_test.go) | What each block contains, such as no ended deals (H7) |
| [ready_test.go](../backend/internal/platform/db/ready_test.go) | The health check opens enough connections, and replaces the ones that closed during a sleep |
| [auth_test.go](../backend/internal/auth/auth_test.go) | Register, login, logout, expired sessions, bad input, and that nothing secret is stored as it is |
| [checkout_test.go](../backend/internal/checkout/checkout_test.go) | Buying, criteria C1 to C11 and H8. Two of them use ten buyers at the same moment |
| [offers_test.go](../backend/internal/catalog/offers_test.go) | Prices and stock for the cart page |
| [cart.test.ts](../frontend/src/features/cart/cart.test.ts) | Reading a stored cart, including a broken one, what each line says, and finding an unpaid order |
| [storeQuery.test.ts](../frontend/src/features/catalog/storeQuery.test.ts) | Reading and building the URL, including bad values |
| [moveSelection.test.ts](../frontend/src/features/search/moveSelection.test.ts) | The arrow keys in the suggestions |
| [pageNumbers.test.ts](../frontend/src/features/catalog/pageNumbers.test.ts) | Which page numbers are shown |
| [BlockRenderer.test.tsx](../frontend/src/features/homepage/BlockRenderer.test.tsx) | Known blocks are drawn, unknown ones skipped (H6) |
| [formatTimeLeft.test.ts](../frontend/src/design/formatTimeLeft.test.ts) | The countdown's text |
| [nextPath.test.ts](../frontend/src/features/auth/nextPath.test.ts) | Login returns to the right page, and never to another site |
